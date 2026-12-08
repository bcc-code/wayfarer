package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/graph/scalars"
	"github.com/bcc-media/wayfarer/internal/loaders"
	"github.com/bcc-media/wayfarer/internal/middleware"
	"github.com/bcc-media/wayfarer/internal/services/push"
	"github.com/bcc-media/wayfarer/internal/services/quizcount"
)

var errQuizNotInProject = errors.New("all quizzes must belong to the achievement's project")

func (r *Resolver) validateQuizCountCriteria(ctx context.Context, projectID string, quizIDs []string, requiredCount, minScorePercentage int) error {
	if err := quizcount.ValidateCriteria(quizIDs, requiredCount, minScorePercentage); err != nil {
		return err
	}
	found, err := r.DB.Queries.CountQuizzesInProject(ctx, sqlc.CountQuizzesInProjectParams{
		QuizIds:   quizIDs,
		ProjectID: projectID,
	})
	if err != nil {
		return fmt.Errorf("failed to check quizzes: %w", err)
	}
	if int(found) != len(quizIDs) {
		return errQuizNotInProject
	}
	return nil
}

// quizCountAchievementIDsForQuiz is cached; the returned slice is shared, read-only.
func (r *Resolver) quizCountAchievementIDsForQuiz(ctx context.Context, quizID string) ([]string, error) {
	cacheKey := cache.QuizCountAchievementIDsByQuizKey(quizID)
	if cached, ok := r.Cache.Get(cacheKey); ok {
		if ids, ok := cached.([]string); ok {
			return ids, nil
		}
	}

	ids, err := r.DB.Queries.GetQuizCountAchievementIDsByQuizID(ctx, quizID)
	if err != nil {
		return nil, err
	}
	if ids == nil {
		ids = []string{}
	}
	r.Cache.Set(cacheKey, ids)
	return ids, nil
}

func (r *Resolver) quizCountThreshold(ctx context.Context, obj *model.QuizCountAchievement) (int, error) {
	quizIDs, err := r.Loaders.QuizCountQuizzesByAchievementLoader.Load(ctx, obj.ID)()
	if err != nil {
		return 0, fmt.Errorf("failed to load quiz count quizzes: %w", err)
	}
	return quizcount.EffectiveThreshold(obj.RequiredCount, len(quizIDs)), nil
}

func (r *Resolver) quizCountProgress(ctx context.Context, obj *model.QuizCountAchievement) (int, []string, error) {
	threshold, err := r.quizCountThreshold(ctx, obj)
	if err != nil {
		return 0, nil, err
	}

	userID, ok := middleware.GetUserID(ctx)
	if !ok || userID == "" {
		return threshold, nil, nil
	}
	passed, err := r.Loaders.UserQuizCountPassedQuizzesLoader.Load(ctx, loaders.UserAchievementKey{UserID: userID, AchievementID: obj.ID})()
	if err != nil {
		return 0, nil, fmt.Errorf("failed to load quiz count progress: %w", err)
	}
	return threshold, passed, nil
}

