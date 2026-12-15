package api

import (
	"context"
	"fmt"

	"github.com/bcc-media/wayfarer/internal/graph/api/model"
)

// responseQuestion resolves a response's question through the cached loaders
// (question -> quiz -> the quiz's questions) instead of one query per
// response. A question missing from the cached list (deleted since) falls
// back to the direct query.
func (r *Resolver) responseQuestion(ctx context.Context, questionID string) (model.QuizQuestion, error) {
	if quizID, err := r.Loaders.QuizIDByQuestionLoader.Load(ctx, questionID)(); err == nil {
		if questions, err := r.Loaders.QuizQuestionsByQuizLoader.Load(ctx, quizID)(); err == nil {
			for _, q := range questions {
				if q.GetID() == questionID {
					return r.ApplyTranslationToQuizQuestion(ctx, q), nil
				}
			}
		}
	}
	row, err := r.DB.Queries.GetQuizQuestionByID(ctx, questionID)
	if err != nil {
		return nil, fmt.Errorf("failed to load question: %w", err)
	}
	return r.ApplyTranslationToQuizQuestion(ctx, convertGetQuizQuestionByIDRowToInterface(row)), nil
}
