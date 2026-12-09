// Package gdpr erases a person from Wayfarer on a GDPR request.
//
// The user row is kept as an anonymized tombstone (same id) so that admin
// references to it (user_roles.assigned_by, file_uploads.uploaded_by, quiz
// sessions, bulk jobs) stay valid. Everything personal and every score
// contribution is deleted. See notes/gdpr-erasure.md.
package gdpr

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/members"
	"github.com/bcc-media/wayfarer/internal/ulid"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	// ErrInvalidTarget means the target did not name exactly one valid identifier.
	ErrInvalidTarget = errors.New("give exactly one of userId, membersId or personUuid")
	// ErrNameMismatch means the retyped confirmation did not match.
	ErrNameMismatch = errors.New("confirmation does not match the person's name")
	// ErrAlreadyErased means the user row is already a tombstone.
	ErrAlreadyErased = errors.New("user is already erased")
	// ErrNotFound means a userId target names no user.
	ErrNotFound = errors.New("user not found")
)

var numericRe = regexp.MustCompile(`^[0-9]+$`)

// Querier is the database surface the service needs. *sqlc.Queries satisfies it.
type Querier interface {
	GetUserForErasureByID(ctx context.Context, id string) (*sqlc.GetUserForErasureByIDRow, error)
	GetUserForErasureByMembersID(ctx context.Context, membersID string) (*sqlc.GetUserForErasureByMembersIDRow, error)
	GetUserForErasureByPersonUUID(ctx context.Context, personUuid pgtype.UUID) (*sqlc.GetUserForErasureByPersonUUIDRow, error)
	GetGdprErasureByIdentifiers(ctx context.Context, arg sqlc.GetGdprErasureByIdentifiersParams) (*sqlc.GdprErasure, error)
	CountUserErasureData(ctx context.Context, arg sqlc.CountUserErasureDataParams) (*sqlc.CountUserErasureDataRow, error)

	LockUserForErasure(ctx context.Context, id string) (*sqlc.LockUserForErasureRow, error)
	ApplyUserLeaderboardQueue(ctx context.Context, userID string) (int64, error)
	GetUserScoreScopes(ctx context.Context, userID string) ([]*sqlc.GetUserScoreScopesRow, error)
	DeleteUserScoreJournal(ctx context.Context, userID string) (int64, error)
	DeleteUserTeamMemberships(ctx context.Context, userID string) (int64, error)
	DeleteUserEventMemberships(ctx context.Context, userID string) (int64, error)
	DeleteUserProjectMemberships(ctx context.Context, userID string) (int64, error)
	DeleteUserLeaderboardPersonRows(ctx context.Context, userID string) (int64, error)
	DeleteUserAchievementsForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserChallengeCompletionsForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserChallengeEnrollmentsForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserContentProgressForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserStreakProgressForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserQuizSubmissionsForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserQuizSessionAccessForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserConsentHistoryForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserFeedbackForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserPushSubscriptionsForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserPushPreferencesForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserAuthSessionsForErasure(ctx context.Context, userID string) (int64, error)
	DeleteUserRolesForErasure(ctx context.Context, userID string) (int64, error)
	DeleteExternalContentEventsByPersonUUID(ctx context.Context, personUuid pgtype.UUID) (int64, error)
	DeletePendingConsentEventsForErasure(ctx context.Context, arg sqlc.DeletePendingConsentEventsForErasureParams) (int64, error)
	DeleteUserWebhookLogs(ctx context.Context, userID string) (int64, error)
	StripUserFromWebhookLogResults(ctx context.Context, userID string) (int64, error)
	AnonymizeUser(ctx context.Context, id string) error
	CreateGdprErasure(ctx context.Context, arg sqlc.CreateGdprErasureParams) (*sqlc.GdprErasure, error)
}

// MemberLookup finds a person in BCC Members. *members.Client satisfies it.
type MemberLookup interface {
	Lookup(ctx context.Context, personID int) (*members.Member, error)
}

// TxRunner runs fn in one database transaction, committing when it returns nil.
type TxRunner func(ctx context.Context, fn func(q Querier) error) error

// Target names the person to erase. Exactly one field is set.
type Target struct {
	UserID     string
	MembersID  string
	PersonUUID string
}

