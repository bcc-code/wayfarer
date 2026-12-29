package bulk

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
)

// maxConcurrentNotifications bounds the Firestore writes in flight at once.
const maxConcurrentNotifications = 50

// AddUsersToProject adds every user matching the params who is not in the
// project yet. It is all or nothing, so the number of failures is always zero
// when there is no error.
func (s *Service) AddUsersToProject(ctx context.Context, params BulkAddUsersToProjectParams) (int, int, error) {
	added, err := s.insertUsersIntoProject(ctx, params)
	if err != nil {
		return 0, 0, err
	}

	for _, userID := range added {
		s.Cache.InvalidateUser(userID)
	}
	// Church averages count project members, so leaderboards change too
	s.Cache.InvalidateProject(params.ProjectID)
	s.Cache.InvalidateSessionGrantMembers(params.ProjectID, nil, nil, nil)

	if s.FirebaseService != nil {
		go func() {
			var g errgroup.Group
			g.SetLimit(maxConcurrentNotifications)
			for _, userID := range added {
				g.Go(func() error {
					// Logged by the service; one failure must not stop the rest
					_ = s.FirebaseService.NotifyUserProjects(context.Background(), userID)
					return nil
				})
			}
			_ = g.Wait()
		}()
	}

	return len(added), 0, nil
}

// insertUsersIntoProject inserts the memberships in one transaction with the
// church leaderboard trigger off, then updates the church totals once.
//
// The trigger recounts the whole church for every inserted row, which took
// minutes for thousands of users. Turning it off is part of the transaction:
// it is undone if anything fails, and never visible to other sessions. Until
// commit, other writes to user_projects wait; reads don't.
func (s *Service) insertUsersIntoProject(ctx context.Context, params BulkAddUsersToProjectParams) ([]string, error) {
	tx, err := s.DB.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	qtx := s.DB.Queries.WithTx(tx)

	// Users joining a project queue behind this lock request, so give up
	// rather than hold them up behind some long transaction.
	if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '10s'`); err != nil {
		return nil, fmt.Errorf("failed to set lock timeout: %w", err)
	}
	if _, err := tx.Exec(ctx, `ALTER TABLE user_projects DISABLE TRIGGER trigger_user_projects_recalculate_church_average`); err != nil {
		return nil, fmt.Errorf("failed to disable church leaderboard trigger: %w", err)
	}

	added, err := qtx.AddMatchingUsersToProject(ctx, sqlc.AddMatchingUsersToProjectParams{
		Projectid: params.ProjectID,
		Minage:    params.MinAge,
		Maxage:    params.MaxAge,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add users: %w", err)
	}

	if err := qtx.ApplyAddedUsersToChurchLeaderboard(ctx, sqlc.ApplyAddedUsersToChurchLeaderboardParams{
		Projectid: params.ProjectID,
		Userids:   added,
	}); err != nil {
		return nil, fmt.Errorf("failed to update church leaderboard: %w", err)
	}

	if _, err := tx.Exec(ctx, `ALTER TABLE user_projects ENABLE TRIGGER trigger_user_projects_recalculate_church_average`); err != nil {
		return nil, fmt.Errorf("failed to re-enable church leaderboard trigger: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit: %w", err)
	}

	// Autovacuum may not notice one project growing in a large table. Until the
	// statistics are refreshed, queries on it are planned as if it were empty.
	if _, err := s.DB.Pool.Exec(ctx, `ANALYZE user_projects`); err != nil {
		s.Logger.Warn("Failed to analyze user_projects", "project_id", params.ProjectID, "error", err)
	}
	return added, nil
}
