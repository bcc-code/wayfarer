package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/firebase"
	"github.com/bcc-media/wayfarer/internal/services/webhooks"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// QuizSchedulerHandler handles scheduled quiz session state transitions
type QuizSchedulerHandler struct {
	DB              *database.DB
	FirebaseService *firebase.Service
	WebhookService  *webhooks.Service
	Cache           *cache.CacheWithRegistry
	// Settler auto-submits and pays out a session the scheduler finished, the
	// same way finishQuizSession does. If nil, finished sessions are only
	// auto-submitted and their bets stay unpaid.
	Settler SessionSettler
}

// SessionSettler settles a session that was just moved to FINISHED: it waits
// for in-flight answers, auto-submits open submissions and pays out bets.
// Implemented by api.Resolver.
type SessionSettler interface {
	SettleFinishedSession(ctx context.Context, sessionID string) error
}

// QuizSchedulerResponse contains the results of processing scheduled transitions
type QuizSchedulerResponse struct {
	Opened   int `json:"opened"`
	Locked   int `json:"locked"`
	Finished int `json:"finished"`
	Errors   int `json:"errors"`
}

// ProcessScheduledTransitions runs the quiz scheduler once, on demand. The
// backend also runs it on its own (QuizSchedulerLoop).
func (h *QuizSchedulerHandler) ProcessScheduledTransitions(c *gin.Context) {
	slog.Info("quiz_scheduler: starting scheduled transitions")

	response := h.RunScheduledTransitions(c.Request.Context())

	slog.Info("quiz_scheduler: scheduled transitions complete",
		"opened", response.Opened,
		"locked", response.Locked,
		"finished", response.Finished,
		"errors", response.Errors,
	)

	c.JSON(http.StatusOK, response)
}

// RunScheduledTransitions opens, locks and finishes every session whose
// scheduled time has passed, in that order.
func (h *QuizSchedulerHandler) RunScheduledTransitions(ctx context.Context) QuizSchedulerResponse {
	response := QuizSchedulerResponse{}

	opened, openErrors := h.processOpenTransitions(ctx)
	response.Opened = opened
	response.Errors += openErrors

	locked, lockErrors := h.processLockTransitions(ctx)
	response.Locked = locked
	response.Errors += lockErrors

	finished, finishErrors := h.processFinishTransitions(ctx)
	response.Finished = finished
	response.Errors += finishErrors

	return response
}

// processOpenTransitions opens sessions that have reached their open_at time
func (h *QuizSchedulerHandler) processOpenTransitions(ctx context.Context) (int, int) {
	sessions, err := h.DB.Queries.GetSessionsPendingOpen(ctx)
	if err != nil {
		slog.Error("quiz_scheduler: failed to get pending open sessions", "error", err)
		return 0, 1
	}

	opened := 0
	failed := 0

	for _, session := range sessions {
		_, err := h.DB.Queries.UpdateQuizSessionState(ctx, sqlc.UpdateQuizSessionStateParams{
			ID:        session.ID,
			Fromstate: "DRAFT",
			State:     "OPEN",
		})
		if errors.Is(err, pgx.ErrNoRows) {
			// Moved by a concurrent call (an admin or another scheduler run),
			// which handles the transition
			continue
		}
		if err != nil {
			slog.Error("quiz_scheduler: failed to open session",
				"session_id", session.ID,
				"error", err,
			)
			failed++
			continue
		}

		// Drop the cached session row and per-user session caches so the
		// transition is visible immediately
		if h.Cache != nil {
			h.Cache.InvalidateQuizSession(session.ID)
			h.Cache.InvalidateQuizSessionAccess()
		}

		// Get quiz for project ID
		quiz, err := h.DB.Queries.GetQuizByID(ctx, session.QuizID)
		if err != nil {
			slog.Error("quiz_scheduler: failed to get quiz",
				"session_id", session.ID,
				"quiz_id", session.QuizID,
				"error", err,
			)
		} else if h.FirebaseService != nil {
			go h.FirebaseService.NotifyProjectQuizSessions(context.Background(), quiz.ProjectID)
		}

		slog.Info("quiz_scheduler: opened session",
			"session_id", session.ID,
			"quiz_id", session.QuizID,
		)
		opened++
	}

	return opened, failed
}

