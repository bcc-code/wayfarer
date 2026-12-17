package e2e

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/handlers"
	"github.com/bcc-media/wayfarer/internal/handlers/mocks"
	"github.com/bcc-media/wayfarer/internal/services/webhooks"
	"github.com/bcc-media/wayfarer/internal/ulid"
)

// When a scheduler run reaches its time limit while it finishes a session, that
// session must still send its webhook: it is FINISHED, so no later run retries it.
// The sessions after it are left for the next run.
func TestQuizSchedulerRunLimit(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()

	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	projectID := data.ProjectIDs[0]
	queries := dbMgr.DB.Queries

	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer receiver.Close()
	_, err = queries.CreateWebhook(ctx, sqlc.CreateWebhookParams{
		ID:               ulid.NewWebhookID(),
		Projectid:        projectID,
		Name:             "Session finished",
		Url:              receiver.URL,
		Eventtype:        string(webhooks.EventTypeQuizSessionFinished),
		Includeeventdata: true,
		Active:           true,
	})
	require.NoError(t, err)

	quiz, err := queries.CreateQuiz(ctx, sqlc.CreateQuizParams{
		ID:          ulid.NewQuizID(),
		Projectid:   projectID,
		Challengeid: data.ChallengeIDs[projectID][0],
		Name:        "Run limit",
		Description: "Test",
	})
	require.NoError(t, err)

	for range 2 {
		session, err := queries.CreateQuizSession(ctx, sqlc.CreateQuizSessionParams{
			ID:        ulid.NewQuizSessionID(),
			Quizid:    quiz.ID,
			Finishat:  pgtype.Timestamptz{Time: time.Now().Add(-time.Minute), Valid: true},
			Createdby: data.UserIDs[0],
		})
		require.NoError(t, err)
		_, err = queries.UpdateQuizSessionState(ctx, sqlc.UpdateQuizSessionStateParams{
			ID: session.ID, Fromstate: "DRAFT", State: "LOCKED",
		})
		require.NoError(t, err)
	}

	sessionsIn := func(state string) []string {
		rows, err := dbMgr.DB.Pool.Query(ctx,
			`SELECT id FROM quiz_sessions WHERE quiz_id = $1 AND state = $2`, quiz.ID, state)
		require.NoError(t, err)
		ids := []string{}
		for rows.Next() {
			var id string
			require.NoError(t, rows.Scan(&id))
			ids = append(ids, id)
		}
		require.NoError(t, rows.Err())
		return ids
	}
	requireWebhooks := func(sessionIDs []string) {
		t.Helper()
		require.EventuallyWithT(t, func(c *assert.CollectT) {
			var sent []string
			require.NoError(c, dbMgr.DB.Pool.QueryRow(ctx, `
				SELECT coalesce(array_agg(request_payload->'data'->>'session_id'), '{}')
				FROM webhook_logs WHERE response_status_code = 200`).Scan(&sent))
			assert.ElementsMatch(c, sessionIDs, sent)
		}, 5*time.Second, 20*time.Millisecond, "one webhook per finished session")
	}

	testCache, err := testutil.NewTestCache()
	require.NoError(t, err)
	defer testCache.Close()
	settler := mocks.NewMockSessionSettler(t)
	scheduler := &handlers.QuizSchedulerHandler{
		DB:             dbMgr.DB,
		Cache:          testCache,
		WebhookService: webhooks.NewService(queries),
		Settler:        settler,
	}

	// The limit is reached while the first session is being settled
	runCtx, reachLimit := context.WithCancel(ctx)
	defer reachLimit()
	settler.EXPECT().SettleFinishedSession(mock.Anything, mock.Anything).
		RunAndReturn(func(settleCtx context.Context, _ string) error {
			reachLimit()
			assert.NoError(t, settleCtx.Err(), "the limit must not cut off settlement")
			return nil
		}).Once()

	result := scheduler.RunScheduledTransitions(runCtx)

	assert.Equal(t, handlers.QuizSchedulerResponse{Finished: 1, Errors: 1}, result)
	finished := sessionsIn("FINISHED")
	require.Len(t, finished, 1)
	require.Len(t, sessionsIn("LOCKED"), 1, "the limit still stops the run before the next session")
	requireWebhooks(finished)

	// The next run finishes the other session
	settler.EXPECT().SettleFinishedSession(mock.Anything, mock.Anything).Return(nil).Once()

	result = scheduler.RunScheduledTransitions(ctx)

	assert.Equal(t, handlers.QuizSchedulerResponse{Finished: 1}, result)
	finished = sessionsIn("FINISHED")
	require.Len(t, finished, 2)
	requireWebhooks(finished)
}
