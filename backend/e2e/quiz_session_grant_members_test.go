package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/ulid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Grants resolve teams, super teams, churches and projects to users through
// cached member lists. Each grant must see the members as they are now, not as
// they were when an earlier grant filled the cache.
func TestGrantQuizSessionAccess_UsesCurrentMembers(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	adminID := data.UserIDs[2]
	require.NoError(t, dbMgr.AssignRole(ctx, adminID, testutil.RoleAdmin))
	router, cleanup, err := testutil.SetupTestServer(ctx, dbMgr)
	require.NoError(t, err)
	defer cleanup()
	client := testutil.NewGraphQLClient(router)
	defer client.Close()
	adminToken, err := testutil.GenerateAdminToken(adminID)
	require.NoError(t, err)

	projectID := data.ProjectIDs[0]
	eventID := data.EventIDs[projectID][0]

	execute := func(t *testing.T, query string, vars map[string]any, out any) {
		t.Helper()
		resp := client.WithAuth(adminToken).MustExecute(t, query, vars)
		require.False(t, resp.HasErrors(), "graphql error: %s", resp.ErrorMessage())
		require.NoError(t, resp.UnmarshalData(out))
	}

	var challenge struct {
		CreateChallenge struct{ ID string }
	}
	execute(t, `mutation($p: ID!, $e: ID!, $input: CreateChallengeInput!) {
		createChallenge(projectId: $p, eventId: $e, input: $input) { id }
	}`, map[string]any{"p": projectID, "e": eventID, "input": map[string]any{
		"type": "QUIZ", "name": "Grant members", "buttonText": "Go", "description": "<p>Test</p>",
	}}, &challenge)

	var quiz struct {
		CreateQuiz struct{ ID string }
	}
	execute(t, `mutation($input: CreateQuizInput!) { createQuiz(input: $input) { id } }`,
		map[string]any{"input": map[string]any{
			"projectId": projectID, "challengeId": challenge.CreateChallenge.ID,
			"name": "Grant members", "description": "Test", "randomizeQuestions": false,
			"revealCorrectAnswers": true, "allowRetakes": false, "completionPoints": 10,
		}}, &quiz)

	createSession := func(t *testing.T) string {
		var res struct {
			CreateQuizSession struct{ ID string }
		}
		execute(t, `mutation($input: CreateQuizSessionInput!) { createQuizSession(input: $input) { id } }`,
			map[string]any{"input": map[string]any{"quizId": quiz.CreateQuiz.ID}}, &res)
		return res.CreateQuizSession.ID
	}
	grant := func(t *testing.T, sessionID string, target map[string]any) int {
		input := map[string]any{"sessionId": sessionID}
		for k, v := range target {
			input[k] = v
		}
		var res struct{ GrantQuizSessionAccess int }
		execute(t, `mutation($input: GrantQuizSessionAccessInput!) { grantQuizSessionAccess(input: $input) }`,
			map[string]any{"input": input}, &res)
		return res.GrantQuizSessionAccess
	}
	members := func(t *testing.T, sessionID string) []string {
		ids, err := dbMgr.DB.Queries.GetQuizSessionAccessUserIDs(ctx, sessionID)
		require.NoError(t, err)
		return ids
	}

	churchID := ulid.NewChurchID()
	require.NoError(t, dbMgr.CreateTestChurch(ctx, churchID, "Grant church", "NO", "S"))
	teamID, superTeamID, superTeamTeamID := ulid.NewTeamID(), ulid.NewSuperTeamID(), ulid.NewTeamID()
	require.NoError(t, dbMgr.CreateTestTeam(ctx, teamID, "Grant team", projectID))
	require.NoError(t, dbMgr.CreateTestSuperTeam(ctx, superTeamID, "Grant super team", projectID))
	require.NoError(t, dbMgr.CreateTestTeamWithSuperTeam(ctx, superTeamTeamID, "Grant sub team", projectID, superTeamID))

	// newMember creates a user in the project and the church, and in a team
	// unless inTeam is empty.
	newMember := func(t *testing.T, inTeam string) string {
		id := ulid.NewUserID()
		require.NoError(t, dbMgr.CreateTestUser(ctx, id, "Member "+id, "male",
			time.Date(2005, 1, 1, 0, 0, 0, 0, time.UTC), churchID))
		require.NoError(t, dbMgr.EnrollUserInProject(ctx, id, projectID))
		if inTeam != "" {
			require.NoError(t, dbMgr.AddUserToTeam(ctx, id, inTeam))
		}
		return id
	}

	for _, tc := range []struct {
		name   string
		target map[string]any
		teamID string
	}{
		{"team", map[string]any{"teamIds": []string{teamID}}, teamID},
		{"super team", map[string]any{"superTeamIds": []string{superTeamID}}, superTeamTeamID},
		{"church", map[string]any{"churchIds": []string{churchID}}, ""},
		{"all project users", map[string]any{"allProjectUsers": true}, ""},
	} {
		t.Run("late joiner: "+tc.name, func(t *testing.T) {
			first := newMember(t, tc.teamID)
			sessionID := createSession(t)
			grant(t, sessionID, tc.target)
			require.Contains(t, members(t, sessionID), first)

			late := newMember(t, tc.teamID)
			assert.Equal(t, 1, grant(t, sessionID, tc.target))
			assert.Contains(t, members(t, sessionID), late)
		})
	}

	t.Run("removed team member gets no access", func(t *testing.T) {
		stays, leaves := newMember(t, teamID), newMember(t, teamID)
		first := createSession(t)
		grant(t, first, map[string]any{"teamIds": []string{teamID}})
		require.Contains(t, members(t, first), leaves)

		require.NoError(t, dbMgr.RemoveUserFromTeam(ctx, leaves, teamID))
		second := createSession(t)
		grant(t, second, map[string]any{"teamIds": []string{teamID}})
		assert.Contains(t, members(t, second), stays)
		assert.NotContains(t, members(t, second), leaves)
	})

	t.Run("async job counts and grants late joiners", func(t *testing.T) {
		target := map[string]any{"teamIds": []string{teamID}}
		sessionID := createSession(t)
		before := grant(t, sessionID, target)
		late := newMember(t, teamID)

		var res struct {
			GrantQuizSessionAccessAsync struct{ TotalCount int }
		}
		execute(t, `mutation($input: GrantQuizSessionAccessInput!) {
			grantQuizSessionAccessAsync(input: $input) { totalCount }
		}`, map[string]any{"input": map[string]any{
			"sessionId": sessionID, "teamIds": []string{teamID},
		}}, &res)
		assert.Equal(t, before+1, res.GrantQuizSessionAccessAsync.TotalCount)
		require.Eventually(t, func() bool {
			ids, err := dbMgr.DB.Queries.GetQuizSessionAccessUserIDs(ctx, sessionID)
			if err != nil {
				return false
			}
			for _, id := range ids {
				if id == late {
					return true
				}
			}
			return false
		}, 5*time.Second, 50*time.Millisecond)
	})
}
