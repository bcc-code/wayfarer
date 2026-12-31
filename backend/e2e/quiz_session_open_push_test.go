package e2e

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/config"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/services/push"
	"github.com/bcc-media/wayfarer/internal/ulid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Users with access to a quiz session get a push when it opens, and users given
// access to a session that is already open get one right away.
func TestQuizSessionOpenPush(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	// Push endpoint: each user's subscription is at /<user ID>
	var received calls
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received.add(strings.TrimPrefix(r.URL.Path, "/"))
		w.WriteHeader(http.StatusCreated)
	}))
	defer receiver.Close()
	private, public, err := webpush.GenerateVAPIDKeys()
	require.NoError(t, err)
	pushService := push.NewService(dbMgr.DB.Queries,
		config.VAPIDConfig{PublicKey: public, PrivateKey: private, Subject: "mailto:test@example.com"}, slog.Default())

	adminID := data.UserIDs[2]
	english, norwegian, late := data.UserIDs[3], data.UserIDs[4], data.UserIDs[5]
	for _, userID := range []string{english, norwegian, late} {
		key, err := ecdh.P256().GenerateKey(rand.Reader)
		require.NoError(t, err)
		auth := make([]byte, 16)
		_, _ = rand.Read(auth)
		_, err = dbMgr.DB.Queries.CreatePushSubscription(ctx, sqlc.CreatePushSubscriptionParams{
			ID:        ulid.NewPushSubscriptionID(),
			Userid:    userID,
			Endpoint:  receiver.URL + "/" + userID,
			P256dhkey: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
			Authkey:   base64.RawURLEncoding.EncodeToString(auth),
		})
		require.NoError(t, err)
	}
	_, err = dbMgr.DB.Pool.Exec(ctx, `UPDATE users SET language = CASE WHEN id = $1 THEN 'en' ELSE 'no' END`, english)
	require.NoError(t, err)

	require.NoError(t, dbMgr.AssignRole(ctx, adminID, testutil.RoleAdmin))
	router, cleanup, err := testutil.SetupTestServerWithPush(ctx, dbMgr, pushService)
	require.NoError(t, err)
	defer cleanup()
	client := testutil.NewGraphQLClient(router)
	defer client.Close()
	adminToken, err := testutil.GenerateAdminToken(adminID)
	require.NoError(t, err)
	execute := func(t *testing.T, query string, vars map[string]any, out any) {
		t.Helper()
		resp := client.WithAuth(adminToken).MustExecute(t, query, vars)
		require.False(t, resp.HasErrors(), "graphql error: %s", resp.ErrorMessage())
		require.NoError(t, resp.UnmarshalData(out))
	}

	projectID := data.ProjectIDs[0]
	var challenge struct{ CreateChallenge struct{ ID string } }
	execute(t, `mutation($p: ID!, $e: ID!, $input: CreateChallengeInput!) {
		createChallenge(projectId: $p, eventId: $e, input: $input) { id }
	}`, map[string]any{"p": projectID, "e": data.EventIDs[projectID][0], "input": map[string]any{
		"type": "QUIZ", "name": "Push quiz", "buttonText": "Go", "description": "<p>Test</p>",
	}}, &challenge)
	challengeID := challenge.CreateChallenge.ID
	var quiz struct{ CreateQuiz struct{ ID string } }
	execute(t, `mutation($input: CreateQuizInput!) { createQuiz(input: $input) { id } }`,
		map[string]any{"input": map[string]any{
			"projectId": projectID, "challengeId": challengeID, "name": "Internal name", "description": "Test",
			"randomizeQuestions": false, "revealCorrectAnswers": true, "allowRetakes": false, "completionPoints": 10,
		}}, &quiz)

	createSession := func(t *testing.T) string {
		var res struct{ CreateQuizSession struct{ ID string } }
		execute(t, `mutation($input: CreateQuizSessionInput!) { createQuizSession(input: $input) { id } }`,
			map[string]any{"input": map[string]any{"quizId": quiz.CreateQuiz.ID}}, &res)
		return res.CreateQuizSession.ID
	}
	grant := func(t *testing.T, sessionID string, userIDs ...string) {
		execute(t, `mutation($input: GrantQuizSessionAccessInput!) { grantQuizSessionAccess(input: $input) }`,
			map[string]any{"input": map[string]any{"sessionId": sessionID, "userIds": userIDs}}, &struct{}{})
	}
	transition := func(t *testing.T, mutation, sessionID string) {
		execute(t, `mutation($id: ID!) { `+mutation+`(id: $id) { id } }`, map[string]any{"id": sessionID}, &struct{}{})
	}
	// requirePushes waits for exactly these pushes since the last call
	total := map[string]int{}
	requirePushes := func(t *testing.T, userIDs ...string) {
		t.Helper()
		for _, id := range userIDs {
			total[id]++
		}
		require.Eventually(t, func() bool { return maps.Equal(total, received.get()) },
			5*time.Second, 10*time.Millisecond)
		// Long enough for an unwanted push to arrive
		time.Sleep(200 * time.Millisecond)
		got := received.get()
		require.True(t, maps.Equal(total, got), "want %v, got %v", total, got)
	}

	t.Run("manual open pushes to everyone with access, in their language", func(t *testing.T) {
		sessionID := createSession(t)
		grant(t, sessionID, english, norwegian)
		requirePushes(t) // still a draft

		transition(t, "openQuizSession", sessionID)
		requirePushes(t, english, norwegian)

		require.EventuallyWithT(t, func(c *assert.CollectT) {
			rows, err := dbMgr.DB.Pool.Query(ctx, `
				SELECT target_criteria->'userIds'->>0, title, body, url FROM push_notification_log
				WHERE data->>'sessionId' = $1`, sessionID)
			require.NoError(c, err)
			defer rows.Close()
			got := map[string][3]string{}
			for rows.Next() {
				var user, title, body, url string
				require.NoError(c, rows.Scan(&user, &title, &body, &url))
				got[user] = [3]string{title, body, url}
			}
			assert.Equal(c, map[string][3]string{
				english:   {"Push quiz", "The quiz is open!", "/challenges/" + challengeID},
				norwegian: {"Push quiz", "Quizen er åpen!", "/challenges/" + challengeID},
			}, got)
		}, 5*time.Second, 10*time.Millisecond)

		// Only the user who is new to the open session is told
		grant(t, sessionID, english, norwegian, late)
		requirePushes(t, late)

		transition(t, "lockQuizSession", sessionID)
		transition(t, "reopenQuizSession", sessionID)
		requirePushes(t) // reopening is silent
	})

	t.Run("a grant on a locked session is silent", func(t *testing.T) {
		sessionID := createSession(t)
		transition(t, "openQuizSession", sessionID)
		transition(t, "lockQuizSession", sessionID)
		grant(t, sessionID, late)
		requirePushes(t)
	})

	t.Run("scheduled open pushes once", func(t *testing.T) {
		sessionID := createSession(t)
		grant(t, sessionID, english)
		_, err := dbMgr.DB.Pool.Exec(ctx, `UPDATE quiz_sessions SET open_at = now() - interval '1 minute' WHERE id = $1`, sessionID)
		require.NoError(t, err)
		for range 2 {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/scheduler/quiz-session-transitions", nil))
			require.Equal(t, http.StatusOK, w.Code)
		}
		requirePushes(t, english)
	})

	t.Run("a session overdue to both open and lock is silent", func(t *testing.T) {
		sessionID := createSession(t)
		grant(t, sessionID, english)
		_, err := dbMgr.DB.Pool.Exec(ctx, `UPDATE quiz_sessions
			SET open_at = now() - interval '2 minutes', lock_at = now() - interval '1 minute' WHERE id = $1`, sessionID)
		require.NoError(t, err)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/scheduler/quiz-session-transitions", nil))
		require.Contains(t, w.Body.String(), `"opened":1,"locked":1`)
		requirePushes(t)
	})

	t.Run("a grant larger than one batch pushes to every new user", func(t *testing.T) {
		sessionID := createSession(t)
		transition(t, "openQuizSession", sessionID)
		_, err := dbMgr.DB.Pool.Exec(ctx, `
			INSERT INTO users (id, members_id, person_uuid, name, email, gender, birthdate, church_id)
			SELECT 'US' || lpad(n::text, 26, '0'), 'batch-' || n, gen_random_uuid(), 'Batch ' || n,
				'batch' || n || '@example.com', u.gender, u.birthdate, u.church_id
			FROM generate_series(1, 600) n, users u WHERE u.id = $1`, english)
		require.NoError(t, err)
		var userIDs []string
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT array_agg(id::text) FROM users WHERE name LIKE 'Batch %'`).Scan(&userIDs))
		grant(t, sessionID, append(userIDs, english, norwegian, late)...)
		requirePushes(t, english, norwegian, late)
	})
}
