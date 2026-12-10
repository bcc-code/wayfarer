package cache

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testQuizCountAchievement = "AC01ARZ3NDEKTSV4RRFFQ69G5FAV"
	testOtherQuizID          = "QZ01ARZ3NDEKTSV4RRFFQ69G5FAW"
)

func TestInvalidateAchievementRemovesQuizCountQuizzes(t *testing.T) {
	c := newLookupTestCache(t)
	require.True(t, c.Set(QuizCountQuizzesByAchievementKey(testQuizCountAchievement), []string{testQuizID}))
	c.Wait()

	c.InvalidateAchievement(testQuizCountAchievement)

	_, ok := c.Get(QuizCountQuizzesByAchievementKey(testQuizCountAchievement))
	assert.False(t, ok, "quiz list should be invalidated with the achievement")
}

func TestInvalidateQuizRemovesQuizCountAchievementIDs(t *testing.T) {
	c := newLookupTestCache(t)
	require.True(t, c.Set(QuizCountAchievementIDsByQuizKey(testQuizID), []string{testQuizCountAchievement}))
	c.Wait()

	c.InvalidateQuiz(testQuizID)

	_, ok := c.Get(QuizCountAchievementIDsByQuizKey(testQuizID))
	assert.False(t, ok, "quiz count achievement IDs should be invalidated on quiz change")
}

func TestInvalidateQuizCountAchievementIDsOnlyTouchesGivenQuizzes(t *testing.T) {
	c := newLookupTestCache(t)
	require.True(t, c.Set(QuizCountAchievementIDsByQuizKey(testQuizID), []string{testQuizCountAchievement}))
	require.True(t, c.Set(QuizCountAchievementIDsByQuizKey(testOtherQuizID), []string{testQuizCountAchievement}))
	c.Wait()

	c.InvalidateQuizCountAchievementIDs([]string{testQuizID})

	_, ok := c.Get(QuizCountAchievementIDsByQuizKey(testQuizID))
	assert.False(t, ok, "listed quiz should be invalidated")
	_, ok = c.Get(QuizCountAchievementIDsByQuizKey(testOtherQuizID))
	assert.True(t, ok, "other quizzes should stay cached")
}