// Validate normalizes the target and checks that exactly one valid identifier is set.
func (t *Target) Validate() error {
	t.UserID = strings.TrimSpace(t.UserID)
	t.MembersID = strings.TrimSpace(t.MembersID)
	t.PersonUUID = strings.TrimSpace(t.PersonUUID)

	set := 0
	for _, v := range []string{t.UserID, t.MembersID, t.PersonUUID} {
		if v != "" {
			set++
		}
	}
	if set != 1 {
		return ErrInvalidTarget
	}
	switch {
	case t.UserID != "" && !ulid.IsUserID(t.UserID):
		return fmt.Errorf("%w: invalid userId", ErrInvalidTarget)
	case t.MembersID != "" && !numericRe.MatchString(t.MembersID):
		return fmt.Errorf("%w: membersId must be numeric", ErrInvalidTarget)
	case t.PersonUUID != "":
		u, err := uuid.Parse(t.PersonUUID)
		if err != nil {
			return fmt.Errorf("%w: invalid personUuid", ErrInvalidTarget)
		}
		t.PersonUUID = u.String()
	}
	return nil
}

// identifier returns the single identifier the target was given.
func (t Target) identifier() string {
	switch {
	case t.UserID != "":
		return t.UserID
	case t.MembersID != "":
		return t.MembersID
	default:
		return t.PersonUUID
	}
}

// Counts holds rows per category.
type Counts struct {
	ScoreEntries         int64
	TotalPoints          int64
	Achievements         int64
	ChallengeRecords     int64
	Memberships          int64
	ProgressRecords      int64
	QuizRecords          int64
	ConsentRecords       int64
	Feedback             int64
	PushRecords          int64
	AuthSessions         int64
	Roles                int64
	ContentEvents        int64
	PendingConsentEvents int64
	WebhookLogs          int64
}

// Subject is a resolved target: who the erasure applies to.
type Subject struct {
	UserID          string // "" when the person has no user row
	MembersID       string
	PersonUUID      string
	Name            string // "" when unknown
	NameFromMembers bool
	ScrubbedAt      *time.Time // set when the user row is already a tombstone
	AlreadyErasedAt *time.Time
	// ConfirmPhrase is what the superadmin has to retype: the name, or the
	// identifier when no name is known.
	ConfirmPhrase string
}

// Preview is the result of a dry run.
type Preview struct {
	Subject
	Counts Counts
}

// Result is the outcome of an erasure.
type Result struct {
	ErasureID string
	Subject   Subject
	Counts    Counts
	// ScoreScopes lists the projects/events whose leaderboards changed.
	ScoreScopes []ScoreScope
}

// ScoreScope is a project, optionally an event, the user had scores in.
type ScoreScope struct {
	ProjectID string
	EventID   *string
}

// Service erases users.
type Service struct {
	queries Querier
	runInTx TxRunner
	members MemberLookup // may be nil
}

// NewService creates a Service. members may be nil (no Members name lookup).
func NewService(queries Querier, runInTx TxRunner, membersLookup MemberLookup) *Service {
	return &Service{queries: queries, runInTx: runInTx, members: membersLookup}
}

// Preview resolves the target and counts what an erasure would delete.
func (s *Service) Preview(ctx context.Context, target Target) (*Preview, error) {
	if err := target.Validate(); err != nil {
		return nil, err
	}
	subject, err := s.resolve(ctx, s.queries, target)
	if err != nil {
		return nil, err
	}
	counts, err := s.count(ctx, s.queries, subject)
	if err != nil {
		return nil, err
	}
	return &Preview{Subject: *subject, Counts: counts}, nil
}

