package gdpr

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/members"
	"github.com/bcc-media/wayfarer/internal/services/gdpr/mocks"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testUserID  = "US01ARZ3NDEKTSV4RRFFQ69G5FAV"
	adminUserID = "US01ARZ3NDEKTSV4RRFFQ69G5FAW"
	testUUID    = "6f1c1f0e-1a2b-4c3d-8e9f-0a1b2c3d4e5f"
)

func directTx(q Querier) TxRunner {
	return func(ctx context.Context, fn func(Querier) error) error { return fn(q) }
}

func TestTargetValidate(t *testing.T) {
	tests := []struct {
		name    string
		target  Target
		wantErr bool
		want    Target
	}{
		{"user id", Target{UserID: " " + testUserID + " "}, false, Target{UserID: testUserID}},
		{"members id", Target{MembersID: "12345"}, false, Target{MembersID: "12345"}},
		{"person uuid normalized", Target{PersonUUID: "6F1C1F0E-1A2B-4C3D-8E9F-0A1B2C3D4E5F"}, false, Target{PersonUUID: testUUID}},
		{"none", Target{}, true, Target{}},
		{"two", Target{UserID: testUserID, MembersID: "1"}, true, Target{}},
		{"bad user id", Target{UserID: "CH01ARZ3NDEKTSV4RRFFQ69G5FAV"}, true, Target{}},
		{"non-numeric members id", Target{MembersID: "deleted:US1"}, true, Target{}},
		{"bad uuid", Target{PersonUUID: "nope"}, true, Target{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.target.Validate()
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrInvalidTarget)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, tt.target)
		})
	}
}

func TestConfirmationMatches(t *testing.T) {
	assert.True(t, ConfirmationMatches("Ola Nordmann", "Ola Nordmann"))
	assert.True(t, ConfirmationMatches("  ola   NORDMANN ", "Ola Nordmann"))
	assert.False(t, ConfirmationMatches("Ola", "Ola Nordmann"))
	assert.False(t, ConfirmationMatches("", ""), "empty phrase never matches")
	assert.False(t, ConfirmationMatches("   ", ""), "blank never matches")
}

func userRow(scrubbed bool) *sqlc.GetUserForErasureByIDRow {
	row := &sqlc.GetUserForErasureByIDRow{
		ID:         testUserID,
		MembersID:  "12345",
		PersonUuid: pgtype.UUID{Bytes: uuid.MustParse(testUUID), Valid: true},
		Name:       "Ola Nordmann",
	}
	if scrubbed {
		row.ScrubbedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	}
	return row
}

// expectUserDeletes expects every user-keyed delete once and returns 1 row each.
func expectUserDeletes(q *mocks.MockQuerier, calls *[]string) {
	record := func(name string) func(mock.Arguments) {
		return func(mock.Arguments) { *calls = append(*calls, name) }
	}
	q.EXPECT().ApplyUserLeaderboardQueue(mock.Anything, testUserID).Return(0, nil).Run(func(context.Context, string) { *calls = append(*calls, "apply") })
	q.EXPECT().GetUserScoreScopes(mock.Anything, testUserID).Return([]*sqlc.GetUserScoreScopesRow{{ProjectID: "PR1"}}, nil)
	for _, name := range []string{
		"DeleteUserScoreJournal", "DeleteUserTeamMemberships", "DeleteUserEventMemberships",
		"DeleteUserProjectMemberships", "DeleteUserLeaderboardPersonRows",
		"DeleteUserAchievementsForErasure", "DeleteUserChallengeCompletionsForErasure",
		"DeleteUserChallengeEnrollmentsForErasure", "DeleteUserContentProgressForErasure",
		"DeleteUserStreakProgressForErasure", "DeleteUserQuizSubmissionsForErasure",
		"DeleteUserQuizSessionAccessForErasure", "DeleteUserConsentHistoryForErasure",
		"DeleteUserFeedbackForErasure", "DeleteUserPushSubscriptionsForErasure",
		"DeleteUserPushPreferencesForErasure", "DeleteUserAuthSessionsForErasure",
		"DeleteUserRolesForErasure", "DeleteUserWebhookLogs", "StripUserFromWebhookLogResults",
	} {
		q.On(name, mock.Anything, testUserID).Return(int64(1), nil).Run(record(name)).Once()
	}
}