// recalculateQuizCountAchievement awards in one batch; callers check awardableFrom and a finished project.
func (r *Resolver) recalculateQuizCountAchievement(ctx context.Context, projectID, achievementID string) ([]string, error) {
	userIDs, err := r.DB.Queries.GetUsersWithUnclaimedQuizCountAchievement(ctx, sqlc.GetUsersWithUnclaimedQuizCountAchievementParams{
		AchievementID: achievementID,
		ProjectID:     projectID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get unclaimed users: %w", err)
	}
	if len(userIDs) == 0 {
		return []string{}, nil
	}

	rows, err := r.DB.Queries.AwardUserAchievementsBatch(ctx, sqlc.AwardUserAchievementsBatchParams{
		UserIds:       userIDs,
		AchievementID: achievementID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to award quiz count achievement: %w", err)
	}
	awarded := make([]string, len(rows))
	for i, row := range rows {
		awarded[i] = row.UserID
	}
	if len(awarded) == 0 {
		return awarded, nil
	}

	for _, uid := range awarded {
		r.Cache.InvalidateUser(uid)
		r.Cache.Delete(cache.UserAchievementTimestampKey(uid, achievementID))
	}
	r.Cache.InvalidateAchievement(achievementID)
	r.Cache.InvalidateProject(projectID)
	r.Loaders.AchievementByIDLoader.Clear(ctx, achievementID)

	achievement, err := r.Loaders.AchievementByIDLoader.Load(ctx, achievementID)()
	if err != nil {
		slog.Error("failed to load quiz count achievement after backfill", "error", err, "achievement_id", achievementID)
		return awarded, nil
	}
	if eventID := getAchievementEventID(achievement); eventID != nil && *eventID != "" {
		r.Cache.InvalidateEvent(*eventID)
	}
	pushInfo := getAchievementPushInfo(achievement)
	for _, uid := range awarded {
		if r.PushService != nil {
			go push.SendTranslatedAchievementNotification(r.PushService, r.Loaders, uid, pushInfo)
		}
		go r.FirebaseService.NotifyUserAchievements(context.Background(), uid)
	}
	return awarded, nil
}

// backfillQuizCountAchievement only logs errors, so the admin's change still succeeds.
func (r *Resolver) backfillQuizCountAchievement(ctx context.Context, projectID, achievementID string, awardableFrom *scalars.DateTime) {
	if isAchievementAwardable(awardableFrom) != nil {
		return
	}
	if err := checkProjectFinished(ctx, r.Loaders, projectID, false); err != nil {
		return
	}
	awarded, err := r.recalculateQuizCountAchievement(ctx, projectID, achievementID)
	if err != nil {
		slog.Error("failed to backfill quiz count achievement", "error", err, "achievement_id", achievementID)
		return
	}
	if len(awarded) > 0 {
		slog.Info("backfilled quiz count achievement", "achievement_id", achievementID, "awarded_count", len(awarded))
	}
}

// recalculateQuizCountAchievementsAfterDelete takes the achievements that listed deleted quizzes.
func (r *Resolver) recalculateQuizCountAchievementsAfterDelete(ctx context.Context, projectID string, achievementIDs []string) {
	for _, achievementID := range achievementIDs {
		r.Cache.InvalidateAchievement(achievementID)
		r.Loaders.AchievementByIDLoader.Clear(ctx, achievementID)
		r.Loaders.QuizCountQuizzesByAchievementLoader.Clear(ctx, achievementID)

		achievement, err := r.Loaders.AchievementByIDLoader.Load(ctx, achievementID)()
		if err != nil {
			slog.Error("failed to load quiz count achievement after quiz delete", "error", err, "achievement_id", achievementID)
			continue
		}
		r.backfillQuizCountAchievement(ctx, projectID, achievementID, getAchievementAwardableFrom(achievement))
	}
}

func (r *Resolver) invalidateQuizCountAwards(ctx context.Context, userID string, achievementIDs []string) {
	for _, achievementID := range achievementIDs {
		r.Cache.Delete(cache.UserAchievementTimestampKey(userID, achievementID))
		achievement, err := r.Loaders.AchievementByIDLoader.Load(ctx, achievementID)()
		if err != nil {
			continue
		}
		if eventID := getAchievementEventID(achievement); eventID != nil && *eventID != "" {
			r.Cache.InvalidateEvent(*eventID)
		}
	}
}

// notifyQuizCountAwards is for the M2M path; FinalizeQuiz notifies for its own awards.
func (r *Resolver) notifyQuizCountAwards(ctx context.Context, userID string, achievementIDs []string) {
	if len(achievementIDs) == 0 {
		return
	}
	if r.PushService != nil {
		for _, achievementID := range achievementIDs {
			achievement, err := r.Loaders.AchievementByIDLoader.Load(ctx, achievementID)()
			if err != nil {
				slog.Error("failed to load quiz count achievement for notification", "error", err, "achievement_id", achievementID)
				continue
			}
			go push.SendTranslatedAchievementNotification(r.PushService, r.Loaders, userID, getAchievementPushInfo(achievement))
		}
	}
	go r.FirebaseService.NotifyUserAchievements(context.Background(), userID)
}
