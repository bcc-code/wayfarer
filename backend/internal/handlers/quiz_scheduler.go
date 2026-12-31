package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/services/webhooks"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"
)

// QuizSchedulerHandler handles scheduled quiz session state transitions
type QuizSchedulerHandler struct {
	DB             *database.DB
	Notifier       QuizSessionNotifier
	WebhookService *webhooks.Service
	Cache          *cache.CacheWithRegistry
	// Settler auto-submits and pays out a session the scheduler finished, the
	// same way finishQuizSession does. If nil, finished sessions are only
	// auto-submitted and their bets stay unpaid.
	Settler SessionSettler
	// OpenNotifier sends push notifications for sessions the scheduler opened.
	// If nil, none are sent.
	OpenNotifier SessionOpenNotifier
}

// QuizSessionNotifier pings a project's clients that its quiz sessions changed.
// Implemented by firebase.Service.
type QuizSessionNotifier interface {
	NotifyProjectQuizSessions(ctx context.Context, projectID string) error
}

// SessionSettler settles a session that was just moved to FINISHED: it waits
// for in-flight answers, auto-submits open submissions and pays out bets.
// Implemented by api.Resolver.
type SessionSettler interface {
	SettleFinishedSession(ctx context.Context, sessionID string) error
}

// SessionOpenNotifier sends a push notification to everyone with access to a
// session that was just opened. It returns when the recipients are known and
// sends in the background.
// Implemented by api.Resolver.
type SessionOpenNotifier interface {
	NotifyQuizSessionOpened(ctx context.Context, sessionID, quizID string) error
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
	sessions, err := h.DB.Queries.OpenDueSessions(ctx)
	if err != nil {
		slog.Error("quiz_scheduler: failed to open due sessions", "error", err)
		return 0, 1
	}
	failed := h.announce(ctx, "opened", sessions, nil)
	// After announce has dropped the caches, so a user who taps the push sees the
	// open session. Not cut off by the run's time limit: they have already moved
	h.notifyOpened(context.WithoutCancel(ctx), sessions)
	return len(sessions), failed
}

// notifyOpened pushes to the users of the opened sessions. Failures are logged,
// not counted, like the other notifications.
func (h *QuizSchedulerHandler) notifyOpened(ctx context.Context, sessions []*sqlc.QuizSession) {
	if h.OpenNotifier == nil {
		return
	}
	for _, session := range sessions {
		if err := h.OpenNotifier.NotifyQuizSessionOpened(ctx, session.ID, session.QuizID); err != nil {
			slog.Error("quiz_scheduler: failed to notify users about opened session",
				"session_id", session.ID,
				"error", err,
			)
		}
	}
}

// processLockTransitions locks sessions that have reached their lock_at time
func (h *QuizSchedulerHandler) processLockTransitions(ctx context.Context) (int, int) {
	sessions, err := h.DB.Queries.LockDueSessions(ctx)
	if err != nil {
		slog.Error("quiz_scheduler: failed to lock due sessions", "error", err)
		return 0, 1
	}
	return len(sessions), h.announce(ctx, "locked", sessions, nil)
}

// announce makes a step's transitions visible: it drops the sessions' caches and
// pings the clients of each project once, however many of its sessions moved,
// because every ping makes all of them refetch. quizzes are the sessions'
// quizzes, loaded here when nil. It returns the number of errors.
func (h *QuizSchedulerHandler) announce(ctx context.Context, step string, sessions []*sqlc.QuizSession, quizzes map[string]*sqlc.GetQuizzesByIDsRow) int {
	if len(sessions) == 0 {
		return 0
	}
	failed := 0
	if quizzes == nil {
		var err error
		// Not cut off by the run's time limit: the sessions have already moved
		quizzes, err = h.loadQuizzes(context.WithoutCancel(ctx), sessions)
		if err != nil {
			slog.Error("quiz_scheduler: failed to get quizzes, clients not pinged", "step", step, "error", err)
			failed++
		}
	}

	perProject := map[string]int{}
	for _, session := range sessions {
		if h.Cache != nil {
			h.Cache.InvalidateQuizSession(session.ID)
		}
		if quiz := quizzes[session.QuizID]; quiz != nil {
			perProject[quiz.ProjectID]++
		}
		slog.Info("quiz_scheduler: "+step+" session",
			"session_id", session.ID,
			"quiz_id", session.QuizID,
		)
	}
	if h.Cache != nil {
		h.Cache.InvalidateQuizSessionAccess()
	}

	for projectID, count := range perProject {
		if h.Cache != nil && step == "finished" {
			h.Cache.InvalidateProject(projectID) // payouts change the leaderboards
		}
		if h.Notifier != nil {
			go h.Notifier.NotifyProjectQuizSessions(context.Background(), projectID)
		}
		// One line per ping: the load test replays them (loadtest-lt.sh)
		slog.Info("quiz_scheduler: pinged project",
			"project_id", projectID,
			"step", step,
			"sessions", count,
		)
	}
	return failed
}

