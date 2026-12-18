package e2e

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bcc-media/wayfarer/internal/handlers"
	"github.com/bcc-media/wayfarer/internal/handlers/mocks"
)

// When a scheduler run reaches its time limit while it finishes sessions, the
// ones it started must still be settled and send their webhook: they are
// FINISHED, so no later run retries them. The rest is left for the next run.
func TestQuizSchedulerRunLimit(t *testing.T) {
	ctx := context.Background()
	env := newSchedulerEnv(t)
	// More than a run finishes at once
	ids := env.sessions(t, env.data.ProjectIDs[0], "LOCKED", 40)

	runCtx, reachLimit := context.WithCancel(ctx)
	defer reachLimit()
	var settled calls
	settler := mocks.NewMockSessionSettler(t)
	settler.EXPECT().SettleFinishedSession(mock.Anything, mock.Anything).
		RunAndReturn(func(settleCtx context.Context, id string) error {
			reachLimit() // while the first session is being settled
			assert.NoError(t, settleCtx.Err(), "the limit must not cut off settlement")
			settled.add(id)
			return nil
		})
	scheduler := env.scheduler(t, settler, nil)

	result := scheduler.RunScheduledTransitions(runCtx)

	finished := env.inState(t, ids, "FINISHED")
	require.NotEmpty(t, finished)
	assert.NotEmpty(t, env.inState(t, ids, "LOCKED"), "the limit still stops the run")
	assert.Equal(t, handlers.QuizSchedulerResponse{Finished: len(finished), Errors: 1}, result)
	assert.Equal(t, onceEach(finished), settled.get())
	env.requireWebhooks(t, finished)

	result = scheduler.RunScheduledTransitions(ctx)

	assert.Equal(t, handlers.QuizSchedulerResponse{Finished: len(ids) - len(finished)}, result)
	assert.ElementsMatch(t, ids, env.inState(t, ids, "FINISHED"))
	assert.Equal(t, onceEach(ids), settled.get())
	env.requireWebhooks(t, ids)
}
