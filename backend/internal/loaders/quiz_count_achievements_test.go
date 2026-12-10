package loaders

import (
	"testing"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	qcUserA = "US01ARZ3NDEKTSV4RRFFQ69G5FAA"
	qcUserB = "US01ARZ3NDEKTSV4RRFFQ69G5FAB"
	qcAchA  = "AC01ARZ3NDEKTSV4RRFFQ69G5FAA"
	qcAchB  = "AC01ARZ3NDEKTSV4RRFFQ69G5FAB"
	qcQuizA = "QZ01ARZ3NDEKTSV4RRFFQ69G5FAA"
	qcQuizB = "QZ01ARZ3NDEKTSV4RRFFQ69G5FAB"
)

func TestGroupQuizCountQuizzes(t *testing.T) {
	rows := []*sqlc.QuizCountAchievementQuiz{
		{AchievementID: qcAchA, QuizID: qcQuizB, SortOrder: 0},
		{AchievementID: qcAchA, QuizID: qcQuizA, SortOrder: 1},
		{AchievementID: qcAchB, QuizID: qcQuizA, SortOrder: 0},
	}

	grouped := groupQuizCountQuizzes(rows)

	assert.Equal(t, []string{qcQuizB, qcQuizA}, grouped[qcAchA], "keeps list order")
	assert.Equal(t, []string{qcQuizA}, grouped[qcAchB])
}

func TestMapUserQuizCountPassedQuizzes(t *testing.T) {
	keys := []UserAchievementKey{
		{UserID: qcUserA, AchievementID: qcAchA},
		{UserID: qcUserA, AchievementID: qcAchB},
		{UserID: qcUserB, AchievementID: qcAchA},
	}
	// User B passed nothing; user A's rows don't leak to user B.
	rows := []*sqlc.GetUserQuizCountPassedQuizzesRow{
		{UserID: qcUserA, AchievementID: qcAchB, QuizID: qcQuizA},
		{UserID: qcUserA, AchievementID: qcAchA, QuizID: qcQuizA},
		{UserID: qcUserA, AchievementID: qcAchA, QuizID: qcQuizB},
	}

	results := mapUserQuizCountPassedQuizzes(keys, rows)

	require.Len(t, results, len(keys))
	for _, r := range results {
		require.NoError(t, r.Error)
	}
	assert.Equal(t, []string{qcQuizA, qcQuizB}, results[0].Data)
	assert.Equal(t, []string{qcQuizA}, results[1].Data)
	assert.Equal(t, []string{}, results[2].Data, "no progress is an empty list, not nil")
}

func TestUniqueUserAchievementKeys(t *testing.T) {
	keys := []UserAchievementKey{
		{UserID: qcUserA, AchievementID: qcAchA},
		{UserID: qcUserA, AchievementID: qcAchA},
		{UserID: qcUserB, AchievementID: qcAchA},
		{UserID: qcUserA, AchievementID: qcAchB},
	}

	assert.Equal(t, []UserAchievementKey{
		{UserID: qcUserA, AchievementID: qcAchA},
		{UserID: qcUserB, AchievementID: qcAchA},
		{UserID: qcUserA, AchievementID: qcAchB},
	}, uniqueUserAchievementKeys(keys))
}
