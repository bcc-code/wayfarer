package loaders

import (
	"context"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/graph-gophers/dataloader/v7"
)

func quizCountQuizzesBatchFunc(db *database.DB, c *cache.CacheWithRegistry) func(context.Context, []string) []*dataloader.Result[[]string] {
	return func(ctx context.Context, achievementIDs []string) []*dataloader.Result[[]string] {
		quizIDsByAchievement := make(map[string][]string, len(achievementIDs))
		var missing []string

		for _, id := range achievementIDs {
			if cached, ok := c.Get(cache.QuizCountQuizzesByAchievementKey(id)); ok {
				if quizIDs, ok := cached.([]string); ok {
					quizIDsByAchievement[id] = quizIDs
					continue
				}
			}
			missing = append(missing, id)
		}

		if len(missing) > 0 {
			rows, err := db.Queries.GetQuizCountAchievementQuizzes(ctx, missing)
			if err != nil {
				return errorResults[[]string](len(achievementIDs), err)
			}
			fetched := groupQuizCountQuizzes(rows)
			for _, id := range missing {
				quizIDs := fetched[id]
				if quizIDs == nil {
					quizIDs = []string{}
				}
				quizIDsByAchievement[id] = quizIDs
				c.Set(cache.QuizCountQuizzesByAchievementKey(id), quizIDs)
			}
		}

		results := make([]*dataloader.Result[[]string], len(achievementIDs))
		for i, id := range achievementIDs {
			results[i] = &dataloader.Result[[]string]{Data: quizIDsByAchievement[id]}
		}
		return results
	}
}

// userQuizCountPassedQuizzesBatchFunc is not cached: it changes with every finalized quiz.
func userQuizCountPassedQuizzesBatchFunc(db *database.DB) func(context.Context, []UserAchievementKey) []*dataloader.Result[[]string] {
	return func(ctx context.Context, keys []UserAchievementKey) []*dataloader.Result[[]string] {
		// One object's fields can request the same key; duplicates would double the rows.
		unique := uniqueUserAchievementKeys(keys)
		userIDs := make([]string, len(unique))
		achievementIDs := make([]string, len(unique))
		for i, key := range unique {
			userIDs[i] = key.UserID
			achievementIDs[i] = key.AchievementID
		}

		rows, err := db.Queries.GetUserQuizCountPassedQuizzes(ctx, sqlc.GetUserQuizCountPassedQuizzesParams{
			UserIds:        userIDs,
			AchievementIds: achievementIDs,
		})
		if err != nil {
			return errorResults[[]string](len(keys), err)
		}

		return mapUserQuizCountPassedQuizzes(keys, rows)
	}
}

func uniqueUserAchievementKeys(keys []UserAchievementKey) []UserAchievementKey {
	seen := make(map[UserAchievementKey]struct{}, len(keys))
	unique := make([]UserAchievementKey, 0, len(keys))
	for _, key := range keys {
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, key)
	}
	return unique
}

func groupQuizCountQuizzes(rows []*sqlc.QuizCountAchievementQuiz) map[string][]string {
	grouped := make(map[string][]string)
	for _, row := range rows {
		grouped[row.AchievementID] = append(grouped[row.AchievementID], row.QuizID)
	}
	return grouped
}

func mapUserQuizCountPassedQuizzes(keys []UserAchievementKey, rows []*sqlc.GetUserQuizCountPassedQuizzesRow) []*dataloader.Result[[]string] {
	passed := make(map[string][]string, len(keys))
	for _, row := range rows {
		key := UserAchievementKey{UserID: row.UserID, AchievementID: row.AchievementID}.String()
		passed[key] = append(passed[key], row.QuizID)
	}

	results := make([]*dataloader.Result[[]string], len(keys))
	for i, key := range keys {
		quizIDs := passed[key.String()]
		if quizIDs == nil {
			quizIDs = []string{}
		}
		results[i] = &dataloader.Result[[]string]{Data: quizIDs}
	}
	return results
}

func errorResults[T any](n int, err error) []*dataloader.Result[T] {
	results := make([]*dataloader.Result[T], n)
	for i := range results {
		results[i] = &dataloader.Result[T]{Error: err}
	}
	return results
}
