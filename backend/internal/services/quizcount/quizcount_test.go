package quizcount

import (
	"context"
	"errors"
	"testing"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/services/quizcount/mocks"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testUserID = "US01ARZ3NDEKTSV4RRFFQ69G5FAV"
	testAchA   = "AC01ARZ3NDEKTSV4RRFFQ69G5FAA"
	testAchB   = "AC01ARZ3NDEKTSV4RRFFQ69G5FAB"
	testQuizA  = "QZ01ARZ3NDEKTSV4RRFFQ69G5FAA"
	testQuizB  = "QZ01ARZ3NDEKTSV4RRFFQ69G5FAB"
	testQuizC  = "QZ01ARZ3NDEKTSV4RRFFQ69G5FAC"
)

var (
	inserted    = pgconn.NewCommandTag("INSERT 0 1")
	notInserted = pgconn.NewCommandTag("INSERT 0 0")
)

func TestValidateCriteria(t *testing.T) {
	quizzes := []string{testQuizA, testQuizB, testQuizC}

	tests := []struct {
		name     string
		quizIDs  []string
		required int
		minScore int
		want     error
	}{
		{"valid, all required", quizzes, 3, 0, nil},
		{"valid, one required", quizzes, 1, 100, nil},
		{"no quizzes", nil, 1, 0, ErrNoQuizzes},
		{"duplicate quiz", []string{testQuizA, testQuizB, testQuizA}, 2, 0, ErrDuplicateQuiz},
		{"required count zero", quizzes, 0, 0, ErrRequiredCountRange},
		{"required count above list", quizzes, 4, 0, ErrRequiredCountRange},
		{"min score negative", quizzes, 2, -1, ErrMinScoreRange},
		{"min score above 100", quizzes, 2, 101, ErrMinScoreRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCriteria(tt.quizIDs, tt.required, tt.minScore)
			if tt.want == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, tt.want)
			}
		})
	}
}

func TestValidateMinScore(t *testing.T) {
	assert.NoError(t, ValidateMinScore(0))
	assert.NoError(t, ValidateMinScore(100))
	assert.ErrorIs(t, ValidateMinScore(-1), ErrMinScoreRange)
	assert.ErrorIs(t, ValidateMinScore(101), ErrMinScoreRange)
}

func TestEffectiveThreshold(t *testing.T) {
	assert.Equal(t, 3, EffectiveThreshold(3, 5), "list larger than required")
	assert.Equal(t, 2, EffectiveThreshold(3, 2), "quizzes deleted: capped at list size")
	assert.Equal(t, 0, EffectiveThreshold(3, 0), "empty list can't be earned")
}

func TestCompletedCount(t *testing.T) {
	assert.Equal(t, 1, CompletedCount(1, 3))
	assert.Equal(t, 3, CompletedCount(5, 3), "capped at the threshold")
	assert.Equal(t, 0, CompletedCount(2, 0), "empty list shows no progress")
}

func TestCheckAndAward(t *testing.T) {
	ctx := context.Background()
	metParams := sqlc.GetQuizCountAchievementsMetForUserParams{
		UserID:         testUserID,
		AchievementIds: []string{testAchA, testAchB},
	}
	award := func(achievementID string) sqlc.AwardUserAchievementIdempotentParams {
		return sqlc.AwardUserAchievementIdempotentParams{UserID: testUserID, AchievementID: achievementID}
	}

	t.Run("no achievements runs no queries", func(t *testing.T) {
		q := mocks.NewMockQuerier(t)

		awarded, err := CheckAndAward(ctx, q, testUserID, nil)

		require.NoError(t, err)
		assert.Empty(t, awarded)
	})

	t.Run("locks before counting and awards met achievements", func(t *testing.T) {
		q := mocks.NewMockQuerier(t)
		lock := q.On("LockUserQuizCountAwards", ctx, testUserID).Return(nil).Once()
		q.On("GetQuizCountAchievementsMetForUser", ctx, metParams).
			Return([]string{testAchA}, nil).Once().NotBefore(lock)
		q.On("AwardUserAchievementIdempotent", ctx, award(testAchA)).Return(inserted, nil).Once()

		awarded, err := CheckAndAward(ctx, q, testUserID, []string{testAchA, testAchB})

		require.NoError(t, err)
		assert.Equal(t, []string{testAchA}, awarded)
	})

	t.Run("nothing met awards nothing", func(t *testing.T) {
		q := mocks.NewMockQuerier(t)
		q.On("LockUserQuizCountAwards", ctx, testUserID).Return(nil).Once()
		q.On("GetQuizCountAchievementsMetForUser", ctx, metParams).Return([]string{}, nil).Once()

		awarded, err := CheckAndAward(ctx, q, testUserID, []string{testAchA, testAchB})

		require.NoError(t, err)
		assert.Empty(t, awarded)
	})

	t.Run("already awarded is not reported as new", func(t *testing.T) {
		q := mocks.NewMockQuerier(t)
		q.On("LockUserQuizCountAwards", ctx, testUserID).Return(nil).Once()
		q.On("GetQuizCountAchievementsMetForUser", ctx, metParams).
			Return([]string{testAchA, testAchB}, nil).Once()
		q.On("AwardUserAchievementIdempotent", ctx, award(testAchA)).Return(notInserted, nil).Once()
		q.On("AwardUserAchievementIdempotent", ctx, award(testAchB)).Return(inserted, nil).Once()

		awarded, err := CheckAndAward(ctx, q, testUserID, []string{testAchA, testAchB})

		require.NoError(t, err)
		assert.Equal(t, []string{testAchB}, awarded)
	})

	t.Run("lock error stops before counting", func(t *testing.T) {
		q := mocks.NewMockQuerier(t)
		q.On("LockUserQuizCountAwards", ctx, testUserID).Return(errors.New("boom")).Once()

		_, err := CheckAndAward(ctx, q, testUserID, []string{testAchA, testAchB})

		assert.Error(t, err)
	})

	t.Run("count error is returned", func(t *testing.T) {
		q := mocks.NewMockQuerier(t)
		q.On("LockUserQuizCountAwards", ctx, testUserID).Return(nil).Once()
		q.On("GetQuizCountAchievementsMetForUser", ctx, metParams).Return(nil, errors.New("boom")).Once()

		_, err := CheckAndAward(ctx, q, testUserID, []string{testAchA, testAchB})

		assert.Error(t, err)
	})

	t.Run("award error is returned so the transaction rolls back", func(t *testing.T) {
		q := mocks.NewMockQuerier(t)
		q.On("LockUserQuizCountAwards", ctx, testUserID).Return(nil).Once()
		q.On("GetQuizCountAchievementsMetForUser", ctx, metParams).Return([]string{testAchA}, nil).Once()
		q.On("AwardUserAchievementIdempotent", ctx, mock.Anything).Return(pgconn.CommandTag{}, errors.New("boom")).Once()

		_, err := CheckAndAward(ctx, q, testUserID, []string{testAchA, testAchB})

		assert.Error(t, err)
	})
}
