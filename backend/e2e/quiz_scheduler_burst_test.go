package e2e

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bcc-media/wayfarer/cmd/seed/seeders"
	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/handlers"
	"github.com/bcc-media/wayfarer/internal/handlers/mocks"
	"github.com/bcc-media/wayfarer/internal/services/webhooks"
	"github.com/bcc-media/wayfarer/internal/ulid"
)

// schedulerEnv is a seeded database where every quiz_session_finished webhook is
// received and logged.
type schedulerEnv struct {
	dbMgr *testutil.TestDBManager
	data  *seeders.SeededData
}

func newSchedulerEnv(t *testing.T) *schedulerEnv {
	t.Helper()
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(receiver.Close)
	for _, projectID := range data.ProjectIDs {
		_, err = dbMgr.DB.Queries.CreateWebhook(ctx, sqlc.CreateWebhookParams{
			ID:               ulid.NewWebhookID(),
			Projectid:        projectID,
			Name:             "Session finished",
			Url:              receiver.URL,
			Eventtype:        string(webhooks.EventTypeQuizSessionFinished),
			Includeeventdata: true,
			Active:           true,
		})
		require.NoError(t, err)
	}
	return &schedulerEnv{dbMgr: dbMgr, data: data}
}

// scheduler is one backend process: it has its own cache.
func (e *schedulerEnv) scheduler(t *testing.T, settler handlers.SessionSettler, notifier handlers.QuizSessionNotifier) *handlers.QuizSchedulerHandler {
	t.Helper()
	testCache, err := testutil.NewTestCache()
	require.NoError(t, err)
	t.Cleanup(testCache.Close)
	return &handlers.QuizSchedulerHandler{
		DB:             e.dbMgr.DB,
		Cache:          testCache,
		Notifier:       notifier,
		WebhookService: webhooks.NewService(e.dbMgr.DB.Queries),
		Settler:        settler,
	}
}

// sessions creates n sessions of a new quiz in the given state, with all their
// times in the past, and returns their IDs.
func (e *schedulerEnv) sessions(t *testing.T, projectID, state string, n int) []string {
	t.Helper()
	ctx := context.Background()
	quiz, err := e.dbMgr.DB.Queries.CreateQuiz(ctx, sqlc.CreateQuizParams{
		ID:          ulid.NewQuizID(),
		Projectid:   projectID,
		Challengeid: e.data.ChallengeIDs[projectID][0],
		Name:        "Scheduled",
		Description: "Test",
	})
	require.NoError(t, err)

	due := pgtype.Timestamptz{Time: time.Now().Add(-time.Minute), Valid: true}
	ids := make([]string, n)
	for i := range ids {
		ids[i] = ulid.NewQuizSessionID()
		_, err := e.dbMgr.DB.Queries.CreateQuizSession(ctx, sqlc.CreateQuizSessionParams{
			ID: ids[i], Quizid: quiz.ID, Openat: due, Lockat: due, Finishat: due, Createdby: e.data.UserIDs[0],
		})
		require.NoError(t, err)
	}
	_, err = e.dbMgr.DB.Pool.Exec(ctx, `UPDATE quiz_sessions SET state = $2 WHERE id = ANY($1)`, ids, state)
	require.NoError(t, err)
	return ids
}

// inState returns which of the sessions are in the given state.
func (e *schedulerEnv) inState(t *testing.T, ids []string, state string) []string {
	t.Helper()
	var found []string
	require.NoError(t, e.dbMgr.DB.Pool.QueryRow(context.Background(), `
		SELECT coalesce(array_agg(id::text), '{}') FROM quiz_sessions WHERE id = ANY($1) AND state = $2`,
		ids, state).Scan(&found))
	return found
}

// requireWebhooks waits until exactly these sessions sent one webhook each.
func (e *schedulerEnv) requireWebhooks(t *testing.T, sessionIDs []string) {
	t.Helper()
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		var sent []string
		require.NoError(c, e.dbMgr.DB.Pool.QueryRow(context.Background(), `
			SELECT coalesce(array_agg(request_payload->'data'->>'session_id'), '{}')
			FROM webhook_logs WHERE response_status_code = 200`).Scan(&sent))
		assert.ElementsMatch(c, sessionIDs, sent)
	}, 10*time.Second, 20*time.Millisecond, "one webhook per finished session")
}

// calls counts calls per ID from several goroutines.
type calls struct {
	mu   sync.Mutex
	byID map[string]int
}

func (c *calls) add(id string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byID == nil {
		c.byID = map[string]int{}
	}
	c.byID[id]++
	total := 0
	for _, n := range c.byID {
		total += n
	}
	return total
}

func (c *calls) get() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return maps.Clone(c.byID)
}

func onceEach(ids []string) map[string]int {
	want := map[string]int{}
	for _, id := range ids {
		want[id] = 1
	}
	return want
}

