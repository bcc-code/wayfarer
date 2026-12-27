package handlers

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"
)

// QuizSchedulerInterval is how often the backend runs the quiz scheduler.
const QuizSchedulerInterval = 10 * time.Second

// quizSchedulerRunTimeout is how long a run keeps starting work. Sessions it is
// already finishing are not cut off.
const quizSchedulerRunTimeout = 2 * time.Minute

// ScheduledTransitionRunner runs the quiz scheduler once.
type ScheduledTransitionRunner interface {
	RunScheduledTransitions(ctx context.Context) QuizSchedulerResponse
}

// QuizSchedulerLoop runs the quiz scheduler in the background.
type QuizSchedulerLoop struct {
	runner   ScheduledTransitionRunner
	interval time.Duration
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

func NewQuizSchedulerLoop(runner ScheduledTransitionRunner, interval time.Duration) *QuizSchedulerLoop {
	return &QuizSchedulerLoop{runner: runner, interval: interval}
}

// Start runs the scheduler every interval until Stop is called.
func (l *QuizSchedulerLoop) Start(ctx context.Context) {
	ctx, l.cancel = context.WithCancel(ctx)
	l.wg.Add(1)
	go l.loop(ctx)
}

// Stop starts no new run and waits for the one in progress without cancelling
// it: finishing a session settles its bets after the state has changed.
func (l *QuizSchedulerLoop) Stop() {
	if l.cancel == nil {
		return
	}
	l.cancel()
	l.wg.Wait()
}

func (l *QuizSchedulerLoop) loop(ctx context.Context) {
	defer l.wg.Done()

	ticker := time.NewTicker(l.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			l.runOnce(ctx)
		}
	}
}

func (l *QuizSchedulerLoop) runOnce(ctx context.Context) {
	// Outside gin's Recovery: a panic here would take down the whole process
	defer func() {
		if p := recover(); p != nil {
			slog.Error("quiz_scheduler: background run panicked",
				"panic", p,
				"stack", string(debug.Stack()),
			)
		}
	}()

	runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), quizSchedulerRunTimeout)
	defer cancel()

	r := l.runner.RunScheduledTransitions(runCtx)
	if r.Opened+r.Locked+r.Finished+r.Errors > 0 {
		slog.Info("quiz_scheduler: background run",
			"opened", r.Opened,
			"locked", r.Locked,
			"finished", r.Finished,
			"errors", r.Errors,
		)
	}
}
