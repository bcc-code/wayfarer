// Package quizcount holds the rules for quiz count achievements (notes/quiz-count-achievements.md).
package quizcount

import (
	"context"
	"errors"
	"fmt"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNoQuizzes          = errors.New("at least one quiz is required")
	ErrDuplicateQuiz      = errors.New("a quiz is listed more than once")
	ErrRequiredCountRange = errors.New("required count must be between 1 and the number of quizzes")
	ErrMinScoreRange      = errors.New("minimum score percentage must be between 0 and 100")
)

// Querier is transaction-bound, so awards commit together with the submission.
type Querier interface {
	LockUserQuizCountAwards(ctx context.Context, userID string) error
	GetQuizCountAchievementsMetForUser(ctx context.Context, arg sqlc.GetQuizCountAchievementsMetForUserParams) ([]string, error)
	AwardUserAchievementIdempotent(ctx context.Context, arg sqlc.AwardUserAchievementIdempotentParams) (pgconn.CommandTag, error)
}

// ValidateCriteria checks the quiz list, required count and minimum score.
func ValidateCriteria(quizIDs []string, requiredCount, minScorePercentage int) error {
	if len(quizIDs) == 0 {
		return ErrNoQuizzes
	}
	seen := make(map[string]struct{}, len(quizIDs))
	for _, id := range quizIDs {
		if _, ok := seen[id]; ok {
			return ErrDuplicateQuiz
		}
		seen[id] = struct{}{}
	}
	if requiredCount < 1 || requiredCount > len(quizIDs) {
		return ErrRequiredCountRange
	}
	return ValidateMinScore(minScorePercentage)
}

// ValidateMinScore checks a minimum score percentage on its own.
func ValidateMinScore(minScorePercentage int) error {
	if minScorePercentage < 0 || minScorePercentage > 100 {
		return ErrMinScoreRange
	}
	return nil
}

// EffectiveThreshold is requiredCount capped at the list size; 0 is never earned.
func EffectiveThreshold(requiredCount, listSize int) int {
	return max(0, min(requiredCount, listSize))
}

// CompletedCount is the user's progress, capped at the threshold.
func CompletedCount(passed, threshold int) int {
	return max(0, min(passed, threshold))
}

// CheckAndAward awards the met achievements and returns the newly awarded IDs; no IDs means no queries.
func CheckAndAward(ctx context.Context, q Querier, userID string, achievementIDs []string) ([]string, error) {
	if len(achievementIDs) == 0 {
		return nil, nil
	}

	if err := q.LockUserQuizCountAwards(ctx, userID); err != nil {
		return nil, fmt.Errorf("failed to lock quiz count awards: %w", err)
	}

	met, err := q.GetQuizCountAchievementsMetForUser(ctx, sqlc.GetQuizCountAchievementsMetForUserParams{
		UserID:         userID,
		AchievementIds: achievementIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to check quiz count achievements: %w", err)
	}

	var awarded []string
	for _, achievementID := range met {
		tag, err := q.AwardUserAchievementIdempotent(ctx, sqlc.AwardUserAchievementIdempotentParams{
			UserID:        userID,
			AchievementID: achievementID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to award quiz count achievement: %w", err)
		}
		if tag.RowsAffected() > 0 {
			awarded = append(awarded, achievementID)
		}
	}
	return awarded, nil
}
