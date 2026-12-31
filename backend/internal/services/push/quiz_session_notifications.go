package push

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/bcc-media/wayfarer/i18n"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/loaders"
)

// sessionOpenBroadcasts bounds how many sessions are pushed about at once, so
// one slow session does not hold up the others when many open together.
var sessionOpenBroadcasts = make(chan struct{}, 4)

// sessionOpenBroadcastTimeout stops a stalled broadcast from keeping its slot
const sessionOpenBroadcastTimeout = 10 * time.Minute

// SendTranslatedQuizSessionOpenNotification tells users that a quiz session
// they have access to is open, each in their own language. Users who share a
// language are sent to together, so a session with many users costs a few
// queries per language, not per user.
// Nothing is sent if the session is no longer open, or is due to be locked.
// Errors and panics are logged, not returned. It blocks until everything is sent, so call
// it in a goroutine with a context that outlives the request.
func SendTranslatedQuizSessionOpenNotification(
	ctx context.Context,
	pushService *Service,
	loadersInstance *loaders.Loaders,
	sessionID string,
	quizID string,
	userIDs []string,
) {
	if pushService == nil || !pushService.IsConfigured() || loadersInstance == nil || len(userIDs) == 0 {
		return
	}
	logger := pushService.logger.With("session_id", sessionID, "quiz_id", quizID)
	// Runs in its own goroutine, where a panic would take down the process
	defer func() {
		if p := recover(); p != nil {
			logger.Error("panic in session open notification", "panic", p, "stack", string(debug.Stack()))
		}
	}()

	sessionOpenBroadcasts <- struct{}{}
	defer func() { <-sessionOpenBroadcasts }()
	ctx, cancel := context.WithTimeout(ctx, sessionOpenBroadcastTimeout)
	defer cancel()

	session, err := pushService.queries.GetQuizSession(ctx, sessionID)
	if err != nil {
		logger.Error("failed to load session for session open notification", "error", err)
		return
	}
	if !acceptsPlayers(session, time.Now()) {
		logger.Info("session is no longer open, no notification sent")
		return
	}
	users, err := pushService.queries.GetSubscribedUserLanguages(ctx, userIDs)
	if err != nil {
		logger.Error("failed to load users for session open notification", "error", err)
		return
	}

	quiz, err := loadersInstance.QuizByIDLoader.Load(ctx, quizID)()
	if err != nil || quiz == nil {
		logger.Error("failed to load quiz for session open notification", "error", err)
		return
	}
	challenge, err := loadersInstance.ChallengeByIDLoader.Load(ctx, quiz.ChallengeID)()
	if err != nil || challenge == nil {
		logger.Error("failed to load challenge for session open notification", "error", err)
		return
	}

	for lang, ids := range groupUsersByLanguage(users) {
		name := challenge.GetName()
		trans, err := loadersInstance.TranslationLoader.Load(ctx, loaders.TranslationKey{
			EntityType: "challenge",
			EntityID:   quiz.ChallengeID,
			LangCode:   lang,
		})()
		if err == nil && trans != nil && trans.Name != nil && *trans.Name != "" {
			name = *trans.Name
		}

		result, err := pushService.SendToUsers(ctx, ids, quizSessionOpenPayload(sessionID, quizID, quiz.ChallengeID, name, lang))
		if err != nil {
			logger.Error("failed to send session open notification", "language", lang, "error", err)
			continue
		}
		logger.Info("session open notification sent",
			slog.String("language", lang),
			slog.Int("users", len(ids)),
			slog.Int("successful", result.SuccessfulDeliveries),
			slog.Int("failed", result.FailedDeliveries),
		)
	}
}

// quizSessionOpenPayload builds the notification for one language. The tag makes
// a device replace an earlier notification about the same session: a user who is
// granted access just as the session opens can be sent two.
func quizSessionOpenPayload(sessionID, quizID, challengeID, name, lang string) PushPayload {
	return PushPayload{
		Title: name,
		Body:  i18n.QuizSessionOpenedMessage(lang),
		Type:  NotificationTypeChallengeAvailable,
		URL:   "/challenges/" + challengeID,
		Tag:   "quiz-session-open-" + sessionID,
		Data: map[string]any{
			"challengeId": challengeID,
			"quizId":      quizID,
			"sessionId":   sessionID,
		},
	}
}

// acceptsPlayers reports whether the session is open and not overdue to be locked.
func acceptsPlayers(session *sqlc.QuizSession, now time.Time) bool {
	return session.State == "OPEN" && (!session.LockAt.Valid || session.LockAt.Time.After(now))
}

// groupUsersByLanguage returns the user IDs by language.
func groupUsersByLanguage(users []*sqlc.GetSubscribedUserLanguagesRow) map[string][]string {
	byLang := make(map[string][]string)
	for _, user := range users {
		byLang[user.Language] = append(byLang[user.Language], user.ID)
	}
	return byLang
}