// processLockTransitions locks sessions that have reached their lock_at time
func (h *QuizSchedulerHandler) processLockTransitions(ctx context.Context) (int, int) {
	sessions, err := h.DB.Queries.GetSessionsPendingLock(ctx)
	if err != nil {
		slog.Error("quiz_scheduler: failed to get pending lock sessions", "error", err)
		return 0, 1
	}

	locked := 0
	failed := 0

	for _, session := range sessions {
		_, err := h.DB.Queries.UpdateQuizSessionState(ctx, sqlc.UpdateQuizSessionStateParams{
			ID:        session.ID,
			Fromstate: "OPEN",
			State:     "LOCKED",
		})
		if errors.Is(err, pgx.ErrNoRows) {
			// Moved by a concurrent call (an admin or another scheduler run),
			// which handles the transition
			continue
		}
		if err != nil {
			slog.Error("quiz_scheduler: failed to lock session",
				"session_id", session.ID,
				"error", err,
			)
			failed++
			continue
		}

		// Drop the cached session row and per-user session caches so the
		// transition is visible immediately (startQuizSession checks state)
		if h.Cache != nil {
			h.Cache.InvalidateQuizSession(session.ID)
			h.Cache.InvalidateQuizSessionAccess()
		}

		// Get quiz for project ID
		quiz, err := h.DB.Queries.GetQuizByID(ctx, session.QuizID)
		if err != nil {
			slog.Error("quiz_scheduler: failed to get quiz",
				"session_id", session.ID,
				"quiz_id", session.QuizID,
				"error", err,
			)
		} else if h.FirebaseService != nil {
			go h.FirebaseService.NotifyProjectQuizSessions(context.Background(), quiz.ProjectID)
		}

		slog.Info("quiz_scheduler: locked session",
			"session_id", session.ID,
			"quiz_id", session.QuizID,
		)
		locked++
	}

	return locked, failed
}