// loadQuizzes returns the sessions' quizzes by ID.
func (h *QuizSchedulerHandler) loadQuizzes(ctx context.Context, sessions []*sqlc.QuizSession) (map[string]*sqlc.GetQuizzesByIDsRow, error) {
	byID := map[string]*sqlc.GetQuizzesByIDsRow{}
	for _, session := range sessions {
		byID[session.QuizID] = nil
	}
	rows, err := h.DB.Queries.GetQuizzesByIDs(ctx, slices.Collect(maps.Keys(byID)))
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		byID[row.ID] = row
	}
	return byID, nil
}

// finishConcurrency is how many sessions a run finishes at once
const finishConcurrency = 8

// processFinishTransitions finishes sessions that have reached their finish_at time
func (h *QuizSchedulerHandler) processFinishTransitions(ctx context.Context) (int, int) {
	sessions, err := h.DB.Queries.GetSessionsPendingFinish(ctx)
	if err != nil {
		slog.Error("quiz_scheduler: failed to get pending finish sessions", "error", err)
		return 0, 1
	}
	if len(sessions) == 0 {
		return 0, 0
	}
	// Before any session is FINISHED: the webhook needs the quiz, and no later
	// run picks up a FINISHED session
	quizzes, err := h.loadQuizzes(ctx, sessions)
	if err != nil {
		slog.Error("quiz_scheduler: failed to get quizzes, no session finished", "error", err)
		return 0, 1
	}

	var (
		mu      sync.Mutex
		moved   []*sqlc.QuizSession
		failed  int
		skipped int
		group   errgroup.Group
	)
	group.SetLimit(finishConcurrency)
	for _, session := range sessions {
		group.Go(func() error {
			// The run's time limit is checked between sessions and never cuts one off
			if ctx.Err() != nil {
				mu.Lock()
				defer mu.Unlock()
				skipped++
				return nil
			}
			ok, err := h.finishSession(context.WithoutCancel(ctx), session, quizzes[session.QuizID])
			mu.Lock()
			defer mu.Unlock()
			if ok {
				moved = append(moved, session)
			}
			if err != nil {
				slog.Error("quiz_scheduler: failed to finish session",
					"session_id", session.ID,
					"error", err,
				)
				failed++
			}
			return nil
		})
	}
	_ = group.Wait()

	if skipped > 0 {
		slog.Error("quiz_scheduler: time limit reached, sessions left for the next run", "sessions", skipped)
		failed++
	}
	failed += h.announce(ctx, "finished", moved, quizzes)
	return len(moved), failed
}

// finishSession finishes one session, settles it and sends its webhook. moved
// is true when this call made the transition, also if a later step failed.
func (h *QuizSchedulerHandler) finishSession(ctx context.Context, session *sqlc.QuizSession, quiz *sqlc.GetQuizzesByIDsRow) (moved bool, err error) {
	// Runs in its own goroutine, where a panic would take down the process
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v\n%s", p, debug.Stack())
		}
	}()

	// Update state to FINISHED first to prevent duplicate processing on retry
	_, err = h.DB.Queries.UpdateQuizSessionState(ctx, sqlc.UpdateQuizSessionStateParams{
		ID:        session.ID,
		Fromstate: "LOCKED",
		State:     "FINISHED",
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// Moved by a concurrent call (an admin or another scheduler run),
		// which handles the transition
		return false, nil
	}
	if err != nil {
		return false, err
	}
	moved = true
	if h.Cache != nil {
		h.Cache.InvalidateQuizSession(session.ID)
	}

	// Auto-submit and pay out bets before notifying clients and webhooks,
	// as finishQuizSession does. Failures are logged, not counted - state
	// is already FINISHED, and finishing again from the admin retries.
	if h.Settler != nil {
		if err := h.Settler.SettleFinishedSession(ctx, session.ID); err != nil {
			slog.Error("quiz_scheduler: failed to settle session",
				"session_id", session.ID,
				"error", err,
			)
		}
	} else if err := h.DB.Queries.AutoSubmitSessionSubmissions(ctx, session.ID); err != nil {
		slog.Error("quiz_scheduler: failed to auto-submit submissions",
			"session_id", session.ID,
			"error", err,
		)
	}

	// Invalidate cache for affected users
	if h.Cache != nil {
		submissions, subErr := h.DB.Queries.GetSessionSubmissionsWithUserData(ctx, session.ID)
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

	if h.WebhookService != nil && quiz != nil {
		go h.dispatchFinishedWebhook(session, quiz)
	}
	return true, nil
}

// dispatchFinishedWebhook builds and dispatches the webhook for a finished session
func (h *QuizSchedulerHandler) dispatchFinishedWebhook(session *sqlc.QuizSession, quiz *sqlc.GetQuizzesByIDsRow) {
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
