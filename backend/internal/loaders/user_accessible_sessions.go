package loaders

import (
	"context"

	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/graph-gophers/dataloader/v7"
)

// accessibleSessionsFetch loads every session the given users can access for
// one quiz (GetUsersAccessibleSessionsForQuiz).
type accessibleSessionsFetch func(ctx context.Context, quizID string, userIDs []string) ([]*sqlc.GetUsersAccessibleSessionsForQuizRow, error)

// userAccessibleSessionsBatchFunc loads each key's accessible sessions for a
// quiz, every state, newest first, with one query per quiz in the batch. Not
// cached: it decides whether answers may be revealed and must see every state
// change and new grant at once.
func userAccessibleSessionsBatchFunc(db *database.DB) func(context.Context, []UserQuizKey) []*dataloader.Result[[]*sqlc.QuizSession] {
	fetch := func(ctx context.Context, quizID string, userIDs []string) ([]*sqlc.GetUsersAccessibleSessionsForQuizRow, error) {
		return db.Queries.GetUsersAccessibleSessionsForQuiz(ctx, sqlc.GetUsersAccessibleSessionsForQuizParams{
			Quizid:  quizID,
			Userids: userIDs,
		})
	}
	return func(ctx context.Context, keys []UserQuizKey) []*dataloader.Result[[]*sqlc.QuizSession] {
		return loadAccessibleSessions(ctx, keys, fetch)
	}
}

func loadAccessibleSessions(ctx context.Context, keys []UserQuizKey, fetch accessibleSessionsFetch) []*dataloader.Result[[]*sqlc.QuizSession] {
	userIDsByQuiz := make(map[string][]string)
	seen := make(map[UserQuizKey]bool, len(keys))
	for _, key := range keys {
		if !seen[key] {
			seen[key] = true
			userIDsByQuiz[key.QuizID] = append(userIDsByQuiz[key.QuizID], key.UserID)
		}
	}

	type group struct {
		byUser map[string][]*sqlc.QuizSession
		err    error
	}
	groups := make(map[string]*group, len(userIDsByQuiz))
	for quizID, userIDs := range userIDsByQuiz {
		rows, err := fetch(ctx, quizID, userIDs)
		g := &group{err: err, byUser: make(map[string][]*sqlc.QuizSession)}
		for _, row := range rows {
			// Rows arrive newest first per user, the order callers rely on
			g.byUser[row.AccessUserID] = append(g.byUser[row.AccessUserID], &sqlc.QuizSession{
				ID:        row.ID,
				QuizID:    row.QuizID,
				Name:      row.Name,
				State:     row.State,
				OpenAt:    row.OpenAt,
				LockAt:    row.LockAt,
				FinishAt:  row.FinishAt,
				CreatedBy: row.CreatedBy,
				CreatedAt: row.CreatedAt,
				UpdatedAt: row.UpdatedAt,
			})
		}
		groups[quizID] = g
	}

	results := make([]*dataloader.Result[[]*sqlc.QuizSession], len(keys))
	for i, key := range keys {
		g := groups[key.QuizID]
		if g.err != nil {
			results[i] = &dataloader.Result[[]*sqlc.QuizSession]{Error: g.err}
			continue
		}
		sessions := g.byUser[key.UserID]
		if sessions == nil {
			sessions = []*sqlc.QuizSession{}
		}
		results[i] = &dataloader.Result[[]*sqlc.QuizSession]{Data: sessions}
	}
	return results
}
