package e2e

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/ulid"
)

func TestAddUsersToProject(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	projectID := data.ProjectIDs[0]
	adminID, plainUserID := data.UserIDs[0], data.UserIDs[1]
	require.NoError(t, dbMgr.AssignRole(ctx, adminID, testutil.RoleAdmin))

	router, cleanup, err := testutil.SetupTestServer(ctx, dbMgr)
	require.NoError(t, err)
	defer cleanup()
	client := testutil.NewGraphQLClient(router)
	defer client.Close()
	adminToken, err := testutil.GenerateAdminToken(adminID)
	require.NoError(t, err)
	userToken, err := testutil.GenerateUserToken(plainUserID)
	require.NoError(t, err)

	exec := func(query string, args ...any) {
		t.Helper()
		_, err := dbMgr.DB.Pool.Exec(ctx, query, args...)
		require.NoError(t, err)
	}
	queryInt := func(query string, args ...any) int {
		t.Helper()
		var n int
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx, query, args...).Scan(&n))
		return n
	}
	isMember := func(userID string) bool {
		t.Helper()
		return queryInt(`SELECT COUNT(*) FROM user_projects WHERE user_id = $1 AND project_id = $2`, userID, projectID) == 1
	}

	// Seeded users are moved far out of the tested age range, so that only the
	// users below can match it.
	exec(`UPDATE users SET birthdate = '1950-01-01'`)
	newUser := func(age int) string {
		t.Helper()
		id := ulid.NewUserID()
		require.NoError(t, dbMgr.CreateTestUser(ctx, id, "User "+id, "MALE",
			time.Date(time.Now().Year()-age, 1, 1, 0, 0, 0, 0, time.UTC), data.ChurchIDs[0]))
		return id
	}
	age12, age13, age17, age18, erased := newUser(12), newUser(13), newUser(17), newUser(18), newUser(15)
	exec(`UPDATE users SET scrubbed_at = now() WHERE id = $1`, erased)
	for range 120 {
		newUser(14)
	}

	const countQuery = `query($p: ID!, $t: AddUsersToProjectTargetInput!) { usersToAddToProjectCount(projectId: $p, target: $t) }`
	const addMutation = `mutation($p: ID!, $t: AddUsersToProjectTargetInput!) {
		addUsersToProjectAsync(projectId: $p, target: $t) { id totalCount }
	}`
	vars := func(target map[string]any) map[string]any {
		return map[string]any{"p": projectID, "t": target}
	}
	count := func(target map[string]any) int {
		t.Helper()
		resp := client.WithAuth(adminToken).MustExecute(t, countQuery, vars(target))
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var out struct{ UsersToAddToProjectCount int }
		require.NoError(t, resp.UnmarshalData(&out))
		return out.UsersToAddToProjectCount
	}
	// add starts the job, waits for it and returns how many users it added.
	add := func(target map[string]any) int {
		t.Helper()
		resp := client.WithAuth(adminToken).MustExecute(t, addMutation, vars(target))
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var out struct {
			AddUsersToProjectAsync struct{ ID string }
		}
		require.NoError(t, resp.UnmarshalData(&out))
		id := out.AddUsersToProjectAsync.ID
		require.Eventually(t, func() bool {
			return queryInt(`SELECT COUNT(*) FROM bulk_jobs WHERE id = $1 AND status = 'COMPLETED' AND failure_count = 0`, id) == 1
		}, 20*time.Second, 50*time.Millisecond)
		return queryInt(`SELECT success_count FROM bulk_jobs WHERE id = $1`, id)
	}

	ages := map[string]any{"minAge": 13, "maxAge": 17}

	t.Run("only admins may count and add", func(t *testing.T) {
		for _, query := range []string{countQuery, addMutation} {
			resp, err := client.WithAuth(userToken).Execute(ctx, query, vars(ages))
			require.NoError(t, err)
			assert.True(t, resp.HasErrors())
		}
		assert.False(t, isMember(age13))
	})

	t.Run("an empty target is rejected", func(t *testing.T) {
		resp, err := client.WithAuth(adminToken).Execute(ctx, addMutation, vars(map[string]any{}))
		require.NoError(t, err)
		assert.Contains(t, resp.ErrorMessage(), "choose all users or an age range")
	})

	t.Run("an age range includes both ends", func(t *testing.T) {
		// Points earned before joining, in a church with and one without a
		// leaderboard row. 0 points must not create a row.
		exec(`UPDATE users SET church_id = $2 WHERE id = $1`, age17, data.ChurchIDs[1])
		exec(`DELETE FROM leaderboard_project_churches WHERE project_id = $1 AND church_id = $2`, projectID, data.ChurchIDs[1])
		require.NoError(t, dbMgr.AddScoreForUser(ctx, age13, projectID, 500))
		require.NoError(t, dbMgr.AddScoreForUser(ctx, age17, projectID, 70))
		require.NoError(t, dbMgr.DrainLeaderboardApplyQueue(ctx))

		// What the per-row trigger makes of the same users, rolled back
		const boardQuery = `SELECT COALESCE(string_agg(concat_ws('|', church_id, total_points, member_count, score, last_score_at), E'\n' ORDER BY church_id), '')
			FROM leaderboard_project_churches WHERE project_id = $1`
		tx, err := dbMgr.DB.Pool.Begin(ctx)
		require.NoError(t, err)
		defer func() { _ = tx.Rollback(ctx) }()
		_, err = tx.Exec(ctx, `INSERT INTO user_projects (user_id, project_id)
			SELECT id, $1 FROM users WHERE scrubbed_at IS NULL AND birthdate BETWEEN $2 AND $3 ON CONFLICT DO NOTHING`,
			projectID, time.Date(time.Now().Year()-17, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(time.Now().Year()-13, 12, 31, 0, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		var before, viaTrigger, viaJob string
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx, boardQuery, projectID).Scan(&before))
		require.NoError(t, tx.QueryRow(ctx, boardQuery, projectID).Scan(&viaTrigger))
		require.NoError(t, tx.Rollback(ctx))
		require.NotEqual(t, before, viaTrigger)

		assert.Equal(t, 122, count(ages))
		assert.Equal(t, 122, add(ages))
		assert.True(t, isMember(age13))
		assert.True(t, isMember(age17))
		assert.False(t, isMember(age12))
		assert.False(t, isMember(age18))

		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx, boardQuery, projectID).Scan(&viaJob))
		assert.Equal(t, viaTrigger, viaJob, "church leaderboard must match what the trigger produces")
		assert.Equal(t, 1, queryInt(`SELECT COUNT(*) FROM pg_trigger
			WHERE tgname = 'trigger_user_projects_recalculate_church_average' AND tgenabled = 'O'`), "trigger is back on")
	})

	t.Run("running it again adds nobody", func(t *testing.T) {
		assert.Zero(t, count(ages))
		assert.Zero(t, add(ages))
	})

	t.Run("all adds everyone except erased users", func(t *testing.T) {
		all := map[string]any{"all": true}
		assert.Equal(t, count(all), add(all))
		assert.Zero(t, count(all))
		assert.True(t, isMember(age12))
		assert.False(t, isMember(erased))
	})

	t.Run("an archived project is rejected", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, `mutation($p: ID!) { archiveProject(id: $p) }`, map[string]any{"p": projectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		resp, err := client.WithAuth(adminToken).Execute(ctx, addMutation, vars(ages))
		require.NoError(t, err)
		assert.Contains(t, resp.ErrorMessage(), "archived")
	})
}