func TestEraseUser(t *testing.T) {
	ctx := context.Background()
	q := mocks.NewMockQuerier(t)
	var calls []string

	q.EXPECT().GetUserForErasureByID(mock.Anything, testUserID).Return(userRow(false), nil)
	q.EXPECT().GetGdprErasureByIdentifiers(mock.Anything, mock.Anything).Return(nil, pgx.ErrNoRows)
	q.EXPECT().LockUserForErasure(mock.Anything, testUserID).Return(&sqlc.LockUserForErasureRow{ID: testUserID}, nil)
	expectUserDeletes(q, &calls)
	q.EXPECT().DeleteExternalContentEventsByPersonUUID(mock.Anything, pgUUID(testUUID)).Return(3, nil)
	q.EXPECT().DeletePendingConsentEventsForErasure(mock.Anything, sqlc.DeletePendingConsentEventsForErasureParams{
		PersonUuidText: testUUID, MembersID: "12345",
	}).Return(1, nil)
	q.EXPECT().AnonymizeUser(mock.Anything, testUserID).Return(nil).Run(func(context.Context, string) { calls = append(calls, "anonymize") })
	q.EXPECT().CreateGdprErasure(mock.Anything, mock.MatchedBy(func(p sqlc.CreateGdprErasureParams) bool {
		return p.UserID != nil && *p.UserID == testUserID &&
			p.MembersID != nil && *p.MembersID == "12345" &&
			p.PersonUuid == pgUUID(testUUID) &&
			p.ErasedBy != nil && *p.ErasedBy == adminUserID
	})).Return(&sqlc.GdprErasure{ID: "GE01ARZ3NDEKTSV4RRFFQ69G5FAV"}, nil)

	svc := NewService(q, directTx(q), nil)
	res, err := svc.Erase(ctx, Target{UserID: testUserID}, " ola  nordmann", adminUserID)
	require.NoError(t, err)

	assert.Equal(t, "GE01ARZ3NDEKTSV4RRFFQ69G5FAV", res.ErasureID)
	assert.Equal(t, int64(1), res.Counts.ScoreEntries)
	assert.Equal(t, int64(3), res.Counts.Memberships)
	assert.Equal(t, int64(2), res.Counts.WebhookLogs)
	assert.Equal(t, int64(3), res.Counts.ContentEvents)
	assert.Equal(t, []ScoreScope{{ProjectID: "PR1"}}, res.ScoreScopes)

	// Leaderboard ordering: queue applied, then journal, then memberships; anonymize last.
	require.GreaterOrEqual(t, len(calls), 5)
	assert.Equal(t, []string{"apply", "DeleteUserScoreJournal", "DeleteUserTeamMemberships", "DeleteUserEventMemberships", "DeleteUserProjectMemberships"}, calls[:5])
	assert.Equal(t, "anonymize", calls[len(calls)-1])
}

func TestEraseUser_ConfirmationMismatch(t *testing.T) {
	q := mocks.NewMockQuerier(t)
	q.EXPECT().GetUserForErasureByID(mock.Anything, testUserID).Return(userRow(false), nil)
	q.EXPECT().GetGdprErasureByIdentifiers(mock.Anything, mock.Anything).Return(nil, pgx.ErrNoRows)

	_, err := NewService(q, directTx(q), nil).Erase(context.Background(), Target{UserID: testUserID}, "Kari Nordmann", adminUserID)
	assert.ErrorIs(t, err, ErrConfirmationMismatch)
}

func TestEraseUser_AlreadyErased(t *testing.T) {
	q := mocks.NewMockQuerier(t)
	q.EXPECT().GetUserForErasureByID(mock.Anything, testUserID).Return(userRow(true), nil)
	q.EXPECT().GetGdprErasureByIdentifiers(mock.Anything, mock.Anything).Return(nil, pgx.ErrNoRows)

	_, err := NewService(q, directTx(q), nil).Erase(context.Background(), Target{UserID: testUserID}, "Ola Nordmann", adminUserID)
	assert.ErrorIs(t, err, ErrAlreadyErased)
}