// processFinishTransitions finishes sessions that have reached their finish_at time
func (h *QuizSchedulerHandler) processFinishTransitions(ctx context.Context) (int, int) {
	sessions, err := h.DB.Queries.GetSessionsPendingFinish(ctx)
	if err != nil {
		slog.Error("quiz_scheduler: failed to get pending finish sessions", "error", err)
		return 0, 1
	}

	finished := 0
	failed := 0

	for _, session := range sessions {
		// Update state to FINISHED first to prevent duplicate processing on retry
		_, err := h.DB.Queries.UpdateQuizSessionState(ctx, sqlc.UpdateQuizSessionStateParams{
			ID:        session.ID,
			Fromstate: "LOCKED",
			State:     "FINISHED",
		})
		if errors.Is(err, pgx.ErrNoRows) {
			// Moved by a concurrent call (an admin or another scheduler run),
			// which handles the transition
			continue
		}
		if err != nil {
			slog.Error("quiz_scheduler: failed to finish session",
				"session_id", session.ID,
				"error", err,
			)
			failed++
			continue
		}

		// The run's time limit must not cut off the rest: no later run picks up
		// a FINISHED session
		finishCtx := context.WithoutCancel(ctx)

		// Auto-submit and pay out bets before notifying clients and webhooks,
		// as finishQuizSession does. Failures are logged, not counted - state
		// is already FINISHED, and finishing again from the admin retries.
		if h.Settler != nil {
			if err := h.Settler.SettleFinishedSession(finishCtx, session.ID); err != nil {
				slog.Error("quiz_scheduler: failed to settle session",
					"session_id", session.ID,
					"error", err,
				)
			}
		} else if err := h.DB.Queries.AutoSubmitSessionSubmissions(finishCtx, session.ID); err != nil {
			slog.Error("quiz_scheduler: failed to auto-submit submissions",
				"session_id", session.ID,
				"error", err,
			)
		}

		// Drop the cached session row and per-user session caches so the
		// transition is visible immediately
		if h.Cache != nil {
			h.Cache.InvalidateQuizSession(session.ID)
			h.Cache.InvalidateQuizSessionAccess()
		}

		// Invalidate cache for affected users
		if h.Cache != nil {
			submissions, subErr := h.DB.Queries.GetSessionSubmissionsWithUserData(finishCtx, session.ID)
			if subErr != nil {
				slog.Warn("quiz_scheduler: failed to get submissions for cache invalidation",
					"session_id", session.ID,
					"error", subErr,
				)
			} else {
				for _, sub := range submissions {
					h.Cache.InvalidateUser(sub.UserID)
					h.Cache.InvalidateUserQuizSubmissions(sub.UserID)
					h.Cache.InvalidateQuizSubmission(sub.SubmissionID)
				}
			}
		}

		// Get quiz for project ID and webhook dispatch
		quiz, err := h.DB.Queries.GetQuizByID(finishCtx, session.QuizID)
		if err != nil {
			slog.Error("quiz_scheduler: failed to get quiz",
				"session_id", session.ID,
				"quiz_id", session.QuizID,
				"error", err,
			)
			failed++
			continue
		}

		// Invalidate project cache for leaderboard updates
		if h.Cache != nil {
			h.Cache.InvalidateProject(quiz.ProjectID)
		}

		// Notify Firestore
		if h.FirebaseService != nil {
			go h.FirebaseService.NotifyProjectQuizSessions(context.Background(), quiz.ProjectID)
		}

		// Dispatch webhook
		if h.WebhookService != nil {
			go h.dispatchFinishedWebhook(session, quiz)
		}

		slog.Info("quiz_scheduler: finished session",
			"session_id", session.ID,
			"quiz_id", session.QuizID,
		)
		finished++
	}

	return finished, failed
}

// dispatchFinishedWebhook builds and dispatches the webhook for a finished session
func (h *QuizSchedulerHandler) dispatchFinishedWebhook(session *sqlc.QuizSession, quiz *sqlc.GetQuizByIDRow) {
	ctx := context.Background()

	submissions, err := h.DB.Queries.GetSessionSubmissionsWithUserData(ctx, session.ID)
	if err != nil {
		slog.Error("quiz_scheduler: failed to get session submissions for webhook",
			"session_id", session.ID,
			"error", err,
		)
		return
	}

	results := make([]webhooks.QuizUserResult, 0, len(submissions))
	for _, sub := range submissions {
		var scorePercent *float64
		if sub.Score != nil && sub.MaxScore != nil && *sub.MaxScore > 0 {
			percent := float64(*sub.Score) / float64(*sub.MaxScore) * 100
			scorePercent = &percent
		}

		results = append(results, webhooks.QuizUserResult{
			UserID:        sub.UserID,
			MembersID:     sub.MembersID,
			ChurchID:      sub.ChurchID,
			Score:         sub.Score,
			MaxScore:      sub.MaxScore,
			ScorePercent:  scorePercent,
			Completed:     sub.Completed,
			AutoSubmitted: sub.AutoSubmitted,
		})
	}

	sessionName := ""
	if session.Name != nil {
		sessionName = *session.Name
	}

	h.WebhookService.DispatchQuizSessionFinished(ctx, quiz.ProjectID, webhooks.QuizSessionFinishedData{
		SessionID:   session.ID,
		SessionName: sessionName,
		QuizID:      quiz.ID,
		QuizName:    quiz.Name,
		ChallengeID: quiz.ChallengeID,
		FinishedAt:  time.Now().UTC(),
		Results:     results,
	})
}
