package bulk

import (
	"context"
	"fmt"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
)

// AddUsersToProject adds every user matching the params who is not in the
// project yet, in batches. It returns the number of users added and the number
// in batches that failed.
func (s *Service) AddUsersToProject(ctx context.Context, params BulkAddUsersToProjectParams) (int, int, error) {
	userIDs, err := s.DB.Queries.GetUserIDsToAddToProject(ctx, sqlc.GetUserIDsToAddToProjectParams{
		Projectid: params.ProjectID,
		Minage:    params.MinAge,
		Maxage:    params.MaxAge,
	})
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get users to add: %w", err)
	}

	successCount := 0
	failureCount := 0

	for i := 0; i < len(userIDs); i += BatchSize {
		batch := userIDs[i:min(i+BatchSize, len(userIDs))]

		added, err := s.DB.Queries.BulkJoinProject(ctx, sqlc.BulkJoinProjectParams{
			Userids:   batch,
			Projectid: params.ProjectID,
		})
		if err != nil {
			s.Logger.Error("Failed to add batch to project",
				"project_id", params.ProjectID,
				"batch_start", i,
				"batch_size", len(batch),
				"error", err,
			)
			failureCount += len(batch)
			continue
		}
		successCount += len(added)

		for _, userID := range added {
			s.Cache.InvalidateUser(userID)
			if s.FirebaseService != nil {
				go func() { _ = s.FirebaseService.NotifyUserProjects(context.Background(), userID) }()
			}
		}
	}

	// Church averages count project members, so leaderboards change too
	s.Cache.InvalidateProject(params.ProjectID)
	s.Cache.InvalidateSessionGrantMembers(params.ProjectID, nil, nil, nil)

	return successCount, failureCount, nil
}