// Erase deletes everything the preview counts, anonymizes the user row and
// records the erasure, in one transaction. confirm must match the subject's
// name (or identifier when no name is known). erasedBy is the superadmin.
func (s *Service) Erase(ctx context.Context, target Target, confirm, erasedBy string) (*Result, error) {
	if err := target.Validate(); err != nil {
		return nil, err
	}

	var result *Result
	err := s.runInTx(ctx, func(q Querier) error {
		subject, err := s.resolve(ctx, q, target)
		if err != nil {
			return err
		}
		if subject.ScrubbedAt != nil {
			return ErrAlreadyErased
		}
		if !ConfirmationMatches(confirm, subject.ConfirmPhrase) {
			return ErrNameMismatch
		}

		res := &Result{Subject: *subject}
		if subject.UserID != "" {
			locked, err := q.LockUserForErasure(ctx, subject.UserID)
			if err != nil {
				return fmt.Errorf("failed to lock user: %w", err)
			}
			if locked.ScrubbedAt.Valid {
				return ErrAlreadyErased
			}
			if err := eraseUserRows(ctx, q, subject.UserID, res); err != nil {
				return err
			}
		}
		if err := eraseIdentityRows(ctx, q, subject, &res.Counts); err != nil {
			return err
		}
		if subject.UserID != "" {
			if err := q.AnonymizeUser(ctx, subject.UserID); err != nil {
				return fmt.Errorf("failed to anonymize user: %w", err)
			}
		}

		params := sqlc.CreateGdprErasureParams{
			ID:         ulid.NewGdprErasureID(),
			UserID:     nilIfEmpty(subject.UserID),
			MembersID:  nilIfEmpty(subject.MembersID),
			PersonUuid: pgUUID(subject.PersonUUID),
			ErasedBy:   nilIfEmpty(erasedBy),
		}
		erasure, err := q.CreateGdprErasure(ctx, params)
		if err != nil {
			return fmt.Errorf("failed to record erasure: %w", err)
		}
		res.ErasureID = erasure.ID
		result = res
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// eraseUserRows deletes everything keyed by the user id. Order matters: the
// score_journal delete trigger subtracts points from the team, superteam and
// church boards through the user's memberships and church, so it runs while
// both still exist, and after the user's queued deltas were applied.
func eraseUserRows(ctx context.Context, q Querier, userID string, res *Result) error {
	if _, err := q.ApplyUserLeaderboardQueue(ctx, userID); err != nil {
		return fmt.Errorf("failed to apply queued leaderboard deltas: %w", err)
	}

	scopes, err := q.GetUserScoreScopes(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to load score scopes: %w", err)
	}
	for _, sc := range scopes {
		res.ScoreScopes = append(res.ScoreScopes, ScoreScope{ProjectID: sc.ProjectID, EventID: sc.EventID})
	}

	c := &res.Counts
	steps := []struct {
		name string
		fn   func(context.Context, string) (int64, error)
		dst  *int64
	}{
		{"score journal", q.DeleteUserScoreJournal, &c.ScoreEntries},
		{"team memberships", q.DeleteUserTeamMemberships, &c.Memberships},
		{"event memberships", q.DeleteUserEventMemberships, &c.Memberships},
		{"project memberships", q.DeleteUserProjectMemberships, &c.Memberships},
		{"leaderboard person rows", q.DeleteUserLeaderboardPersonRows, nil},
		{"achievements", q.DeleteUserAchievementsForErasure, &c.Achievements},
		{"challenge completions", q.DeleteUserChallengeCompletionsForErasure, &c.ChallengeRecords},
		{"challenge enrollments", q.DeleteUserChallengeEnrollmentsForErasure, &c.ChallengeRecords},
		{"content progress", q.DeleteUserContentProgressForErasure, &c.ProgressRecords},
		{"streak progress", q.DeleteUserStreakProgressForErasure, &c.ProgressRecords},
		{"quiz submissions", q.DeleteUserQuizSubmissionsForErasure, &c.QuizRecords},
		{"quiz session access", q.DeleteUserQuizSessionAccessForErasure, &c.QuizRecords},
		{"consent history", q.DeleteUserConsentHistoryForErasure, &c.ConsentRecords},
		{"feedback", q.DeleteUserFeedbackForErasure, &c.Feedback},
		{"push subscriptions", q.DeleteUserPushSubscriptionsForErasure, &c.PushRecords},
		{"push preferences", q.DeleteUserPushPreferencesForErasure, &c.PushRecords},
		{"auth sessions", q.DeleteUserAuthSessionsForErasure, &c.AuthSessions},
		{"roles", q.DeleteUserRolesForErasure, &c.Roles},
		{"webhook logs", q.DeleteUserWebhookLogs, &c.WebhookLogs},
		{"webhook log results", q.StripUserFromWebhookLogResults, &c.WebhookLogs},
	}
	for _, st := range steps {
		n, err := st.fn(ctx, userID)
		if err != nil {
			return fmt.Errorf("failed to delete %s: %w", st.name, err)
		}
		if st.dst != nil {
			*st.dst += n
		}
	}
	return nil
}

// eraseIdentityRows deletes rows keyed by the Members identity rather than the
// user id. They exist for people who never got a user row, too.
func eraseIdentityRows(ctx context.Context, q Querier, subject *Subject, c *Counts) error {
	if subject.PersonUUID != "" {
		n, err := q.DeleteExternalContentEventsByPersonUUID(ctx, pgUUID(subject.PersonUUID))
		if err != nil {
			return fmt.Errorf("failed to delete content events: %w", err)
		}
		c.ContentEvents += n
	}
	if subject.PersonUUID != "" || subject.MembersID != "" {
		n, err := q.DeletePendingConsentEventsForErasure(ctx, sqlc.DeletePendingConsentEventsForErasureParams{
			PersonUuidText: subject.PersonUUID,
			MembersID:      subject.MembersID,
		})
		if err != nil {
			return fmt.Errorf("failed to delete pending consent events: %w", err)
		}
		c.PendingConsentEvents += n
	}
	return nil
}

// resolve finds the user row (if any) and the person's identifiers and name.
func (s *Service) resolve(ctx context.Context, q Querier, target Target) (*Subject, error) {
	var row *sqlc.GetUserForErasureByIDRow
	var err error
	switch {
	case target.UserID != "":
		row, err = q.GetUserForErasureByID(ctx, target.UserID)
	case target.MembersID != "":
		var r *sqlc.GetUserForErasureByMembersIDRow
		r, err = q.GetUserForErasureByMembersID(ctx, target.MembersID)
		if r != nil {
			row = (*sqlc.GetUserForErasureByIDRow)(r)
		}
	default:
		var r *sqlc.GetUserForErasureByPersonUUIDRow
		r, err = q.GetUserForErasureByPersonUUID(ctx, pgUUID(target.PersonUUID))
		if r != nil {
			row = (*sqlc.GetUserForErasureByIDRow)(r)
		}
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to look up user: %w", err)
	}
	found := err == nil && row != nil
	if !found && target.UserID != "" {
		return nil, ErrNotFound
	}

	subject := &Subject{MembersID: target.MembersID, PersonUUID: target.PersonUUID}
	if found {
		subject.UserID = row.ID
		subject.Name = row.Name
		if row.ScrubbedAt.Valid {
			t := row.ScrubbedAt.Time
			subject.ScrubbedAt = &t
			subject.Name = ""
		} else {
			subject.MembersID = row.MembersID
		}
		if row.PersonUuid.Valid {
			subject.PersonUUID = uuid.UUID(row.PersonUuid.Bytes).String()
		}
	} else if target.MembersID != "" && s.members != nil {
		s.lookupMember(ctx, subject)
	}

	prior, err := q.GetGdprErasureByIdentifiers(ctx, sqlc.GetGdprErasureByIdentifiersParams{
		UserID:     subject.UserID,
		MembersID:  subject.MembersID,
		PersonUuid: pgUUID(subject.PersonUUID),
	})
	switch {
	case err == nil && prior != nil:
		t := prior.CreatedAt.Time
		subject.AlreadyErasedAt = &t
	case err != nil && !errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf("failed to look up earlier erasures: %w", err)
	}

	subject.ConfirmPhrase = subject.Name
	if subject.ConfirmPhrase == "" {
		subject.ConfirmPhrase = target.identifier()
	}
	return subject, nil
}

// lookupMember fills name and person UUID from Members. Failures are not
// fatal: the superadmin then retypes the identifier.
func (s *Service) lookupMember(ctx context.Context, subject *Subject) {
	id, err := strconv.Atoi(subject.MembersID)
	if err != nil {
		return
	}
	m, err := s.members.Lookup(ctx, id)
	if err != nil || m == nil {
		return
	}
	if name := MemberFullName(m); name != "" {
		subject.Name = name
		subject.NameFromMembers = true
	}
	if subject.PersonUUID == "" && m.Uid != uuid.Nil {
		subject.PersonUUID = m.Uid.String()
	}
}

func (s *Service) count(ctx context.Context, q Querier, subject *Subject) (Counts, error) {
	row, err := q.CountUserErasureData(ctx, sqlc.CountUserErasureDataParams{
		UserID:         subject.UserID,
		PersonUuid:     pgUUID(subject.PersonUUID),
		PersonUuidText: subject.PersonUUID,
		MembersID:      subject.MembersID,
	})
	if err != nil {
		return Counts{}, fmt.Errorf("failed to count user data: %w", err)
	}
	return Counts(*row), nil
}

// MemberFullName builds the name Wayfarer would store for a Members person
// (as in handlers/auth.go): "First Last", else first name, else display name.
func MemberFullName(m *members.Member) string {
	first := strings.TrimSpace(m.FirstName)
	last := strings.TrimSpace(m.LastName)
	switch {
	case first != "" && last != "":
		return first + " " + last
	case first != "":
		return first
	default:
		return strings.TrimSpace(m.DisplayName)
	}
}

// ConfirmationMatches compares a retyped confirmation with the expected
// phrase, ignoring case and runs of whitespace. An empty phrase never matches.
func ConfirmationMatches(typed, expected string) bool {
	e := normalize(expected)
	return e != "" && normalize(typed) == e
}

func normalize(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func pgUUID(s string) pgtype.UUID {
	if s == "" {
		return pgtype.UUID{}
	}
	u, err := uuid.Parse(s)
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: u, Valid: true}
}

// TxBeginner starts a transaction. *pgxpool.Pool satisfies it.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// PgxTxRunner runs fn in a pgx transaction using sqlc queries bound to it.
func PgxTxRunner(pool TxBeginner, queries *sqlc.Queries) TxRunner {
	return func(ctx context.Context, fn func(q Querier) error) error {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := fn(queries.WithTx(tx)); err != nil {
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit erasure: %w", err)
		}
		return nil
	}
}
