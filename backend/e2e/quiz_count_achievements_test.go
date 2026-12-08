package e2e

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestQuizCountAchievements covers achievements earned by finalizing a number
// of quizzes from a list. See notes/quiz-count-achievements.md.
func TestQuizCountAchievements(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()

	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	adminUserID := data.UserIDs[2]
	require.NoError(t, dbMgr.AssignRole(ctx, adminUserID, testutil.RoleAdmin))

	router, testCache, cleanup, err := testutil.SetupTestServerWithCache(ctx, dbMgr)
	require.NoError(t, err)
	defer cleanup()

	client := testutil.NewGraphQLClient(router)
	defer client.Close()

	adminToken, err := testutil.GenerateAdminToken(adminUserID)
	require.NoError(t, err)
	m2mToken, err := testutil.GenerateM2MToken()
	require.NoError(t, err)

	userID := data.UserIDs[0]
	userToken, err := testutil.GenerateUserToken(userID)
	require.NoError(t, err)

	projectID := data.ProjectIDs[0]
	eventID := data.EventIDs[projectID][0]

	// ---------------------------------------------------------------- helpers

	exec := func(t *testing.T, token, query string, vars map[string]any, out any) string {
		t.Helper()
		resp := client.WithAuth(token).MustExecute(t, query, vars)
		if resp.HasErrors() {
			return resp.ErrorMessage()
		}
		if out != nil {
			require.NoError(t, resp.UnmarshalData(out))
		}
		return ""
	}
	admin := func(t *testing.T, query string, vars map[string]any, out any) {
		t.Helper()
		require.Empty(t, exec(t, adminToken, query, vars, out))
	}

	type quiz struct {
		id, challengeID, questionID, rightID, wrongID string
	}

	// newQuizIn creates a quiz with one 50-point question in the given project
	newQuizIn := func(t *testing.T, project, event, name string) quiz {
		t.Helper()
		var challenge struct {
			CreateChallenge struct{ ID string } `json:"createChallenge"`
		}
		admin(t, `mutation($projectId: ID!, $eventId: ID!, $input: CreateChallengeInput!) {
			createChallenge(projectId: $projectId, eventId: $eventId, input: $input) { id }
		}`, map[string]any{
			"projectId": project,
			"eventId":   event,
			"input":     map[string]any{"type": "QUIZ", "name": name, "buttonText": "Go", "description": "<p>x</p>"},
		}, &challenge)

		var created struct {
			CreateQuiz struct{ ID string } `json:"createQuiz"`
		}
		admin(t, `mutation($input: CreateQuizInput!) { createQuiz(input: $input) { id } }`,
			map[string]any{"input": map[string]any{
				"projectId": project, "challengeId": challenge.CreateChallenge.ID, "name": name, "description": "x",
				"randomizeQuestions": false, "revealCorrectAnswers": true, "allowRetakes": true, "completionPoints": 0,
			}}, &created)

		var question struct {
			AddQuizQuestion struct {
				ID                string `json:"id"`
				PredefinedAnswers []struct {
					ID        string `json:"id"`
					IsCorrect bool   `json:"isCorrect"`
				} `json:"predefinedAnswers"`
			} `json:"addQuizQuestion"`
		}
		admin(t, `mutation($quizId: ID!, $input: CreateQuizQuestionInput!) {
			addQuizQuestion(quizId: $quizId, input: $input) {
				... on PredefinedQuestion { id predefinedAnswers { id isCorrect } }
			}
		}`, map[string]any{"quizId": created.CreateQuiz.ID, "input": map[string]any{
			"questionType": "PREDEFINED", "questionText": "Question?", "questionOrder": 0, "points": 50,
			"predefinedAnswers": []map[string]any{
				{"answerText": "right", "isCorrect": true, "answerOrder": 0},
				{"answerText": "wrong", "isCorrect": false, "answerOrder": 1},
			},
		}}, &question)

		q := quiz{id: created.CreateQuiz.ID, challengeID: challenge.CreateChallenge.ID, questionID: question.AddQuizQuestion.ID}
		for _, a := range question.AddQuizQuestion.PredefinedAnswers {
			if a.IsCorrect {
				q.rightID = a.ID
			} else {
				q.wrongID = a.ID
			}
		}
		require.NotEmpty(t, q.rightID)
		require.NotEmpty(t, q.wrongID)
		return q
	}
	newQuiz := func(t *testing.T, name string) quiz {
		t.Helper()
		return newQuizIn(t, projectID, eventID, name)
	}

	// openSession creates and opens a session of the quiz for the user
	openSession := func(t *testing.T, quizID string) string {
		t.Helper()
		var session struct {
			CreateQuizSession struct{ ID string } `json:"createQuizSession"`
		}
		admin(t, `mutation($input: CreateQuizSessionInput!) { createQuizSession(input: $input) { id } }`,
			map[string]any{"input": map[string]any{"quizId": quizID}}, &session)
		id := session.CreateQuizSession.ID
		admin(t, `mutation($input: GrantQuizSessionAccessInput!) { grantQuizSessionAccess(input: $input) }`,
			map[string]any{"input": map[string]any{"sessionId": id, "userIds": []string{userID}}}, nil)
		admin(t, `mutation($id: ID!) { openQuizSession(id: $id) { id } }`, map[string]any{"id": id}, nil)
		return id
	}
	// startAndAnswer starts the session and answers the quiz's only question
	startAndAnswer := func(t *testing.T, q quiz, sessionID string, correct bool) string {
		t.Helper()
		var started struct {
			StartQuizSession struct{ ID string } `json:"startQuizSession"`
		}
		require.Empty(t, exec(t, userToken, `mutation($sessionId: ID!) { startQuizSession(sessionId: $sessionId) { id } }`,
			map[string]any{"sessionId": sessionID}, &started))
		answer := q.wrongID
		if correct {
			answer = q.rightID
		}
		require.Empty(t, exec(t, userToken, `mutation($submissionId: ID!, $input: SubmitQuizAnswerInput!) {
			submitQuizAnswer(submissionId: $submissionId, input: $input) { id }
		}`, map[string]any{"submissionId": started.StartQuizSession.ID, "input": map[string]any{
			"questionId": q.questionID, "selectedAnswerIds": []string{answer},
		}}, nil))
		return started.StartQuizSession.ID
	}
	// take finalizes one attempt at the quiz: 100% when correct, 0% otherwise
	take := func(t *testing.T, q quiz, correct bool) {
		t.Helper()
		submissionID := startAndAnswer(t, q, openSession(t, q.id), correct)
		require.Empty(t, exec(t, userToken, `mutation($id: ID!) { finalizeQuiz(submissionId: $id) { id } }`,
			map[string]any{"id": submissionID}, nil))
	}

	// m2mComplete records a completed attempt for any user through the M2M mutation
	m2mComplete := func(t *testing.T, q quiz, uid string, correct bool) {
		t.Helper()
		answer := q.wrongID
		if correct {
			answer = q.rightID
		}
		require.Empty(t, exec(t, m2mToken, `mutation($quizId: ID!, $userId: ID!, $responses: [SubmitQuizAnswerInput!]!, $completedAt: DateTime) {
			createQuizSubmission(quizId: $quizId, userId: $userId, responses: $responses, completedAt: $completedAt) { id }
		}`, map[string]any{
			"quizId": q.id, "userId": uid, "completedAt": time.Now().UTC().Format(time.RFC3339),
			"responses": []map[string]any{{"questionId": q.questionID, "selectedAnswerIds": []string{answer}}},
		}, nil))
	}
	rename := func(t *testing.T, achievementID, name string) string {
		t.Helper()
		return exec(t, adminToken, `mutation($id: ID!, $input: UpdateQuizCountAchievementInput!) {
			updateQuizCountAchievement(id: $id, input: $input) { id }
		}`, map[string]any{"id": achievementID, "input": map[string]any{"name": name}}, nil)
	}
	// quizList returns the IDs the achievement's quizzes field resolves to
	quizList := func(t *testing.T, achievementID string) []string {
		t.Helper()
		var res struct {
			Achievement struct {
				Quizzes []struct {
					ID string `json:"id"`
				} `json:"quizzes"`
			} `json:"achievement"`
		}
		require.Empty(t, exec(t, userToken, `query($id: ID!) {
			achievement(id: $id) { ... on QuizCountAchievement { quizzes { id } } }
		}`, map[string]any{"id": achievementID}, &res))
		ids := make([]string, len(res.Achievement.Quizzes))
		for i, q := range res.Achievement.Quizzes {
			ids[i] = q.ID
		}
		return ids
	}

	quizIDs := func(quizzes ...quiz) []string {
		ids := make([]string, len(quizzes))
		for i, q := range quizzes {
			ids[i] = q.id
		}
		return ids
	}

	const createMutation = `mutation($input: CreateQuizCountAchievementInput!) {
		createQuizCountAchievement(input: $input) { id }
	}`
	createInputIn := func(project, name string, ids []string, required, minScore int) map[string]any {
		return map[string]any{"input": map[string]any{
			"name": name, "descriptionPending": "x", "descriptionCompleted": "x", "notificationText": "x",
			"imagePending": "", "imageCompleted": "", "projectId": project, "points": 10, "hidden": false,
			"quizIds": ids, "requiredCount": required, "minScorePercentage": minScore,
		}}
	}
	createInput := func(name string, ids []string, required, minScore int) map[string]any {
		return createInputIn(projectID, name, ids, required, minScore)
	}
	createAchievement := func(t *testing.T, name string, ids []string, required, minScore int) string {
		t.Helper()
		var res struct {
			CreateQuizCountAchievement struct{ ID string } `json:"createQuizCountAchievement"`
		}
		admin(t, createMutation, createInput(name, ids, required, minScore), &res)
		return res.CreateQuizCountAchievement.ID
	}

	awarded := func(t *testing.T, achievementID string) bool {
		t.Helper()
		var exists bool
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM user_achievements WHERE user_id = $1 AND achievement_id = $2)`,
			userID, achievementID).Scan(&exists))
		return exists
	}
	awardCount := func(t *testing.T, achievementID string) int {
		t.Helper()
		var n int
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT count(*) FROM user_achievements WHERE achievement_id = $1`, achievementID).Scan(&n))
		return n
	}
	// progress returns the user's completedItemCount and totalItems
	progress := func(t *testing.T, achievementID string) (completed, total int) {
		t.Helper()
		var res struct {
			Achievement struct {
				CompletedItemCount int `json:"completedItemCount"`
				TotalItems         int `json:"totalItems"`
			} `json:"achievement"`
		}
		require.Empty(t, exec(t, userToken, `query($id: ID!) {
			achievement(id: $id) { ... on QuizCountAchievement { completedItemCount totalItems } }
		}`, map[string]any{"id": achievementID}, &res))
		return res.Achievement.CompletedItemCount, res.Achievement.TotalItems
	}

	// ---------------------------------------------------------------- tests

	t.Run("awards on the finalize that reaches the threshold", func(t *testing.T) {
		a, b, c := newQuiz(t, "threshold A"), newQuiz(t, "threshold B"), newQuiz(t, "threshold C")
		achievementID := createAchievement(t, "2 of 3", quizIDs(a, b, c), 2, 50)

		take(t, a, true)
		assert.False(t, awarded(t, achievementID))
		completed, total := progress(t, achievementID)
		assert.Equal(t, 1, completed)
		assert.Equal(t, 2, total)

		take(t, b, false)
		assert.False(t, awarded(t, achievementID), "a quiz below the minimum score doesn't count")
		completed, _ = progress(t, achievementID)
		assert.Equal(t, 1, completed)

		take(t, c, true)
		assert.True(t, awarded(t, achievementID))
		completed, total = progress(t, achievementID)
		assert.Equal(t, 2, completed)
		assert.Equal(t, 2, total)

		var journal int
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT count(*) FROM score_journal WHERE source_type = 'ACHIEVEMENT' AND source_id = $1 AND user_id = $2`,
			achievementID, userID).Scan(&journal))
		assert.Equal(t, 1, journal, "the achievement's points are journaled once")
	})

	t.Run("progress is capped at the threshold", func(t *testing.T) {
		a, b, c := newQuiz(t, "cap A"), newQuiz(t, "cap B"), newQuiz(t, "cap C")
		achievementID := createAchievement(t, "1 of 3", quizIDs(a, b, c), 1, 0)

		take(t, a, true)
		take(t, b, true)

		completed, total := progress(t, achievementID)
		assert.Equal(t, 1, completed)
		assert.Equal(t, 1, total)
	})

	t.Run("retakes of one quiz count once", func(t *testing.T) {
		a, b := newQuiz(t, "retake A"), newQuiz(t, "retake B")
		achievementID := createAchievement(t, "2 of 2 retake", quizIDs(a, b), 2, 0)

		take(t, a, true)
		take(t, a, true)

		assert.False(t, awarded(t, achievementID))
		completed, _ := progress(t, achievementID)
		assert.Equal(t, 1, completed)

		backfilledID := createAchievement(t, "2 of 2 retake backfill", quizIDs(a, b), 2, 0)
		assert.False(t, awarded(t, backfilledID), "the backfill counts a retaken quiz once too")
	})

	t.Run("auto-submitted submissions don't count", func(t *testing.T) {
		a := newQuiz(t, "auto-submit A")
		achievementID := createAchievement(t, "1 of 1 auto-submit", quizIDs(a), 1, 0)

		sessionID := openSession(t, a.id)
		startAndAnswer(t, a, sessionID, true)
		admin(t, `mutation($id: ID!) { lockQuizSession(id: $id) { id } }`, map[string]any{"id": sessionID}, nil)
		admin(t, `mutation($id: ID!) { finishQuizSession(id: $id) { id } }`, map[string]any{"id": sessionID}, nil)

		var autoSubmitted bool
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT auto_submitted FROM quiz_submissions WHERE session_id = $1 AND user_id = $2`,
			sessionID, userID).Scan(&autoSubmitted))
		require.True(t, autoSubmitted)

		assert.False(t, awarded(t, achievementID))
		var recalc struct {
			RecalculateQuizCountAchievements struct{ Awarded int } `json:"recalculateQuizCountAchievements"`
		}
		admin(t, `mutation($projectId: ID!, $achievementId: ID!) {
			recalculateQuizCountAchievements(projectId: $projectId, achievementId: $achievementId) { awarded }
		}`, map[string]any{"projectId": projectID, "achievementId": achievementID}, &recalc)
		assert.Equal(t, 0, recalc.RecalculateQuizCountAchievements.Awarded)
		assert.False(t, awarded(t, achievementID))
	})

	t.Run("creating the achievement awards users who already qualify", func(t *testing.T) {
		a, b := newQuiz(t, "backfill A"), newQuiz(t, "backfill B")
		take(t, a, true)
		take(t, b, true)
		for _, uid := range []string{data.UserIDs[1], data.UserIDs[3]} {
			m2mComplete(t, a, uid, true)
			m2mComplete(t, b, uid, true)
		}
		m2mComplete(t, a, data.UserIDs[4], true) // one quiz short

		achievementID := createAchievement(t, "2 of 2 backfill", quizIDs(a, b), 2, 0)

		assert.True(t, awarded(t, achievementID))
		assert.Equal(t, 3, awardCount(t, achievementID), "every qualifying user, and only them")

		var recalc struct {
			RecalculateQuizCountAchievements struct{ Awarded int } `json:"recalculateQuizCountAchievements"`
		}
		admin(t, `mutation($projectId: ID!, $achievementId: ID!) {
			recalculateQuizCountAchievements(projectId: $projectId, achievementId: $achievementId) { awarded }
		}`, map[string]any{"projectId": projectID, "achievementId": achievementID}, &recalc)
		assert.Equal(t, 0, recalc.RecalculateQuizCountAchievements.Awarded, "nobody is awarded twice")
	})

	t.Run("creating the achievement skips users below the minimum score", func(t *testing.T) {
		a := newQuiz(t, "backfill min A")
		take(t, a, false)

		achievementID := createAchievement(t, "1 of 1 backfill min", quizIDs(a), 1, 50)

		assert.False(t, awarded(t, achievementID))
	})

	t.Run("lowering the required count awards on update", func(t *testing.T) {
		a, b := newQuiz(t, "update A"), newQuiz(t, "update B")
		achievementID := createAchievement(t, "2 of 2 update", quizIDs(a, b), 2, 0)
		take(t, a, true)
		require.False(t, awarded(t, achievementID))

		admin(t, `mutation($id: ID!, $input: UpdateQuizCountAchievementInput!) {
			updateQuizCountAchievement(id: $id, input: $input) { id requiredCount }
		}`, map[string]any{"id": achievementID, "input": map[string]any{"requiredCount": 1}}, nil)

		assert.True(t, awarded(t, achievementID))
	})

	t.Run("removing the minimum score awards on update", func(t *testing.T) {
		a := newQuiz(t, "min score A")
		achievementID := createAchievement(t, "1 of 1 min score", quizIDs(a), 1, 80)
		take(t, a, false)
		require.False(t, awarded(t, achievementID))

		var res struct {
			UpdateQuizCountAchievement struct {
				MinScorePercentage int `json:"minScorePercentage"`
			} `json:"updateQuizCountAchievement"`
		}
		admin(t, `mutation($id: ID!, $input: UpdateQuizCountAchievementInput!) {
			updateQuizCountAchievement(id: $id, input: $input) { minScorePercentage }
		}`, map[string]any{"id": achievementID, "input": map[string]any{"minScorePercentage": 0}}, &res)

		assert.Equal(t, 0, res.UpdateQuizCountAchievement.MinScorePercentage)
		assert.True(t, awarded(t, achievementID))
	})

	t.Run("deleting a listed quiz caps the threshold and awards", func(t *testing.T) {
		a, b := newQuiz(t, "delete A"), newQuiz(t, "delete B")
		achievementID := createAchievement(t, "2 of 2 delete", quizIDs(a, b), 2, 0)
		take(t, a, true)
		require.False(t, awarded(t, achievementID))

		admin(t, `mutation($id: ID!) { deleteQuiz(id: $id) }`, map[string]any{"id": b.id}, nil)

		assert.True(t, awarded(t, achievementID))
		completed, total := progress(t, achievementID)
		assert.Equal(t, 1, completed)
		assert.Equal(t, 1, total)
		assert.Empty(t, rename(t, achievementID, "renamed after delete"), "a shrunk list stays editable")
	})

	t.Run("deleting a listed quiz's challenge caps the threshold and awards", func(t *testing.T) {
		a, b := newQuiz(t, "delete challenge A"), newQuiz(t, "delete challenge B")
		achievementID := createAchievement(t, "2 of 2 delete challenge", quizIDs(a, b), 2, 0)
		take(t, a, true)
		require.False(t, awarded(t, achievementID))
		require.Equal(t, []string{a.id, b.id}, quizList(t, achievementID))

		admin(t, `mutation($id: ID!) { deleteChallenge(id: $id) }`, map[string]any{"id": b.challengeID}, nil)

		assert.True(t, awarded(t, achievementID))
		completed, total := progress(t, achievementID)
		assert.Equal(t, 1, completed)
		assert.Equal(t, 1, total)
		assert.Equal(t, []string{a.id}, quizList(t, achievementID))
		assert.Empty(t, rename(t, achievementID, "renamed after challenge delete"))
	})

	t.Run("a quiz deleted behind the cache is left out of quizzes", func(t *testing.T) {
		a, b := newQuiz(t, "stale A"), newQuiz(t, "stale B")
		achievementID := createAchievement(t, "1 of 2 stale", quizIDs(a, b), 1, 0)
		require.Equal(t, []string{a.id, b.id}, quizList(t, achievementID))

		// Bypass the resolvers so the cached quiz list keeps the deleted quiz
		_, err := dbMgr.DB.Pool.Exec(ctx, `DELETE FROM quizzes WHERE id = $1`, b.id)
		require.NoError(t, err)
		testCache.Delete(cache.QuizKey(b.id))
		testCache.Wait()

		assert.Equal(t, []string{a.id}, quizList(t, achievementID))
	})

	t.Run("an empty list is never awarded", func(t *testing.T) {
		a := newQuiz(t, "empty A")
		achievementID := createAchievement(t, "1 of 1 empty", quizIDs(a), 1, 0)

		admin(t, `mutation($id: ID!) { deleteQuiz(id: $id) }`, map[string]any{"id": a.id}, nil)

		assert.Equal(t, 0, awardCount(t, achievementID))
		met, err := dbMgr.DB.Queries.GetQuizCountAchievementsMetForUser(ctx, sqlc.GetQuizCountAchievementsMetForUserParams{
			UserID:         userID,
			AchievementIds: []string{achievementID},
		})
		require.NoError(t, err)
		assert.Empty(t, met, "a threshold of 0 is never met")
		completed, total := progress(t, achievementID)
		assert.Equal(t, 0, completed)
		assert.Equal(t, 0, total)
		assert.Empty(t, rename(t, achievementID, "renamed with no quizzes"), "an emptied list stays editable")
	})

	t.Run("an M2M completed submission awards", func(t *testing.T) {
		a := newQuiz(t, "m2m A")
		achievementID := createAchievement(t, "1 of 1 m2m", quizIDs(a), 1, 50)

		require.Empty(t, exec(t, m2mToken, `mutation($quizId: ID!, $userId: ID!, $responses: [SubmitQuizAnswerInput!]!, $completedAt: DateTime) {
			createQuizSubmission(quizId: $quizId, userId: $userId, responses: $responses, completedAt: $completedAt) { id }
		}`, map[string]any{
			"quizId": a.id, "userId": userID, "completedAt": time.Now().UTC().Format(time.RFC3339),
			"responses": []map[string]any{{"questionId": a.questionID, "selectedAnswerIds": []string{a.rightID}}},
		}, nil))

		assert.True(t, awarded(t, achievementID))
	})

	t.Run("it loads through the achievement list and can be deleted", func(t *testing.T) {
		a, b := newQuiz(t, "list A"), newQuiz(t, "list B")
		achievementID := createAchievement(t, "list", quizIDs(a, b), 1, 25)

		var res struct {
			Achievements struct {
				Edges []struct {
					Node struct {
						ID                 string `json:"id"`
						Typename           string `json:"__typename"`
						RequiredCount      int    `json:"requiredCount"`
						MinScorePercentage int    `json:"minScorePercentage"`
						Quizzes            []struct {
							ID string `json:"id"`
						} `json:"quizzes"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"achievements"`
		}
		admin(t, `query($projectId: ID!) {
			achievements(filter: {projectId: $projectId}, first: 200) {
				edges { node { id __typename ... on QuizCountAchievement { requiredCount minScorePercentage quizzes { id } } } }
			}
		}`, map[string]any{"projectId": projectID}, &res)

		found := false
		for _, edge := range res.Achievements.Edges {
			if edge.Node.ID != achievementID {
				continue
			}
			found = true
			assert.Equal(t, "QuizCountAchievement", edge.Node.Typename)
			assert.Equal(t, 1, edge.Node.RequiredCount)
			assert.Equal(t, 25, edge.Node.MinScorePercentage)
			require.Len(t, edge.Node.Quizzes, 2)
			assert.Equal(t, a.id, edge.Node.Quizzes[0].ID, "quizzes keep the admin's order")
			assert.Equal(t, b.id, edge.Node.Quizzes[1].ID)
		}
		require.True(t, found)

		admin(t, `mutation($id: ID!) { deleteAchievement(id: $id) }`, map[string]any{"id": achievementID}, nil)
		var remaining int
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT count(*) FROM quiz_count_achievement_quizzes WHERE achievement_id = $1`, achievementID).Scan(&remaining))
		assert.Equal(t, 0, remaining)
	})

	t.Run("simultaneous finalizes of the last two quizzes still award", func(t *testing.T) {
		a, b := newQuiz(t, "concurrent A"), newQuiz(t, "concurrent B")
		achievementID := createAchievement(t, "2 of 2 concurrent", quizIDs(a, b), 2, 0)
		subA := startAndAnswer(t, a, openSession(t, a.id), true)
		subB := startAndAnswer(t, b, openSession(t, b.id), true)

		// Hold the user's quiz count lock so both finalizes queue behind it
		// with their submissions written but not committed.
		tx, err := dbMgr.DB.Pool.Begin(ctx)
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(ctx) }()
		_, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('quiz_count:' || $1, 0))`, userID)
		require.NoError(t, err)

		waitForAdvisoryWaiters := func(n int) {
			require.Eventually(t, func() bool {
				var waiting int
				err := dbMgr.DB.Pool.QueryRow(ctx,
					`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event = 'advisory'`,
				).Scan(&waiting)
				return err == nil && waiting == n
			}, 10*time.Second, 10*time.Millisecond)
		}

		msgs := make([]string, 2)
		finalize := func(i int, submissionID string) {
			resp, err := client.WithAuth(userToken).Execute(ctx,
				`mutation($id: ID!) { finalizeQuiz(submissionId: $id) { id } }`, map[string]any{"id": submissionID})
			switch {
			case err != nil:
				msgs[i] = err.Error()
			case resp.HasErrors():
				msgs[i] = resp.ErrorMessage()
			}
		}

		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); finalize(0, subA) }()
		go func() { defer wg.Done(); finalize(1, subB) }()
		waitForAdvisoryWaiters(2)
		require.NoError(t, tx.Commit(ctx))
		wg.Wait()

		assert.Empty(t, msgs[0])
		assert.Empty(t, msgs[1])
		assert.True(t, awarded(t, achievementID), "the second finalize sees the first's submission")
	})

	const recalcMutation = `mutation($projectId: ID!, $achievementId: ID!, $force: Boolean) {
		recalculateQuizCountAchievements(projectId: $projectId, achievementId: $achievementId, force: $force) { awarded }
	}`
	setAwardableFrom := func(t *testing.T, achievementID string, at time.Time) {
		t.Helper()
		admin(t, `mutation($id: ID!, $input: UpdateQuizCountAchievementInput!) {
			updateQuizCountAchievement(id: $id, input: $input) { id }
		}`, map[string]any{"id": achievementID, "input": map[string]any{"awardableFrom": at.UTC().Format(time.RFC3339)}}, nil)
	}

	t.Run("nothing is awarded before awardableFrom", func(t *testing.T) {
		a, b := newQuiz(t, "awardable A"), newQuiz(t, "awardable B")
		take(t, b, true)

		input := createInput("1 of 2 awardable", quizIDs(a, b), 1, 0)
		input["input"].(map[string]any)["awardableFrom"] = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
		var res struct {
			CreateQuizCountAchievement struct{ ID string } `json:"createQuizCountAchievement"`
		}
		admin(t, createMutation, input, &res)
		achievementID := res.CreateQuizCountAchievement.ID
		assert.False(t, awarded(t, achievementID), "the create backfill waits for awardableFrom")

		take(t, a, true)
		assert.False(t, awarded(t, achievementID), "a finalize before awardableFrom doesn't award")

		msg := exec(t, adminToken, recalcMutation, map[string]any{"projectId": projectID, "achievementId": achievementID}, nil)
		assert.NotEmpty(t, msg, "recalculating before awardableFrom is rejected")
		assert.False(t, awarded(t, achievementID))

		setAwardableFrom(t, achievementID, time.Now().Add(-time.Minute))
		assert.True(t, awarded(t, achievementID), "moving awardableFrom into the past backfills")
	})

	t.Run("a finished project needs force to recalculate", func(t *testing.T) {
		otherProject := data.ProjectIDs[1]
		a := newQuizIn(t, otherProject, data.EventIDs[otherProject][0], "finished A")
		m2mComplete(t, a, userID, true)

		var project struct {
			Project struct {
				StartDate string `json:"startDate"`
				EndDate   string `json:"endDate"`
			} `json:"project"`
		}
		admin(t, `query($id: ID!) { project(id: $id) { startDate endDate } }`, map[string]any{"id": otherProject}, &project)
		setDates := func(t *testing.T, startDate, endDate string) {
			t.Helper()
			admin(t, `mutation($id: ID!, $input: UpdateProjectInput!) { updateProject(id: $id, input: $input) { id } }`,
				map[string]any{"id": otherProject, "input": map[string]any{"startDate": startDate, "endDate": endDate}}, nil)
		}
		setDates(t, time.Now().Add(-2*time.Hour).UTC().Format(time.RFC3339), time.Now().Add(-time.Hour).UTC().Format(time.RFC3339))
		defer setDates(t, project.Project.StartDate, project.Project.EndDate)

		var created struct {
			CreateQuizCountAchievement struct{ ID string } `json:"createQuizCountAchievement"`
		}
		admin(t, createMutation, createInputIn(otherProject, "1 of 1 finished", quizIDs(a), 1, 0), &created)
		achievementID := created.CreateQuizCountAchievement.ID
		assert.False(t, awarded(t, achievementID), "no backfill in a finished project")

		vars := map[string]any{"projectId": otherProject, "achievementId": achievementID}
		assert.NotEmpty(t, exec(t, adminToken, recalcMutation, vars, nil), "rejected without force")
		assert.False(t, awarded(t, achievementID))

		vars["force"] = true
		var recalc struct {
			RecalculateQuizCountAchievements struct{ Awarded int } `json:"recalculateQuizCountAchievements"`
		}
		admin(t, recalcMutation, vars, &recalc)
		assert.Equal(t, 1, recalc.RecalculateQuizCountAchievements.Awarded)
		assert.True(t, awarded(t, achievementID))
	})

	t.Run("invalid criteria are rejected", func(t *testing.T) {
		a, b := newQuiz(t, "invalid A"), newQuiz(t, "invalid B")
		otherProject := data.ProjectIDs[1]
		foreign := newQuizIn(t, otherProject, data.EventIDs[otherProject][0], "invalid foreign")

		cases := []struct {
			name     string
			ids      []string
			required int
			minScore int
		}{
			{"no quizzes", []string{}, 1, 0},
			{"duplicate quiz", quizIDs(a, a), 1, 0},
			{"required count above the list", quizIDs(a, b), 3, 0},
			{"required count zero", quizIDs(a, b), 0, 0},
			{"min score above 100", quizIDs(a, b), 1, 101},
			{"quiz from another project", quizIDs(a, foreign), 1, 0},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				msg := exec(t, adminToken, createMutation, createInput(fmt.Sprintf("invalid %s", tc.name), tc.ids, tc.required, tc.minScore), nil)
				assert.NotEmpty(t, msg)
			})
		}
	})
}