func TestEraseUser_UnknownUserID(t *testing.T) {
	q := mocks.NewMockQuerier(t)
	q.EXPECT().GetUserForErasureByID(mock.Anything, testUserID).Return(nil, pgx.ErrNoRows)

	_, err := NewService(q, directTx(q), nil).Erase(context.Background(), Target{UserID: testUserID}, "x", adminUserID)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestEraseUser_TxErrorPropagates(t *testing.T) {
	q := mocks.NewMockQuerier(t)
	failing := func(ctx context.Context, fn func(Querier) error) error { return errors.New("db down") }

	_, err := NewService(q, failing, nil).Erase(context.Background(), Target{UserID: testUserID}, "x", adminUserID)
	assert.EqualError(t, err, "db down")
}

func TestErase_MembersOnlyPerson(t *testing.T) {
	ctx := context.Background()
	q := mocks.NewMockQuerier(t)
	ml := mocks.NewMockMemberLookup(t)

	q.EXPECT().GetUserForErasureByMembersID(mock.Anything, "777").Return(nil, pgx.ErrNoRows)
	ml.EXPECT().Lookup(mock.Anything, 777).Return(&members.Member{FirstName: "Kari", LastName: "Nordmann", Uid: uuid.MustParse(testUUID)}, nil)
	q.EXPECT().GetGdprErasureByIdentifiers(mock.Anything, mock.Anything).Return(nil, pgx.ErrNoRows)
	q.EXPECT().DeleteExternalContentEventsByPersonUUID(mock.Anything, pgUUID(testUUID)).Return(2, nil)
	q.EXPECT().DeletePendingConsentEventsForErasure(mock.Anything, mock.Anything).Return(0, nil)
	q.EXPECT().CreateGdprErasure(mock.Anything, mock.MatchedBy(func(p sqlc.CreateGdprErasureParams) bool {
		return p.UserID == nil && p.MembersID != nil && *p.MembersID == "777" && p.PersonUuid == pgUUID(testUUID)
	})).Return(&sqlc.GdprErasure{ID: "GE01ARZ3NDEKTSV4RRFFQ69G5FAV"}, nil)

	// Confirmed by the identifier; the Members name is never used or exposed.
	res, err := NewService(q, directTx(q), ml).Erase(ctx, Target{MembersID: "777"}, " 777 ", adminUserID)
	require.NoError(t, err)
	assert.Empty(t, res.Subject.UserID)
	assert.Empty(t, res.Subject.Name)
	assert.Equal(t, int64(2), res.Counts.ContentEvents)
}

func TestPreview_UnknownNameRequiresIdentifier(t *testing.T) {
	ctx := context.Background()
	q := mocks.NewMockQuerier(t)

	q.EXPECT().GetUserForErasureByPersonUUID(mock.Anything, pgUUID(testUUID)).Return(nil, pgx.ErrNoRows)
	q.EXPECT().GetGdprErasureByIdentifiers(mock.Anything, mock.Anything).Return(&sqlc.GdprErasure{
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}, nil)
	q.EXPECT().CountUserErasureData(mock.Anything, sqlc.CountUserErasureDataParams{
		PersonUuid: pgUUID(testUUID), PersonUuidText: testUUID,
	}).Return(&sqlc.CountUserErasureDataRow{ContentEvents: 4}, nil)

	p, err := NewService(q, directTx(q), nil).Preview(ctx, Target{PersonUUID: testUUID})
	require.NoError(t, err)
	assert.Empty(t, p.Name)
	assert.Equal(t, testUUID, p.ConfirmPhrase)
	assert.NotNil(t, p.AlreadyErasedAt)
	assert.Equal(t, int64(4), p.Counts.ContentEvents)
}

func TestPreview_IdentifierLookupHidesName(t *testing.T) {
	ctx := context.Background()
	q := mocks.NewMockQuerier(t)

	row := sqlc.GetUserForErasureByPersonUUIDRow(*userRow(false))
	q.EXPECT().GetUserForErasureByPersonUUID(mock.Anything, pgUUID(testUUID)).Return(&row, nil)
	q.EXPECT().GetGdprErasureByIdentifiers(mock.Anything, mock.Anything).Return(nil, pgx.ErrNoRows)
	q.EXPECT().CountUserErasureData(mock.Anything, mock.Anything).Return(&sqlc.CountUserErasureDataRow{}, nil)

	p, err := NewService(q, directTx(q), nil).Preview(ctx, Target{PersonUUID: testUUID})
	require.NoError(t, err)
	assert.Equal(t, testUserID, p.UserID)
	assert.Empty(t, p.Name)
	assert.Equal(t, testUUID, p.ConfirmPhrase)
}

func TestErase_IdentifierLookupRejectsName(t *testing.T) {
	q := mocks.NewMockQuerier(t)

	row := sqlc.GetUserForErasureByPersonUUIDRow(*userRow(false))
	q.EXPECT().GetUserForErasureByPersonUUID(mock.Anything, pgUUID(testUUID)).Return(&row, nil)
	q.EXPECT().GetGdprErasureByIdentifiers(mock.Anything, mock.Anything).Return(nil, pgx.ErrNoRows)

	_, err := NewService(q, directTx(q), nil).Erase(context.Background(), Target{PersonUUID: testUUID}, "Ola Nordmann", adminUserID)
	assert.ErrorIs(t, err, ErrConfirmationMismatch)
}
