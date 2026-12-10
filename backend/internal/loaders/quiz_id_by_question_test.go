package loaders

import (
	"context"
	"errors"
	"testing"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	question1 = "QQ01111111111111111111111111"
	question2 = "QQ01222222222222222222222222"
	question3 = "QQ01333333333333333333333333"
)

func TestLoadQuizIDsByQuestion(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	var fetched [][]string
	fetch := func(_ context.Context, ids []string) ([]*sqlc.GetQuizIDsByQuestionIDsRow, error) {
		fetched = append(fetched, ids)
		return []*sqlc.GetQuizIDsByQuestionIDsRow{
			{ID: question2, QuizID: quizB},
			{ID: question1, QuizID: quizA},
		}, nil
	}

	results := loadQuizIDsByQuestion(context.Background(), []string{question1, question2, question3}, c, fetch)

	require.Len(t, results, 3)
	assert.Equal(t, quizA, results[0].Data, "results follow key order, not row order")
	assert.Equal(t, quizB, results[1].Data)
	assert.Error(t, results[2].Error, "an unknown question is an error, not an empty quiz id")

	c.Wait()
	results = loadQuizIDsByQuestion(context.Background(), []string{question1, question2}, c, fetch)
	assert.Equal(t, quizA, results[0].Data)
	assert.Equal(t, quizB, results[1].Data)
	assert.Len(t, fetched, 1, "the second load is served from the cache")
}

func TestLoadQuizIDsByQuestionFetchError(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	boom := errors.New("boom")
	fetch := func(context.Context, []string) ([]*sqlc.GetQuizIDsByQuestionIDsRow, error) { return nil, boom }

	results := loadQuizIDsByQuestion(context.Background(), []string{question1, question2}, c, fetch)

	for _, r := range results {
		assert.ErrorIs(t, r.Error, boom)
		assert.Empty(t, r.Data)
	}
}

func TestLoadQuizIDsByQuestionFetchErrorKeepsCachedKeys(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	c.Set(cache.QuizIDByQuestionKey(question1), quizA)
	c.Wait()
	boom := errors.New("boom")
	var fetched []string
	fetch := func(_ context.Context, ids []string) ([]*sqlc.GetQuizIDsByQuestionIDsRow, error) {
		fetched = ids
		return nil, boom
	}

	results := loadQuizIDsByQuestion(context.Background(), []string{question1, question2}, c, fetch)

	assert.Equal(t, []string{question2}, fetched, "only the uncached question is fetched")
	require.NoError(t, results[0].Error, "a cached question still resolves when the fetch fails")
	assert.Equal(t, quizA, results[0].Data)
	assert.ErrorIs(t, results[1].Error, boom)
}
