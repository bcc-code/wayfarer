package loaders

import (
	"context"
	"errors"
	"sort"
	"testing"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	quizA = "QZ01AAAAAAAAAAAAAAAAAAAAAAAA"
	quizB = "QZ01BBBBBBBBBBBBBBBBBBBBBBBB"
	userX = "US01XXXXXXXXXXXXXXXXXXXXXXXX"
	userY = "US01YYYYYYYYYYYYYYYYYYYYYYYY"
	userZ = "US01ZZZZZZZZZZZZZZZZZZZZZZZZ"
)

func sessionRow(user, quiz, id, state string) *sqlc.GetUsersAccessibleSessionsForQuizRow {
	return &sqlc.GetUsersAccessibleSessionsForQuizRow{AccessUserID: user, ID: id, QuizID: quiz, State: state}
}

type fakeSessions struct {
	rows  map[string][]*sqlc.GetUsersAccessibleSessionsForQuizRow // by quiz, newest first per user
	fail  map[string]error
	calls map[string][]string // quiz -> requested users
}

func (f *fakeSessions) fetch(_ context.Context, quizID string, userIDs []string) ([]*sqlc.GetUsersAccessibleSessionsForQuizRow, error) {
	if f.calls == nil {
		f.calls = map[string][]string{}
	}
	f.calls[quizID] = append(f.calls[quizID], userIDs...)
	if err := f.fail[quizID]; err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, u := range userIDs {
		want[u] = true
	}
	var out []*sqlc.GetUsersAccessibleSessionsForQuizRow
	for _, r := range f.rows[quizID] {
		if want[r.AccessUserID] {
			out = append(out, r)
		}
	}
	return out, nil
}

func ids(sessions []*sqlc.QuizSession) []string {
	out := make([]string, len(sessions))
	for i, s := range sessions {
		out[i] = s.ID + ":" + s.State
	}
	return out
}

func TestLoadAccessibleSessionsKeepsPlayersApart(t *testing.T) {
	// One shared batch: X's session FINISHED, Y's OPEN on the same quiz
	f := &fakeSessions{rows: map[string][]*sqlc.GetUsersAccessibleSessionsForQuizRow{
		quizA: {sessionRow(userX, quizA, "QN1", "FINISHED"), sessionRow(userY, quizA, "QN2", "OPEN")},
	}}
	keys := []UserQuizKey{{userY, quizA}, {userX, quizA}}

	results := loadAccessibleSessions(context.Background(), keys, f.fetch)

	require.Len(t, results, 2)
	assert.Equal(t, []string{"QN2:OPEN"}, ids(results[0].Data), "Y gets only Y's session")
	assert.Equal(t, []string{"QN1:FINISHED"}, ids(results[1].Data), "X gets only X's session")
}

func TestLoadAccessibleSessionsOneQueryPerQuiz(t *testing.T) {
	f := &fakeSessions{rows: map[string][]*sqlc.GetUsersAccessibleSessionsForQuizRow{
		quizA: {sessionRow(userX, quizA, "QN1", "OPEN"), sessionRow(userY, quizA, "QN2", "LOCKED")},
		quizB: {sessionRow(userX, quizB, "QN3", "FINISHED")},
	}}
	keys := []UserQuizKey{{userX, quizA}, {userX, quizB}, {userY, quizA}, {userX, quizA}}

	results := loadAccessibleSessions(context.Background(), keys, f.fetch)

	require.Len(t, results, 4)
	assert.Len(t, f.calls, 2, "one query per quiz")
	sort.Strings(f.calls[quizA])
	assert.Equal(t, []string{userX, userY}, f.calls[quizA], "each user once, duplicates collapsed")
	assert.Equal(t, []string{userX}, f.calls[quizB])
	assert.Equal(t, []string{"QN1:OPEN"}, ids(results[0].Data))
	assert.Equal(t, []string{"QN3:FINISHED"}, ids(results[1].Data), "the quiz B key gets quiz B's session")
	assert.Equal(t, []string{"QN2:LOCKED"}, ids(results[2].Data))
	assert.Equal(t, []string{"QN1:OPEN"}, ids(results[3].Data), "a duplicate key gets the same answer")
}

func TestLoadAccessibleSessionsKeepsNewestFirst(t *testing.T) {
	// A newer DRAFT session must stay first: it is what hides the answers
	f := &fakeSessions{rows: map[string][]*sqlc.GetUsersAccessibleSessionsForQuizRow{
		quizA: {sessionRow(userX, quizA, "QN9", "DRAFT"), sessionRow(userX, quizA, "QN1", "FINISHED")},
	}}

	results := loadAccessibleSessions(context.Background(), []UserQuizKey{{userX, quizA}}, f.fetch)

	assert.Equal(t, []string{"QN9:DRAFT", "QN1:FINISHED"}, ids(results[0].Data))
}

func TestLoadAccessibleSessionsNoAccessIsEmpty(t *testing.T) {
	f := &fakeSessions{rows: map[string][]*sqlc.GetUsersAccessibleSessionsForQuizRow{
		quizA: {sessionRow(userX, quizA, "QN1", "FINISHED")},
	}}

	results := loadAccessibleSessions(context.Background(), []UserQuizKey{{userZ, quizA}}, f.fetch)

	require.NoError(t, results[0].Error)
	assert.NotNil(t, results[0].Data)
	assert.Empty(t, results[0].Data, "no session: empty, not another user's")
}

func TestLoadAccessibleSessionsErrorStaysWithItsQuiz(t *testing.T) {
	boom := errors.New("boom")
	f := &fakeSessions{
		rows: map[string][]*sqlc.GetUsersAccessibleSessionsForQuizRow{
			quizB: {sessionRow(userX, quizB, "QN3", "FINISHED")},
		},
		fail: map[string]error{quizA: boom},
	}
	keys := []UserQuizKey{{userX, quizA}, {userX, quizB}, {userY, quizA}}

	results := loadAccessibleSessions(context.Background(), keys, f.fetch)

	assert.ErrorIs(t, results[0].Error, boom)
	assert.Nil(t, results[0].Data, "a failed lookup carries no sessions to reveal with")
	require.NoError(t, results[1].Error)
	assert.Equal(t, []string{"QN3:FINISHED"}, ids(results[1].Data))
	assert.ErrorIs(t, results[2].Error, boom)
}
