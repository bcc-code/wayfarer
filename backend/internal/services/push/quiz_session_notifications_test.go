package push

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/internal/config"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/loaders"
	"github.com/bcc-media/wayfarer/internal/services/push/mocks"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAcceptsPlayers(t *testing.T) {
	now := time.Now()
	at := func(d time.Duration) pgtype.Timestamptz { return pgtype.Timestamptz{Time: now.Add(d), Valid: true} }
	tests := []struct {
		name    string
		session sqlc.QuizSession
		want    bool
	}{
		{"open without lock time", sqlc.QuizSession{State: "OPEN"}, true},
		{"open, locks later", sqlc.QuizSession{State: "OPEN", LockAt: at(time.Minute)}, true},
		{"open, overdue to lock", sqlc.QuizSession{State: "OPEN", LockAt: at(-time.Minute)}, false},
		{"locked", sqlc.QuizSession{State: "LOCKED"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, acceptsPlayers(&tt.session, now))
		})
	}
}

func TestGroupUsersByLanguage(t *testing.T) {
	got := groupUsersByLanguage([]*sqlc.GetSubscribedUserLanguagesRow{
		{ID: "U1", Language: "no"}, {ID: "U2", Language: "en"}, {ID: "U3", Language: "no"},
	})
	assert.Equal(t, map[string][]string{"no": {"U1", "U3"}, "en": {"U2"}}, got)
}

// It runs in a bare goroutine, so a panic must not escape or keep its slot.
func TestSendTranslatedQuizSessionOpenNotification_RecoversPanic(t *testing.T) {
	querier := mocks.NewMockQuerier(t)
	querier.EXPECT().GetQuizSession(mock.Anything, "S1").
		RunAndReturn(func(context.Context, string) (*sqlc.QuizSession, error) { panic("boom") })
	service := NewService(querier, config.VAPIDConfig{PublicKey: "a", PrivateKey: "b"}, slog.Default())

	assert.NotPanics(t, func() {
		SendTranslatedQuizSessionOpenNotification(context.Background(), service, &loaders.Loaders{}, "S1", "Q1", []string{"U1"})
	})
	assert.Empty(t, sessionOpenBroadcasts)
}
