package e2e

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestQuizRevealBatching covers the reveal checks and response questions
// through the shared, batched loaders (UserAccessibleSessionsLoader,
// QuizIDByQuestionLoader): one player's session must never decide what
// another player sees, and the rules stay as they were.
func TestQuizRevealBatching(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()

	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	userA, userB, adminUserID, userC := data.UserIDs[0], data.UserIDs[1], data.UserIDs[2], data.UserIDs[3]
	require.NoError(t, dbMgr.AssignRole(ctx, adminUserID, testutil.RoleAdmin))

	router, cleanup, err := testutil.SetupTestServer(ctx, dbMgr)
	require.NoError(t, err)
	defer cleanup()

	client := testutil.NewGraphQLClient(router)
	defer client.Close()

	token := func(userID string) string {
		tok, err := testutil.GenerateUserToken(userID)
		require.NoError(t, err)
		return tok
	}
	tokenA, tokenB, tokenC := token(userA), token(userB), token(userC)
	adminToken, err := testutil.GenerateAdminToken(adminUserID)
	require.NoError(t, err)

	projectID := data.ProjectIDs[0]
	eventID := data.EventIDs[projectID][0]

	admin := func(t *testing.T, query string, vars map[string]any) *testutil.GraphQLResponse {
		t.Helper()
		resp := client.WithAuth(adminToken).MustExecute(t, query, vars)
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		return resp
	}

	// createQuiz makes a published quiz challenge with one PREDEFINED and one
	// MAP_PIN (POINT_RADIUS, target (500,300)) question; returns quiz, PREDEFINED
	// question, its correct answer, and MAP_PIN question IDs.
	createQuiz := func(t *testing.T, name string) (string, string, string, string) {
		var ch struct {
			CreateChallenge struct{ ID string } `json:"createChallenge"`
		}
		require.NoError(t, admin(t, `
			mutation($projectId: ID!, $eventId: ID!, $input: CreateChallengeInput!) {
				createChallenge(projectId: $projectId, eventId: $eventId, input: $input) { id }
			}`, map[string]any{"projectId": projectID, "eventId": eventID, "input": map[string]any{
			"type": "QUIZ", "name": name, "buttonText": "Take Quiz", "description": "<p>x</p>",
		}}).UnmarshalData(&ch))
		published := time.Now().Add(-time.Hour).Format(time.RFC3339)
		admin(t, `mutation($id: ID!, $t: DateTime!) { publishChallenge(id: $id, publishedAt: $t) { id } }`,
			map[string]any{"id": ch.CreateChallenge.ID, "t": published})
		admin(t, `mutation($id: ID!, $t: DateTime!) { setChallengeVisibility(id: $id, visibleAt: $t) { id } }`,
			map[string]any{"id": ch.CreateChallenge.ID, "t": published})

		var quiz struct {
			CreateQuiz struct{ ID string } `json:"createQuiz"`
		}
		require.NoError(t, admin(t, `mutation($input: CreateQuizInput!) { createQuiz(input: $input) { id } }`,
			map[string]any{"input": map[string]any{
				"projectId": projectID, "challengeId": ch.CreateChallenge.ID, "name": name, "description": "x",
				"randomizeQuestions": false, "revealCorrectAnswers": true, "allowRetakes": false, "completionPoints": 10,
			}}).UnmarshalData(&quiz))
		quizID := quiz.CreateQuiz.ID

		var pre struct {
			AddQuizQuestion struct {
				ID                string `json:"id"`
				PredefinedAnswers []struct {
					ID        string `json:"id"`
					IsCorrect *bool  `json:"isCorrect"`
				} `json:"predefinedAnswers"`
			} `json:"addQuizQuestion"`
		}
		require.NoError(t, admin(t, `
			mutation($quizId: ID!, $input: CreateQuizQuestionInput!) {
				addQuizQuestion(quizId: $quizId, input: $input) { ... on PredefinedQuestion { id predefinedAnswers { id isCorrect } } }
			}`, map[string]any{"quizId": quizID, "input": map[string]any{
			"questionType": "PREDEFINED", "questionText": "Which one?", "questionOrder": 0,
			"predefinedAnswers": []map[string]any{
				{"answerText": "Right", "isCorrect": true, "answerOrder": 0},
				{"answerText": "Wrong", "isCorrect": false, "answerOrder": 1},
			},
		}}).UnmarshalData(&pre))
		var correct string
		for _, a := range pre.AddQuizQuestion.PredefinedAnswers {
			if a.IsCorrect != nil && *a.IsCorrect {
				correct = a.ID
			}
		}
		require.NotEmpty(t, correct)

		var mp struct {
			AddQuizQuestion struct{ ID string } `json:"addQuizQuestion"`
		}
		require.NoError(t, admin(t, `
			mutation($quizId: ID!, $input: CreateQuizQuestionInput!) {
				addQuizQuestion(quizId: $quizId, input: $input) { ... on MapPinQuestion { id } }
			}`, map[string]any{"quizId": quizID, "input": map[string]any{
			"questionType": "MAP_PIN", "questionText": "Where?", "questionOrder": 1, "points": 100,
			"mapPin": pointRadiusMapPin(),
		}}).UnmarshalData(&mp))
		return quizID, pre.AddQuizQuestion.ID, correct, mp.AddQuizQuestion.ID
	}

	// session creates a session for the quiz with access for userIDs and moves
	// it to state (DRAFT, OPEN, LOCKED or FINISHED)
	session := func(t *testing.T, quizID, state string, userIDs ...string) string {
		var created struct {
			CreateQuizSession struct{ ID string } `json:"createQuizSession"`
		}
		require.NoError(t, admin(t, `mutation($input: CreateQuizSessionInput!) { createQuizSession(input: $input) { id } }`,
			map[string]any{"input": map[string]any{"quizId": quizID}}).UnmarshalData(&created))
		id := created.CreateQuizSession.ID
		admin(t, `mutation($input: GrantQuizSessionAccessInput!) { grantQuizSessionAccess(input: $input) }`,
			map[string]any{"input": map[string]any{"sessionId": id, "userIds": userIDs}})
		steps := map[string][]string{
			"DRAFT":    nil,
			"OPEN":     {"openQuizSession"},
			"LOCKED":   {"openQuizSession", "lockQuizSession"},
			"FINISHED": {"openQuizSession", "lockQuizSession", "finishQuizSession"},
		}[state]
		for _, m := range steps {
			admin(t, `mutation($id: ID!) { `+m+`(id: $id) { id } }`, map[string]any{"id": id})
		}
		return id
	}

	type reveal struct {
		isCorrect       []*bool
		correctPosition *mapPoint
		err             string
	}
	const revealQuery = `
		query($id: ID!) {
			quiz(id: $id) {
				questions {
					... on PredefinedQuestion { predefinedAnswers { isCorrect } }
					... on MapPinQuestion { correctPosition { x y } }
				}
			}
		}`
	readReveal := func(tok, quizID string) reveal {
		resp, err := client.WithAuth(tok).Execute(ctx, revealQuery, map[string]any{"id": quizID})
		if err != nil {
			return reveal{err: err.Error()}
		}
		var out struct {
			Quiz struct {
				Questions []struct {
					PredefinedAnswers []struct {
						IsCorrect *bool `json:"isCorrect"`
					} `json:"predefinedAnswers"`
					CorrectPosition *mapPoint `json:"correctPosition"`
				} `json:"questions"`
			} `json:"quiz"`
		}
		if err := resp.UnmarshalData(&out); err != nil {
			return reveal{err: err.Error()}
		}
		r := reveal{}
		if resp.HasErrors() {
			r.err = resp.ErrorMessage()
		}
		for _, q := range out.Quiz.Questions {
			for _, a := range q.PredefinedAnswers {
				r.isCorrect = append(r.isCorrect, a.IsCorrect)
			}
			if q.CorrectPosition != nil {
				r.correctPosition = q.CorrectPosition
			}
		}
		return r
	}
	revealed := func(r reveal) bool {
		if r.correctPosition != nil {
			return true
		}
		for _, v := range r.isCorrect {
			if v != nil {
				return true
			}
		}
		return false
	}

	t.Run("players reading at once each get their own session's answer", func(t *testing.T) {
		quizID, _, _, _ := createQuiz(t, "Batch two players")
		session(t, quizID, "FINISHED", userA)
		session(t, quizID, "OPEN", userB)

		const rounds = 25
		results := make([]reveal, 2*rounds)
		var wg sync.WaitGroup
		for i := range rounds {
			wg.Add(2)
			go func() { defer wg.Done(); results[2*i] = readReveal(tokenA, quizID) }()
			go func() { defer wg.Done(); results[2*i+1] = readReveal(tokenB, quizID) }()
		}
		wg.Wait()

		for i, r := range results {
			require.Empty(t, r.err)
			if i%2 == 0 {
				require.Len(t, r.isCorrect, 2)
				assert.True(t, revealed(r), "A's session is FINISHED: A sees the answers")
				assert.NotNil(t, r.isCorrect[0], "A sees isCorrect")
				assert.Equal(t, &mapPoint{500, 300}, r.correctPosition, "A sees the map answer")
			} else {
				assert.False(t, revealed(r), "B's session is OPEN: B must not see the answers, whatever A's batch says")
			}
		}
	})

	t.Run("a newer DRAFT session still hides the answers", func(t *testing.T) {
		quizID, _, _, _ := createQuiz(t, "Batch newer draft")
		session(t, quizID, "FINISHED", userA)
		require.True(t, revealed(readReveal(tokenA, quizID)), "revealed while the FINISHED session is the newest")

		session(t, quizID, "DRAFT", userA)
		r := readReveal(tokenA, quizID)
		require.Empty(t, r.err)
		assert.False(t, revealed(r), "the newest accessible session is a DRAFT: hidden again")
	})

	t.Run("without any session isCorrect is revealed but the map answer is not", func(t *testing.T) {
		quizID, _, _, _ := createQuiz(t, "Batch no session")
		session(t, quizID, "OPEN", userA)

		r := readReveal(tokenC, quizID)
		require.Empty(t, r.err)
		require.Len(t, r.isCorrect, 2)
		assert.NotNil(t, r.isCorrect[0], "PREDEFINED answers are revealed to a user with no session")
		assert.Nil(t, r.correctPosition, "MAP_PIN geometry stays hidden from a user with no session")
	})

	t.Run("each response resolves its own question, translated", func(t *testing.T) {
		quizID, preID, correctID, pinID := createQuiz(t, "Batch response questions")
		sessionID := session(t, quizID, "OPEN", userB)
		_, err := dbMgr.DB.Pool.Exec(ctx,
			`INSERT INTO quiz_question_translations (question_id, language_code, question_text) VALUES ($1, 'en', 'Which one (en)?')`,
			preID)
		require.NoError(t, err)

		var started struct {
			StartQuizSession struct{ ID string } `json:"startQuizSession"`
		}
		resp := client.WithAuth(tokenB).MustExecute(t, `mutation($s: ID!) { startQuizSession(sessionId: $s) { id } }`,
			map[string]any{"s": sessionID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		require.NoError(t, resp.UnmarshalData(&started))
		sub := started.StartQuizSession.ID
		for _, in := range []map[string]any{
			{"questionId": preID, "selectedAnswerIds": []string{correctID}},
			{"questionId": pinID, "mapPosition": map[string]any{"x": 1, "y": 1}},
		} {
			resp := client.WithAuth(tokenB).MustExecute(t,
				`mutation($sub: ID!, $in: SubmitQuizAnswerInput!) { submitQuizAnswer(submissionId: $sub, input: $in) { id } }`,
				map[string]any{"sub": sub, "in": in})
			require.False(t, resp.HasErrors(), resp.ErrorMessage())
		}

		read := func(lang string) map[string]string {
			resp := client.WithAuth(tokenB).WithLanguage(lang).MustExecute(t, `
				query($id: ID!) {
					quizSubmission(id: $id) {
						responses { __typename question { __typename id questionText } }
					}
				}`, map[string]any{"id": sub})
			require.False(t, resp.HasErrors(), resp.ErrorMessage())
			var out struct {
				QuizSubmission struct {
					Responses []struct {
						Typename string `json:"__typename"`
						Question struct {
							Typename     string `json:"__typename"`
							ID           string `json:"id"`
							QuestionText string `json:"questionText"`
						} `json:"question"`
					} `json:"responses"`
				} `json:"quizSubmission"`
			}
			require.NoError(t, resp.UnmarshalData(&out))
			got := map[string]string{}
			for _, r := range out.QuizSubmission.Responses {
				got[r.Typename+"/"+r.Question.Typename+"/"+r.Question.ID] = r.Question.QuestionText
			}
			return got
		}

		assert.Equal(t, map[string]string{
			"PredefinedResponse/PredefinedQuestion/" + preID: "Which one?",
			"MapPinResponse/MapPinQuestion/" + pinID:         "Where?",
		}, read("no"))
		assert.Equal(t, map[string]string{
			"PredefinedResponse/PredefinedQuestion/" + preID: "Which one (en)?",
			"MapPinResponse/MapPinQuestion/" + pinID:         "Where?",
		}, read("en"), "the cached question is translated per request, and the shared copy stays untranslated")
		assert.Equal(t, "Which one?", read("no")["PredefinedResponse/PredefinedQuestion/"+preID],
			"reading in English must not change what the next Norwegian reader gets")
	})
}
