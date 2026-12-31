package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/stretchr/testify/assert"
)

type openNotifierFunc func(sessionID, quizID string) error

func (f openNotifierFunc) NotifyQuizSessionOpened(_ context.Context, sessionID, quizID string) error {
	return f(sessionID, quizID)
}

// A session whose notification fails must not stop the others.
func TestNotifyOpened(t *testing.T) {
	var notified []string
	h := &QuizSchedulerHandler{OpenNotifier: openNotifierFunc(func(sessionID, quizID string) error {
		notified = append(notified, sessionID+"/"+quizID)
		if sessionID == "S1" {
			return errors.New("failed")
		}
		return nil
	})}

	h.notifyOpened(context.Background(), []*sqlc.QuizSession{{ID: "S1", QuizID: "Q1"}, {ID: "S2", QuizID: "Q2"}})

	assert.Equal(t, []string{"S1/Q1", "S2/Q2"}, notified)
}
