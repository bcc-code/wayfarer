package loaders

import (
	"context"
	"fmt"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/graph-gophers/dataloader/v7"
)

// quizIDsFetch loads the quiz of each question (GetQuizIDsByQuestionIDs).
type quizIDsFetch func(ctx context.Context, questionIDs []string) ([]*sqlc.GetQuizIDsByQuestionIDsRow, error)

// quizIDByQuestionBatchFunc resolves question IDs to their quiz ID, cached
// under cache.QuizIDByQuestionKey. An unknown question is an error.
func quizIDByQuestionBatchFunc(db *database.DB, c *cache.CacheWithRegistry) func(context.Context, []string) []*dataloader.Result[string] {
	return func(ctx context.Context, questionIDs []string) []*dataloader.Result[string] {
		return loadQuizIDsByQuestion(ctx, questionIDs, c, db.Queries.GetQuizIDsByQuestionIDs)
	}
}

func loadQuizIDsByQuestion(ctx context.Context, questionIDs []string, c *cache.CacheWithRegistry, fetch quizIDsFetch) []*dataloader.Result[string] {
	quizByQuestion := make(map[string]string, len(questionIDs))
	var missing []string
	for _, id := range questionIDs {
		if cached, ok := c.Get(cache.QuizIDByQuestionKey(id)); ok {
			if quizID, ok := cached.(string); ok {
				quizByQuestion[id] = quizID
				continue
			}
		}
		missing = append(missing, id)
	}

	var fetchErr error
	if len(missing) > 0 {
		rows, err := fetch(ctx, missing)
		fetchErr = err
		for _, row := range rows {
			quizByQuestion[row.ID] = row.QuizID
			c.Set(cache.QuizIDByQuestionKey(row.ID), row.QuizID)
		}
	}
	results := make([]*dataloader.Result[string], len(questionIDs))
	for i, id := range questionIDs {
		switch quizID, ok := quizByQuestion[id]; {
		case ok:
			results[i] = &dataloader.Result[string]{Data: quizID}
		case fetchErr != nil:
			// Only the keys the failed fetch was for; cached ones still resolve
			results[i] = &dataloader.Result[string]{Error: fetchErr}
		default:
			results[i] = &dataloader.Result[string]{Error: fmt.Errorf("quiz question %s not found", id)}
		}
	}
	return results
}