func TestQuizSchedulerBurst(t *testing.T) {
	ctx := context.Background()

	t.Run("each project is pinged once per step, however many sessions moved", func(t *testing.T) {
		env := newSchedulerEnv(t)
		projectA, projectB := env.data.ProjectIDs[0], env.data.ProjectIDs[1]
		a := env.sessions(t, projectA, "DRAFT", 12)
		b := env.sessions(t, projectB, "DRAFT", 3)

		settler := mocks.NewMockSessionSettler(t)
		settler.EXPECT().SettleFinishedSession(mock.Anything, mock.Anything).Return(nil)
		notifier := mocks.NewMockQuizSessionNotifier(t)
		var pings calls
		notifier.EXPECT().NotifyProjectQuizSessions(mock.Anything, mock.Anything).
			RunAndReturn(func(_ context.Context, projectID string) error {
				pings.add(projectID)
				return nil
			})

		result := env.scheduler(t, settler, notifier).RunScheduledTransitions(ctx)

		assert.Equal(t, handlers.QuizSchedulerResponse{Opened: 15, Locked: 15, Finished: 15}, result)
		want := map[string]int{projectA: 3, projectB: 3} // open, lock, finish
		require.Eventually(t, func() bool { return maps.Equal(want, pings.get()) }, 2*time.Second, 5*time.Millisecond)
		env.requireWebhooks(t, append(a, b...))
		assert.Equal(t, want, pings.get(), "no further pings")
	})

	t.Run("clients are pinged after every session is settled", func(t *testing.T) {
		env := newSchedulerEnv(t)
		ids := env.sessions(t, env.data.ProjectIDs[0], "LOCKED", 20)

		var settled calls
		settler := mocks.NewMockSessionSettler(t)
		settler.EXPECT().SettleFinishedSession(mock.Anything, mock.Anything).
			RunAndReturn(func(_ context.Context, id string) error {
				time.Sleep(5 * time.Millisecond)
				settled.add(id)
				return nil
			})
		settledAtPing := make(chan int, 1)
		notifier := mocks.NewMockQuizSessionNotifier(t)
		notifier.EXPECT().NotifyProjectQuizSessions(mock.Anything, env.data.ProjectIDs[0]).
			RunAndReturn(func(context.Context, string) error {
				settledAtPing <- len(settled.get())
				return nil
			}).Once()

		env.scheduler(t, settler, notifier).RunScheduledTransitions(ctx)

		select {
		case n := <-settledAtPing:
			assert.Equal(t, len(ids), n)
		case <-time.After(2 * time.Second):
			t.Fatal("clients were never pinged")
		}
		env.requireWebhooks(t, ids)
	})

	t.Run("two schedulers at once act on each session once", func(t *testing.T) {
		env := newSchedulerEnv(t)
		ids := slices.Concat(
			env.sessions(t, env.data.ProjectIDs[0], "DRAFT", 60),
			env.sessions(t, env.data.ProjectIDs[0], "OPEN", 60),
			env.sessions(t, env.data.ProjectIDs[1], "LOCKED", 60),
		)

		var settled calls
		settler := mocks.NewMockSessionSettler(t)
		settler.EXPECT().SettleFinishedSession(mock.Anything, mock.Anything).
			RunAndReturn(func(_ context.Context, id string) error {
				settled.add(id)
				return nil
			})

		var results [2]handlers.QuizSchedulerResponse
		begin := make(chan struct{})
		var wg sync.WaitGroup
		for i := range results {
			scheduler := env.scheduler(t, settler, nil)
			wg.Go(func() {
				<-begin
				results[i] = scheduler.RunScheduledTransitions(ctx)
			})
		}
		close(begin)
		wg.Wait()

		assert.Equal(t, 60, results[0].Opened+results[1].Opened)
		assert.Equal(t, 120, results[0].Locked+results[1].Locked)
		assert.Equal(t, 180, results[0].Finished+results[1].Finished)
		assert.Zero(t, results[0].Errors+results[1].Errors)
		assert.Equal(t, onceEach(ids), settled.get())
		env.requireWebhooks(t, ids)
	})

	t.Run("a player joining the session does not delay its lock", func(t *testing.T) {
		env := newSchedulerEnv(t)
		id := env.sessions(t, env.data.ProjectIDs[0], "OPEN", 1)[0]
		_, err := env.dbMgr.DB.Pool.Exec(ctx, `UPDATE quiz_sessions SET finish_at = NULL WHERE id = $1`, id)
		require.NoError(t, err)

		// The lock an uncommitted submission holds on its session (foreign key)
		tx, err := env.dbMgr.DB.Pool.Begin(ctx)
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(ctx) }()
		_, err = tx.Exec(ctx, `SELECT id FROM quiz_sessions WHERE id = $1 FOR KEY SHARE`, id)
		require.NoError(t, err)

		runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		result := env.scheduler(t, nil, nil).RunScheduledTransitions(runCtx)

		assert.Equal(t, handlers.QuizSchedulerResponse{Locked: 1}, result)
		assert.Equal(t, []string{id}, env.inState(t, []string{id}, "LOCKED"))
	})

	t.Run("a session that fails or panics does not stop the others", func(t *testing.T) {
		env := newSchedulerEnv(t)
		ids := env.sessions(t, env.data.ProjectIDs[0], "LOCKED", 20)
		failing, panicking := ids[3], ids[7]

		settler := mocks.NewMockSessionSettler(t)
		settler.EXPECT().SettleFinishedSession(mock.Anything, mock.Anything).
			RunAndReturn(func(_ context.Context, id string) error {
				switch id {
				case failing:
					return errors.New("settle failed")
				case panicking:
					panic("settle panicked")
				}
				return nil
			})
		pinged := make(chan struct{}, 1)
		notifier := mocks.NewMockQuizSessionNotifier(t)
		notifier.EXPECT().NotifyProjectQuizSessions(mock.Anything, mock.Anything).
			RunAndReturn(func(context.Context, string) error {
				pinged <- struct{}{}
				return nil
			}).Once()

		result := env.scheduler(t, settler, notifier).RunScheduledTransitions(ctx)

		assert.Equal(t, handlers.QuizSchedulerResponse{Finished: 20, Errors: 1}, result)
		assert.ElementsMatch(t, ids, env.inState(t, ids, "FINISHED"))
		select {
		case <-pinged:
		case <-time.After(2 * time.Second):
			t.Fatal("clients were never pinged")
		}
		env.requireWebhooks(t, slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == panicking }))
	})
}
