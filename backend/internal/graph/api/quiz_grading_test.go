package api

import (
	"context"
	"errors"
	"testing"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/services/quizgrading"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToGradingAnswers(t *testing.T) {
	answers := []*model.QuizPredefinedAnswer{
		{ID: "A", IsCorrectValue: true},
		{ID: "B"},
		{ID: "C", IsCorrectValue: true},
	}

	assert.Equal(t, []quizgrading.Answer{
		{ID: "A", IsCorrect: true},
		{ID: "B", IsCorrect: false},
		{ID: "C", IsCorrect: true},
	}, toGradingAnswers(answers))
}

func TestToGradingAnswers_Empty(t *testing.T) {
	assert.Empty(t, toGradingAnswers(nil))
}

func TestScoreQuizResponse_Predefined(t *testing.T) {
	const questionID = "QQ01PREDEFINED000000000000"
	r := newCacheOnlyResolver(t)
	r.Cache.Set(cache.QuizAnswersByQuestionKey(questionID), []*model.QuizPredefinedAnswer{
		{ID: "A", IsCorrectValue: true},
		{ID: "B", IsCorrectValue: true},
		{ID: "C"},
	})
	r.Cache.Wait()

	single := scoredQuestion{Type: "PREDEFINED", ID: questionID, Points: ptrTo(10)}
	multi := single
	multi.AllowMultipleSelection = true

	score := func(q scoredQuestion, selected ...string) (*bool, *int32, error) {
		return scoreQuizResponse(context.Background(), r.Loaders, q, quizgrading.Response{SelectedAnswerIDs: selected})
	}

	t.Run("multi: the full correct set earns the points", func(t *testing.T) {
		isCorrect, points, err := score(multi, "B", "A")
		require.NoError(t, err)
		assert.Equal(t, ptrTo(true), isCorrect)
		assert.Equal(t, ptrTo(int32(10)), points)
	})

	t.Run("multi: part of the correct set is wrong", func(t *testing.T) {
		isCorrect, points, err := score(multi, "A")
		require.NoError(t, err)
		assert.Equal(t, ptrTo(false), isCorrect)
		assert.Nil(t, points)
	})

	t.Run("single: one answer is graded", func(t *testing.T) {
		isCorrect, _, err := score(single, "C")
		require.NoError(t, err)
		assert.Equal(t, ptrTo(false), isCorrect)
	})

	t.Run("single: more than one answer is rejected", func(t *testing.T) {
		isCorrect, points, err := score(single, "A", "B")
		assertSelectionError(t, err, "only one answer can be selected")
		assert.Nil(t, isCorrect)
		assert.Nil(t, points)
	})

	t.Run("an answer from another question is rejected", func(t *testing.T) {
		_, _, err := score(multi, "A", "QA01OTHERQUESTION0000000000")
		assertSelectionError(t, err, "QA01OTHERQUESTION0000000000 is not an answer to this question")
	})

	t.Run("a duplicate answer is rejected", func(t *testing.T) {
		_, _, err := score(multi, "A", "B", "A")
		assertSelectionError(t, err, "A is selected more than once")
	})

	t.Run("no selection is left ungraded", func(t *testing.T) {
		isCorrect, points, err := scoreQuizResponse(context.Background(), r.Loaders, single, quizgrading.Response{})
		require.NoError(t, err)
		assert.Nil(t, isCorrect)
		assert.Nil(t, points)
	})
}

func assertSelectionError(t *testing.T, err error, message string) {
	t.Helper()
	var fieldErr *FieldValidationError
	require.True(t, errors.As(err, &fieldErr), "want a field error, got %v", err)
	assert.Equal(t, "selectedAnswerIds", fieldErr.Field)
	assert.Equal(t, message, fieldErr.Message)
}

func TestScoredQuestion_AllowMultipleSelection(t *testing.T) {
	t.Run("from the model", func(t *testing.T) {
		s := scoredQuestionFromModel(&model.PredefinedQuestion{ID: "QQ001", AllowMultipleSelection: true})
		assert.True(t, s.AllowMultipleSelection)

		s = scoredQuestionFromModel(&model.PredefinedQuestion{ID: "QQ001"})
		assert.False(t, s.AllowMultipleSelection)
	})

	t.Run("from a row", func(t *testing.T) {
		s, err := scoredQuestionFromRow(&sqlc.GetQuizQuestionByIDRow{ID: "QQ001", QuestionType: "PREDEFINED", AllowMultipleSelection: ptrTo(true)})
		require.NoError(t, err)
		assert.True(t, s.AllowMultipleSelection)
	})

	t.Run("from a row with the column NULL is single choice", func(t *testing.T) {
		s, err := scoredQuestionFromRow(&sqlc.GetQuizQuestionByIDRow{ID: "QQ001", QuestionType: "PREDEFINED"})
		require.NoError(t, err)
		assert.False(t, s.AllowMultipleSelection)
	})
}
