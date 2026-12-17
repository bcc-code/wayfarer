package e2e

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Reopen must not leave lock/finish times in the past: the scheduler would
// lock (and finish) the session again on its next run.
func TestQuizSessionReopenSchedule(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()

	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	adminUserID := data.UserIDs[2]
	require.NoError(t, dbMgr.AssignRole(ctx, adminUserID, testutil.RoleAdmin))

	router, cleanup, err := testutil.SetupTestServer(ctx, dbMgr)
	require.NoError(t, err)
	defer cleanup()

	client := testutil.NewGraphQLClient(router)
	defer client.Close()

	adminToken, err := testutil.GenerateAdminToken(adminUserID)
	require.NoError(t, err)

	projectID := data.ProjectIDs[0]
	eventID := data.EventIDs[projectID][0]
	admin := client.WithAuth(adminToken)

	newQuiz := func(t *testing.T, name string) string {
		resp := admin.MustExecute(t, `
			mutation($projectId: ID!, $eventId: ID!, $input: CreateChallengeInput!) {
				createChallenge(projectId: $projectId, eventId: $eventId, input: $input) { id }
			}
		`, map[string]any{
			"projectId": projectID,
			"eventId":   eventID,
			"input": map[string]any{
				"type": "QUIZ", "name": name, "buttonText": "Take Quiz", "description": "<p>Test</p>",
			},
		})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var challenge struct {
			CreateChallenge struct{ ID string } `json:"createChallenge"`
		}
		require.NoError(t, resp.UnmarshalData(&challenge))

		resp = admin.MustExecute(t, `
			mutation($input: CreateQuizInput!) { createQuiz(input: $input) { id } }
		`, map[string]any{
			"input": map[string]any{
				"projectId": projectID, "challengeId": challenge.CreateChallenge.ID, "name": name,
				"description": "Test", "randomizeQuestions": false, "revealCorrectAnswers": true,
				"allowRetakes": false, "completionPoints": 10,
			},
		})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var quiz struct {
			CreateQuiz struct{ ID string } `json:"createQuiz"`
		}
		require.NoError(t, resp.UnmarshalData(&quiz))

		resp = admin.MustExecute(t, `
			mutation($quizId: ID!, $input: CreateQuizQuestionInput!) {
				addQuizQuestion(quizId: $quizId, input: $input) { ... on PredefinedQuestion { id } }
			}
		`, map[string]any{
			"quizId": quiz.CreateQuiz.ID,
			"input": map[string]any{
				"questionType": "PREDEFINED", "questionText": "Question?", "questionOrder": 0, "points": 5,
				"predefinedAnswers": []map[string]any{
					{"answerText": "Correct", "isCorrect": true, "answerOrder": 0},
					{"answerText": "Wrong", "isCorrect": false, "answerOrder": 1},
				},
			},
		})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		return quiz.CreateQuiz.ID
	}

	createSession := func(t *testing.T, quizID string, lockAt, finishAt *time.Time) string {
		input := map[string]any{"quizId": quizID}
		if lockAt != nil {
			input["lockAt"] = lockAt.Format(time.RFC3339)
		}
		if finishAt != nil {
			input["finishAt"] = finishAt.Format(time.RFC3339)
		}
		resp := admin.MustExecute(t, `
			mutation($input: CreateQuizSessionInput!) { createQuizSession(input: $input) { id } }
		`, map[string]any{"input": input})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var result struct {
			CreateQuizSession struct{ ID string } `json:"createQuizSession"`
		}
		require.NoError(t, resp.UnmarshalData(&result))
		return result.CreateQuizSession.ID
	}

	transition := func(t *testing.T, mutation, sessionID string) {
		resp := admin.MustExecute(t, `mutation($id: ID!) { `+mutation+`(id: $id) { id } }`,
			map[string]any{"id": sessionID})
		require.False(t, resp.HasErrors(), "%s: %s", mutation, resp.ErrorMessage())
	}

	runScheduler := func(t *testing.T) {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/scheduler/quiz-session-transitions", nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	}

	type sessionRow struct {
		state            string
		lockAt, finishAt *time.Time
	}
	readSession := func(t *testing.T, sessionID string) sessionRow {
		var row sessionRow
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT state, lock_at, finish_at FROM quiz_sessions WHERE id = $1`, sessionID,
		).Scan(&row.state, &row.lockAt, &row.finishAt))
		return row
	}

	t.Run("a session reopened after its scheduled lock stays open", func(t *testing.T) {
		quizID := newQuiz(t, "Reopen after scheduled lock")
		lockAt := time.Now().Add(-time.Minute)
		sessionID := createSession(t, quizID, &lockAt, nil)
		transition(t, "openQuizSession", sessionID)

		runScheduler(t)
		require.Equal(t, "LOCKED", readSession(t, sessionID).state)

		transition(t, "reopenQuizSession", sessionID)
		runScheduler(t)

		row := readSession(t, sessionID)
		assert.Equal(t, "OPEN", row.state)
		assert.Nil(t, row.lockAt, "a lock time that has passed is cleared on reopen")
	})

	t.Run("a finish time that has passed does not finish a reopened session", func(t *testing.T) {
		quizID := newQuiz(t, "Reopen after finish time")
		sessionID := createSession(t, quizID, nil, nil)
		transition(t, "openQuizSession", sessionID)
		transition(t, "lockQuizSession", sessionID)
		_, err := dbMgr.DB.Pool.Exec(ctx,
			`UPDATE quiz_sessions SET finish_at = now() - interval '1 minute' WHERE id = $1`, sessionID)
		require.NoError(t, err)

		transition(t, "reopenQuizSession", sessionID)
		row := readSession(t, sessionID)
		assert.Nil(t, row.lockAt, "the lock time set by the manual lock has passed")
		assert.Nil(t, row.finishAt)

		transition(t, "lockQuizSession", sessionID)
		runScheduler(t)
		assert.Equal(t, "LOCKED", readSession(t, sessionID).state)
	})

	t.Run("lock and finish times still ahead are kept on reopen", func(t *testing.T) {
		quizID := newQuiz(t, "Reopen before scheduled lock")
		lockAt := time.Now().Add(time.Hour)
		finishAt := time.Now().Add(2 * time.Hour)
		sessionID := createSession(t, quizID, &lockAt, &finishAt)
		transition(t, "openQuizSession", sessionID)
		transition(t, "lockQuizSession", sessionID)
		before := readSession(t, sessionID)
		require.NotNil(t, before.lockAt)
		require.NotNil(t, before.finishAt)

		transition(t, "reopenQuizSession", sessionID)
		runScheduler(t)

		after := readSession(t, sessionID)
		assert.Equal(t, "OPEN", after.state)
		require.NotNil(t, after.lockAt)
		require.NotNil(t, after.finishAt)
		assert.True(t, before.lockAt.Equal(*after.lockAt))
		assert.True(t, before.finishAt.Equal(*after.finishAt))

		_, err := dbMgr.DB.Pool.Exec(ctx,
			`UPDATE quiz_sessions SET lock_at = now() - interval '1 second' WHERE id = $1`, sessionID)
		require.NoError(t, err)
		runScheduler(t)
		assert.Equal(t, "LOCKED", readSession(t, sessionID).state, "the kept lock time still locks the session")
	})
}
