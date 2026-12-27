package handlers_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/bcc-media/wayfarer/internal/handlers"
	"github.com/bcc-media/wayfarer/internal/handlers/mocks"
)

func TestQuizSchedulerLoop(t *testing.T) {
	const interval = 5 * time.Millisecond

	t.Run("runs the scheduler on every tick and not after Stop", func(t *testing.T) {
		runner := mocks.NewMockScheduledTransitionRunner(t)
		var runs atomic.Int32
		runner.EXPECT().RunScheduledTransitions(mock.Anything).
			RunAndReturn(func(context.Context) handlers.QuizSchedulerResponse {
				runs.Add(1)
				return handlers.QuizSchedulerResponse{}
			})

		loop := handlers.NewQuizSchedulerLoop(runner, interval)
		loop.Start(context.Background())
		require.Eventually(t, func() bool { return runs.Load() >= 3 }, time.Second, time.Millisecond)

		loop.Stop()
		afterStop := runs.Load()
		time.Sleep(10 * interval)
		assert.Equal(t, afterStop, runs.Load(), "no run may start after Stop")
	})

	t.Run("Stop waits for the run in progress without cancelling it", func(t *testing.T) {
		runner := mocks.NewMockScheduledTransitionRunner(t)
		started := make(chan context.Context, 1)
		release := make(chan struct{})
		runner.EXPECT().RunScheduledTransitions(mock.Anything).
			RunAndReturn(func(ctx context.Context) handlers.QuizSchedulerResponse {
				started <- ctx
				<-release
				return handlers.QuizSchedulerResponse{Finished: 1}
			}).Once()

		loop := handlers.NewQuizSchedulerLoop(runner, interval)
		loop.Start(context.Background())

		var runCtx context.Context
		select {
		case runCtx = <-started:
		case <-time.After(time.Second):
			t.Fatal("the scheduler never ran")
		}

		stopped := make(chan struct{})
		go func() {
			loop.Stop()
			close(stopped)
		}()

		select {
		case <-stopped:
			t.Fatal("Stop returned while a run was in progress")
		case <-time.After(10 * interval):
		}
		assert.NoError(t, runCtx.Err(), "Stop must not cancel the run in progress")
		_, hasDeadline := runCtx.Deadline()
		assert.True(t, hasDeadline, "a run must have a time limit")

		close(release)
		select {
		case <-stopped:
		case <-time.After(time.Second):
			t.Fatal("Stop did not return after the run finished")
		}
	})

	t.Run("a run that panics does not stop the loop", func(t *testing.T) {
		runner := mocks.NewMockScheduledTransitionRunner(t)
		var runs atomic.Int32
		runner.EXPECT().RunScheduledTransitions(mock.Anything).
			RunAndReturn(func(context.Context) handlers.QuizSchedulerResponse {
				if runs.Add(1) == 1 {
					panic("settle failed")
				}
				return handlers.QuizSchedulerResponse{}
			})

		loop := handlers.NewQuizSchedulerLoop(runner, interval)
		loop.Start(context.Background())
		defer loop.Stop()

		require.Eventually(t, func() bool { return runs.Load() >= 2 }, time.Second, time.Millisecond)
	})

	t.Run("Stop without Start returns", func(t *testing.T) {
		loop := handlers.NewQuizSchedulerLoop(mocks.NewMockScheduledTransitionRunner(t), interval)
		loop.Stop()
	})
}
