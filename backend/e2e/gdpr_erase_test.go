package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/services"
	"github.com/bcc-media/wayfarer/internal/services/gdpr"
	"github.com/bcc-media/wayfarer/internal/ulid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gdprPreviewQuery = `
query Preview($target: GdprErasureTarget!) {
	gdprErasurePreview(target: $target) {
		userId membersId personUuid name alreadyErasedAt
		counts { scoreEntries totalPoints memberships roles feedback pushRecords authSessions contentEvents pendingConsentEvents webhookLogs }
	}
}`

const gdprEraseMutation = `
mutation Erase($input: GdprEraseUserInput!) {
	gdprEraseUser(input: $input) {
		erasureId userId
		counts { scoreEntries memberships roles feedback pushRecords authSessions contentEvents pendingConsentEvents webhookLogs }
	}
}`

// gdprFixture is a user with data in every category the erasure handles,
// teammates on the same boards, and a role the user assigned to someone else.
type gdprFixture struct {
	projectID, eventID, churchID  string
	superTeamID, teamAID, teamBID string
	victimID, teammateID, otherID string
	adminID                       string
	victimUUID                    uuid.UUID
	victimMembersID               string
	webhookID                     string
}

func setupGdprFixture(t *testing.T, ctx context.Context, dbMgr *testutil.TestDBManager) gdprFixture {
	t.Helper()
	require.NoError(t, dbMgr.Clean(ctx))
	data, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)
	require.NoError(t, dbMgr.DrainLeaderboardApplyQueue(ctx))

	f := gdprFixture{
		projectID:   data.ProjectIDs[0],
		churchID:    data.ChurchIDs[0],
		superTeamID: ulid.NewSuperTeamID(),
		teamAID:     ulid.NewTeamID(),
		teamBID:     ulid.NewTeamID(),
		victimID:    ulid.NewUserID(),
		teammateID:  ulid.NewUserID(),
		otherID:     ulid.NewUserID(),
		adminID:     ulid.NewUserID(),
		victimUUID:  uuid.New(),
	}
	f.eventID = data.EventIDs[f.projectID][0]
	f.victimMembersID = "TEST-" + f.victimID

	q := dbMgr.DB.Pool
	require.NoError(t, dbMgr.CreateTestSuperTeam(ctx, f.superTeamID, "GDPR Super Team", f.projectID))
	require.NoError(t, dbMgr.CreateTestTeamWithSuperTeam(ctx, f.teamAID, "GDPR Team A", f.projectID, f.superTeamID))
	require.NoError(t, dbMgr.CreateTestTeamWithSuperTeam(ctx, f.teamBID, "GDPR Team B", f.projectID, f.superTeamID))

	require.NoError(t, dbMgr.CreateUserWithPersonUUID(ctx, f.victimID, "Ola Nordmann", f.churchID, f.victimUUID))
	birthdate := time.Now().AddDate(-25, 0, 0)
	require.NoError(t, dbMgr.CreateTestUser(ctx, f.teammateID, "Teammate", "MALE", birthdate, f.churchID))
	require.NoError(t, dbMgr.CreateTestUser(ctx, f.otherID, "Other", "FEMALE", birthdate, f.churchID))
	require.NoError(t, dbMgr.CreateTestUser(ctx, f.adminID, "Super Admin", "MALE", birthdate, f.churchID))
	require.NoError(t, dbMgr.AssignRole(ctx, f.adminID, testutil.RoleSuperAdmin))

	for _, m := range []struct {
		userID string
		teamID string
	}{{f.victimID, f.teamAID}, {f.teammateID, f.teamAID}, {f.otherID, f.teamBID}} {
		require.NoError(t, dbMgr.EnrollUserInProject(ctx, m.userID, f.projectID))
		require.NoError(t, dbMgr.EnrollUserInEvent(ctx, m.userID, f.eventID))
		require.NoError(t, dbMgr.AddUserToTeam(ctx, m.userID, m.teamID))
	}

	// The victim holds an admin role and assigned one to the teammate
	// (user_roles.assigned_by is ON DELETE RESTRICT).
	_, err = q.Exec(ctx, `INSERT INTO user_roles (id, user_id, role, assigned_by) VALUES ($1, $2, 'ADMIN', $2)`, ulid.NewUserRoleID(), f.victimID)
	require.NoError(t, err)
	_, err = q.Exec(ctx, `INSERT INTO user_roles (id, user_id, role, assigned_by) VALUES ($1, $2, 'ADMIN', $3)`, ulid.NewUserRoleID(), f.teammateID, f.victimID)
	require.NoError(t, err)

	// Scores
	for _, s := range []struct {
		userID string
		event  *string
		points int
	}{
		{f.victimID, nil, 100},
		{f.victimID, &f.eventID, 40},
		{f.teammateID, &f.eventID, 10},
		{f.otherID, nil, 25},
	} {
		if s.event != nil {
			require.NoError(t, dbMgr.AddScoreForUserEvent(ctx, s.userID, f.projectID, *s.event, s.points))
		} else {
			require.NoError(t, dbMgr.AddScoreForUser(ctx, s.userID, f.projectID, s.points))
		}
	}
	require.NoError(t, dbMgr.DrainLeaderboardApplyQueue(ctx))

	// Personal data
	_, err = q.Exec(ctx, `INSERT INTO user_feedback (id, user_id, message) VALUES ($1, $2, 'my phone number is ...')`, ulid.NewUserFeedbackID(), f.victimID)
	require.NoError(t, err)
	_, err = q.Exec(ctx, `INSERT INTO push_subscriptions (id, user_id, endpoint, p256dh_key, auth_key) VALUES ($1, $2, $3, 'k', 'a')`,
		ulid.NewPushSubscriptionID(), f.victimID, "https://push.example/"+f.victimID)
	require.NoError(t, err)
	require.NoError(t, dbMgr.CreateExternalContentEvent(ctx, ulid.NewContentEventID(), f.victimUUID, "task-1", nil, "test", nil))
	_, err = q.Exec(ctx, `INSERT INTO pending_consent_events (id, members_id, consent_key, action, occurred_at) VALUES ($1, $2, 'terms', 'ACCEPTED', now())`,
		ulid.NewPendingConsentEventID(), f.victimUUID.String())
	require.NoError(t, err)

	testCache, err := testutil.NewTestCache()
	require.NoError(t, err)
	t.Cleanup(testCache.Close)
	sessions := services.NewAuthSessionService(dbMgr.DB.Queries, services.NewRoleService(dbMgr.DB.Queries, testCache), testutil.TestJWTConfig())
	_, err = sessions.StartSession(ctx, f.victimID, "e2e")
	require.NoError(t, err)

	// Webhook logs: one about the victim alone, one listing the victim and the teammate
	f.webhookID = ulid.NewWebhookID()
	_, err = q.Exec(ctx, `INSERT INTO webhooks (id, project_id, name, url, event_type) VALUES ($1, $2, 'w', 'https://hook.example', 'points_awarded')`, f.webhookID, f.projectID)
	require.NoError(t, err)
	single, _ := json.Marshal(map[string]any{"event_type": "points_awarded", "user": map[string]any{"id": f.victimID, "email": "ola@example.com", "name": "Ola Nordmann"}})
	multi, _ := json.Marshal(map[string]any{"event_type": "quiz_finalized", "data": map[string]any{"results": []map[string]any{
		{"user_id": f.victimID, "members_id": f.victimMembersID},
		{"user_id": f.teammateID, "members_id": "TEST-" + f.teammateID},
	}}})
	for _, payload := range [][]byte{single, multi} {
		_, err = q.Exec(ctx, `INSERT INTO webhook_logs (id, webhook_id, event_type, request_payload, duration_ms) VALUES ($1, $2, 'x', $3, 1)`, ulid.NewWebhookLogID(), f.webhookID, payload)
		require.NoError(t, err)
	}
	return f
}

func countRows(t *testing.T, ctx context.Context, dbMgr *testutil.TestDBManager, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx, query, args...).Scan(&n))
	return n
}

// assertLeaderboardsMatchRegenerate checks that the incremental state equals
// a full rebuild from score_journal, i.e. the erasure left no stale points or
// member counts. last_score_at is left out: the score_journal delete trigger
// subtracts points but never moves a group's last_score_at back, so a group
// keeps the time of the erased user's last score (no personal data).
func assertLeaderboardsMatchRegenerate(t *testing.T, ctx context.Context, q *sqlc.Queries) {
	t.Helper()
	strip := func(snap map[string][]string) map[string][]map[string]any {
		out := map[string][]map[string]any{}
		for table, rows := range snap {
			for _, raw := range rows {
				var row map[string]any
				require.NoError(t, json.Unmarshal([]byte(raw), &row))
				delete(row, "last_score_at")
				out[table] = append(out[table], row)
			}
		}
		return out
	}
	incremental := strip(snapshotLeaderboards(t, ctx, q))
	require.NoError(t, q.RegenerateLeaderboards(ctx))
	regenerated := strip(snapshotLeaderboards(t, ctx, q))
	for _, table := range leaderboardTables {
		assert.ElementsMatch(t, regenerated[table], incremental[table], "%s matches a full rebuild", table)
	}
}

func TestGdprEraseUser(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	f := setupGdprFixture(t, ctx, dbMgr)

	router, cleanup, err := testutil.SetupTestServer(ctx, dbMgr)
	require.NoError(t, err)
	defer cleanup()
	client := testutil.NewGraphQLClient(router)
	defer client.Close()

	superToken, err := testutil.GenerateSuperAdminToken(f.adminID)
	require.NoError(t, err)
	adminToken, err := testutil.GenerateAdminToken(f.teammateID) // ADMIN, not superadmin
	require.NoError(t, err)
	victimToken, err := testutil.GenerateUserToken(f.victimID)
	require.NoError(t, err)

	target := map[string]any{"userId": f.victimID}
	eraseVars := func(name string) map[string]any {
		return map[string]any{"input": map[string]any{"target": target, "confirmation": name}}
	}

	teamBefore, err := dbMgr.GetLeaderboardProjectTeamPoints(ctx, f.projectID, f.teamAID)
	require.NoError(t, err)
	require.Equal(t, int64(150), teamBefore, "team A has the victim's 140 and the teammate's 10")

	t.Run("admin without superadmin cannot preview or erase", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, gdprPreviewQuery, map[string]any{"target": target})
		assert.True(t, resp.HasErrors())
		resp = client.WithAuth(adminToken).MustExecute(t, gdprEraseMutation, eraseVars("Ola Nordmann"))
		assert.True(t, resp.HasErrors())
	})

	t.Run("preview counts the data", func(t *testing.T) {
		resp := client.WithAuth(superToken).MustExecute(t, gdprPreviewQuery, map[string]any{"target": target})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var out struct {
			P struct {
				UserID          string  `json:"userId"`
				Name            string  `json:"name"`
				PersonUUID      string  `json:"personUuid"`
				AlreadyErasedAt *string `json:"alreadyErasedAt"`
				Counts          map[string]int
			} `json:"gdprErasurePreview"`
		}
		require.NoError(t, resp.UnmarshalData(&out))
		assert.Equal(t, f.victimID, out.P.UserID)
		assert.Equal(t, "Ola Nordmann", out.P.Name)
		assert.Equal(t, f.victimUUID.String(), out.P.PersonUUID)
		assert.Nil(t, out.P.AlreadyErasedAt)
		assert.Equal(t, 2, out.P.Counts["scoreEntries"])
		assert.Equal(t, 140, out.P.Counts["totalPoints"])
		assert.Equal(t, 3, out.P.Counts["memberships"])
		assert.Equal(t, 1, out.P.Counts["roles"])
		assert.Equal(t, 1, out.P.Counts["feedback"])
		assert.Equal(t, 1, out.P.Counts["pushRecords"])
		assert.Equal(t, 1, out.P.Counts["authSessions"])
		assert.Equal(t, 1, out.P.Counts["contentEvents"])
		assert.Equal(t, 1, out.P.Counts["pendingConsentEvents"])
		assert.Equal(t, 2, out.P.Counts["webhookLogs"])
	})

	t.Run("lookup by identifier never reveals the name", func(t *testing.T) {
		uuidTarget := map[string]any{"personUuid": f.victimUUID.String()}
		resp := client.WithAuth(superToken).MustExecute(t, gdprPreviewQuery, map[string]any{"target": uuidTarget})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var out struct {
			P struct {
				UserID string  `json:"userId"`
				Name   *string `json:"name"`
			} `json:"gdprErasurePreview"`
		}
		require.NoError(t, resp.UnmarshalData(&out))
		assert.Equal(t, f.victimID, out.P.UserID)
		assert.Nil(t, out.P.Name)

		// The name does not confirm an identifier lookup
		resp = client.WithAuth(superToken).MustExecute(t, gdprEraseMutation,
			map[string]any{"input": map[string]any{"target": uuidTarget, "confirmation": "Ola Nordmann"}})
		require.True(t, resp.HasErrors())
		assert.Contains(t, resp.ErrorMessage(), "does not match")
		assert.Nil(t, userScrubbedAtInDB(t, ctx, dbMgr, f.victimID))
	})

	t.Run("wrong name is rejected and changes nothing", func(t *testing.T) {
		resp := client.WithAuth(superToken).MustExecute(t, gdprEraseMutation, eraseVars("Kari Nordmann"))
		require.True(t, resp.HasErrors())
		assert.Contains(t, resp.ErrorMessage(), "does not match")
		assert.Equal(t, 2, countRows(t, ctx, dbMgr, `SELECT count(*) FROM score_journal WHERE user_id = $1`, f.victimID))
	})

	t.Run("victim token works before erasure", func(t *testing.T) {
		resp := client.WithAuth(victimToken).MustExecute(t, `{ me { id } }`, nil)
		assert.NotContains(t, resp.ErrorMessage(), "HTTP 401")
	})

	t.Run("erase", func(t *testing.T) {
		resp := client.WithAuth(superToken).MustExecute(t, gdprEraseMutation, eraseVars("  ola   NORDMANN "))
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var out struct {
			R struct {
				ErasureID string `json:"erasureId"`
				UserID    string `json:"userId"`
				Counts    map[string]int
			} `json:"gdprEraseUser"`
		}
		require.NoError(t, resp.UnmarshalData(&out))
		assert.True(t, ulid.IsGdprErasureID(out.R.ErasureID))
		assert.Equal(t, f.victimID, out.R.UserID)
		assert.Equal(t, 2, out.R.Counts["scoreEntries"])
		assert.Equal(t, 2, out.R.Counts["webhookLogs"])
	})

	t.Run("user-keyed data is gone", func(t *testing.T) {
		for _, table := range []string{
			"score_journal", "team_members", "user_projects", "user_events", "user_roles",
			"user_feedback", "push_subscriptions", "auth_sessions",
			"leaderboard_project_persons", "leaderboard_event_persons", "leaderboard_apply_queue",
		} {
			assert.Zero(t, countRows(t, ctx, dbMgr, `SELECT count(*) FROM `+table+` WHERE user_id = $1`, f.victimID), table)
		}
		assert.Zero(t, countRows(t, ctx, dbMgr, `SELECT count(*) FROM external_content_events WHERE person_id = $1`, f.victimUUID))
		assert.Zero(t, countRows(t, ctx, dbMgr, `SELECT count(*) FROM pending_consent_events WHERE members_id = $1`, f.victimUUID.String()))
	})

	t.Run("webhook logs keep other users", func(t *testing.T) {
		assert.Equal(t, 1, countRows(t, ctx, dbMgr, `SELECT count(*) FROM webhook_logs`), "the single-user log is deleted")
		var payload []byte
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx, `SELECT request_payload FROM webhook_logs`).Scan(&payload))
		assert.NotContains(t, string(payload), f.victimID)
		assert.Contains(t, string(payload), f.teammateID)
	})

	t.Run("user row is an anonymized tombstone", func(t *testing.T) {
		var name, email, membersID, gender string
		var personUUID pgtype.UUID
		var firstName *string
		var birthdate time.Time
		var scrubbedAt pgtype.Timestamptz
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT name, email, members_id, gender, person_uuid, first_name, birthdate, scrubbed_at FROM users WHERE id = $1`, f.victimID).
			Scan(&name, &email, &membersID, &gender, &personUUID, &firstName, &birthdate, &scrubbedAt))
		assert.Equal(t, "Deleted user", name)
		assert.Equal(t, "deleted+"+f.victimID+"@invalid", email)
		assert.Equal(t, "deleted:"+f.victimID, membersID)
		assert.Equal(t, "UNKNOWN", gender)
		assert.False(t, personUUID.Valid, "person_uuid cleared, so a new login creates a fresh user")
		assert.Nil(t, firstName)
		assert.Equal(t, 1900, birthdate.Year())
		assert.True(t, scrubbedAt.Valid)

		_, err := dbMgr.DB.Queries.GetUserByPersonUUID(ctx, pgtype.UUID{Bytes: f.victimUUID, Valid: true})
		assert.True(t, errors.Is(err, pgx.ErrNoRows), "login lookup by person_uuid finds nothing")
	})

	t.Run("role assigned by the victim survives", func(t *testing.T) {
		assert.Equal(t, 1, countRows(t, ctx, dbMgr, `SELECT count(*) FROM user_roles WHERE user_id = $1 AND assigned_by = $2`, f.teammateID, f.victimID))
	})

	t.Run("erasure is recorded", func(t *testing.T) {
		var membersID *string
		var personUUID pgtype.UUID
		var erasedBy *string
		require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx,
			`SELECT members_id, person_uuid, erased_by FROM gdpr_erasures WHERE user_id = $1`, f.victimID).Scan(&membersID, &personUUID, &erasedBy))
		require.NotNil(t, membersID)
		assert.Equal(t, f.victimMembersID, *membersID)
		assert.Equal(t, f.victimUUID, uuid.UUID(personUUID.Bytes))
		require.NotNil(t, erasedBy)
		assert.Equal(t, f.adminID, *erasedBy)
	})

	t.Run("team, superteam and church boards lost the victim's points", func(t *testing.T) {
		team, err := dbMgr.GetLeaderboardProjectTeamPoints(ctx, f.projectID, f.teamAID)
		require.NoError(t, err)
		assert.Equal(t, int64(10), team)
		eventTeam, err := dbMgr.GetLeaderboardEventTeamPoints(ctx, f.eventID, f.teamAID)
		require.NoError(t, err)
		assert.Equal(t, int64(10), eventTeam)
		superTeam, err := dbMgr.GetLeaderboardProjectSuperTeamPoints(ctx, f.projectID, f.superTeamID)
		require.NoError(t, err)
		assert.Equal(t, int64(35), superTeam)

		assertLeaderboardsMatchRegenerate(t, ctx, dbMgr.DB.Queries)
	})

	t.Run("victim's old access token is rejected", func(t *testing.T) {
		resp := client.WithAuth(victimToken).MustExecute(t, `{ me { id } }`, nil)
		require.True(t, resp.HasErrors())
		assert.Contains(t, resp.ErrorMessage(), "HTTP 401")
	})

	t.Run("user query shows scrubbedAt", func(t *testing.T) {
		resp := client.WithAuth(superToken).MustExecute(t, `query($id: ID!) { user(id: $id) { name scrubbedAt } }`, map[string]any{"id": f.victimID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var out struct {
			User struct {
				Name       string  `json:"name"`
				ScrubbedAt *string `json:"scrubbedAt"`
			} `json:"user"`
		}
		require.NoError(t, resp.UnmarshalData(&out))
		assert.Equal(t, "Deleted user", out.User.Name)
		assert.NotNil(t, out.User.ScrubbedAt)
	})

	t.Run("second erasure is refused", func(t *testing.T) {
		resp := client.WithAuth(superToken).MustExecute(t, gdprEraseMutation, eraseVars("Deleted user"))
		require.True(t, resp.HasErrors())
		assert.Contains(t, resp.ErrorMessage(), "already erased")
	})

	t.Run("preview by members id reports the earlier erasure", func(t *testing.T) {
		// The tombstone's members_id changed, so this finds no user, only the erasure record.
		resp := client.WithAuth(superToken).MustExecute(t, gdprPreviewQuery, map[string]any{"target": map[string]any{"personUuid": f.victimUUID.String()}})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var out struct {
			P struct {
				UserID          *string `json:"userId"`
				AlreadyErasedAt *string `json:"alreadyErasedAt"`
			} `json:"gdprErasurePreview"`
		}
		require.NoError(t, resp.UnmarshalData(&out))
		assert.Nil(t, out.P.UserID)
		assert.NotNil(t, out.P.AlreadyErasedAt)
	})
}

// TestGdprEraseAppliesQueuedDeltas erases a user whose latest score rows the
// apply worker has not processed yet. The leaderboards must still end equal
// to a full rebuild: the queued deltas are applied before the journal rows
// (and their subtraction) go.
func TestGdprEraseAppliesQueuedDeltas(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	f := setupGdprFixture(t, ctx, dbMgr)

	// Inserted without draining (the AddScore helpers drain), so the deltas
	// stay in leaderboard_apply_queue like before the worker's next tick.
	for _, s := range []struct {
		userID string
		event  *string
		points int
	}{{f.victimID, &f.eventID, 7}, {f.teammateID, nil, 3}} {
		_, err := dbMgr.DB.Pool.Exec(ctx,
			`INSERT INTO score_journal (id, project_id, event_id, user_id, points, source_type, reason) VALUES ($1, $2, $3, $4, $5, 'MANUAL', 'queued')`,
			ulid.NewScoreJournalID(), f.projectID, s.event, s.userID, s.points)
		require.NoError(t, err)
	}
	require.Positive(t, countRows(t, ctx, dbMgr, `SELECT count(*) FROM leaderboard_apply_queue WHERE user_id = $1`, f.victimID))

	svc := gdpr.NewService(dbMgr.DB.Queries, gdpr.PgxTxRunner(dbMgr.DB.Pool, dbMgr.DB.Queries), nil)
	res, err := svc.Erase(ctx, gdpr.Target{UserID: f.victimID}, "Ola Nordmann", f.adminID)
	require.NoError(t, err)
	assert.Equal(t, int64(3), res.Counts.ScoreEntries)

	// The worker drains the rest (the teammate's row)
	require.NoError(t, dbMgr.DrainLeaderboardApplyQueue(ctx))

	team, err := dbMgr.GetLeaderboardProjectTeamPoints(ctx, f.projectID, f.teamAID)
	require.NoError(t, err)
	assert.Equal(t, int64(13), team, "only the teammate's 10 + 3 remain")
	assertLeaderboardsMatchRegenerate(t, ctx, dbMgr.DB.Queries)
}

// TestGdprEraseMembersOnlyPerson erases a person who never got a user row.
func TestGdprEraseMembersOnlyPerson(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	require.NoError(t, dbMgr.Clean(ctx))
	_, err := dbMgr.Seed(ctx, 42, testutil.DefaultSeedConfig())
	require.NoError(t, err)

	personUUID := uuid.New()
	require.NoError(t, dbMgr.CreateExternalContentEvent(ctx, ulid.NewContentEventID(), personUUID, "task-1", nil, "test", nil))

	svc := gdpr.NewService(dbMgr.DB.Queries, gdpr.PgxTxRunner(dbMgr.DB.Pool, dbMgr.DB.Queries), nil)
	preview, err := svc.Preview(ctx, gdpr.Target{PersonUUID: personUUID.String()})
	require.NoError(t, err)
	assert.Empty(t, preview.UserID)
	assert.Equal(t, int64(1), preview.Counts.ContentEvents)

	// No name is known, so the identifier has to be retyped
	_, err = svc.Erase(ctx, gdpr.Target{PersonUUID: personUUID.String()}, "someone", "")
	assert.ErrorIs(t, err, gdpr.ErrConfirmationMismatch)

	res, err := svc.Erase(ctx, gdpr.Target{PersonUUID: personUUID.String()}, personUUID.String(), "")
	require.NoError(t, err)
	assert.Equal(t, int64(1), res.Counts.ContentEvents)
	assert.Zero(t, countRows(t, ctx, dbMgr, `SELECT count(*) FROM external_content_events WHERE person_id = $1`, personUUID))
	assert.Equal(t, 1, countRows(t, ctx, dbMgr, `SELECT count(*) FROM gdpr_erasures WHERE person_uuid = $1 AND user_id IS NULL`, personUUID))
}

// userScrubbedAtInDB returns the user's scrubbed_at (nil while not erased).
func userScrubbedAtInDB(t *testing.T, ctx context.Context, dbMgr *testutil.TestDBManager, userID string) *time.Time {
	t.Helper()
	var at *time.Time
	require.NoError(t, dbMgr.DB.Pool.QueryRow(ctx, `SELECT scrubbed_at FROM users WHERE id = $1`, userID).Scan(&at))
	return at
}
