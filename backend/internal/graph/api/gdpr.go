package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/graph/scalars"
	"github.com/bcc-media/wayfarer/internal/middleware"
	"github.com/bcc-media/wayfarer/internal/services/gdpr"
)

func gdprTargetFromModel(t *model.GdprErasureTarget) gdpr.Target {
	if t == nil {
		return gdpr.Target{}
	}
	deref := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	return gdpr.Target{UserID: deref(t.UserID), MembersID: deref(t.MembersID), PersonUUID: deref(t.PersonUUID)}
}

func gdprCountsToModel(c gdpr.Counts) *model.GdprErasureCounts {
	return &model.GdprErasureCounts{
		ScoreEntries:         int(c.ScoreEntries),
		TotalPoints:          int(c.TotalPoints),
		Achievements:         int(c.Achievements),
		ChallengeRecords:     int(c.ChallengeRecords),
		Memberships:          int(c.Memberships),
		ProgressRecords:      int(c.ProgressRecords),
		QuizRecords:          int(c.QuizRecords),
		ConsentRecords:       int(c.ConsentRecords),
		Feedback:             int(c.Feedback),
		PushRecords:          int(c.PushRecords),
		AuthSessions:         int(c.AuthSessions),
		Roles:                int(c.Roles),
		ContentEvents:        int(c.ContentEvents),
		PendingConsentEvents: int(c.PendingConsentEvents),
		WebhookLogs:          int(c.WebhookLogs),
	}
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// gdprUserError maps service errors to messages safe to show the admin.
func gdprUserError(err error) error {
	switch {
	case errors.Is(err, gdpr.ErrInvalidTarget),
		errors.Is(err, gdpr.ErrNameMismatch),
		errors.Is(err, gdpr.ErrAlreadyErased),
		errors.Is(err, gdpr.ErrNotFound):
		return err
	default:
		slog.Error("gdpr erasure failed", "error", err)
		return fmt.Errorf("erasure failed")
	}
}

func (r *Resolver) gdprErasurePreview(ctx context.Context, target *model.GdprErasureTarget) (*model.GdprErasurePreview, error) {
	if err := r.requireSuperAdmin(ctx); err != nil {
		return nil, err
	}
	p, err := r.GdprService.Preview(ctx, gdprTargetFromModel(target))
	if err != nil {
		return nil, gdprUserError(err)
	}
	out := &model.GdprErasurePreview{
		UserID:          strPtrOrNil(p.UserID),
		MembersID:       strPtrOrNil(p.MembersID),
		PersonUUID:      strPtrOrNil(p.PersonUUID),
		Name:            strPtrOrNil(p.Name),
		NameFromMembers: p.NameFromMembers,
		Counts:          gdprCountsToModel(p.Counts),
	}
	switch {
	case p.AlreadyErasedAt != nil:
		out.AlreadyErasedAt = &scalars.DateTime{Time: *p.AlreadyErasedAt}
	case p.ScrubbedAt != nil:
		out.AlreadyErasedAt = &scalars.DateTime{Time: *p.ScrubbedAt}
	}
	return out, nil
}

func (r *Resolver) gdprEraseUser(ctx context.Context, input model.GdprEraseUserInput) (*model.GdprErasureResult, error) {
	// @requireRole already checked; checked again because this is destructive.
	if err := r.requireSuperAdmin(ctx); err != nil {
		return nil, err
	}
	adminID, _ := middleware.GetUserID(ctx)
	res, err := r.GdprService.Erase(ctx, gdprTargetFromModel(input.Target), input.ConfirmName, adminID)
	if err != nil {
		return nil, gdprUserError(err)
	}

	if res.Subject.UserID != "" {
		// Old access tokens of the erased user stop working on this instance
		// now, and on the others at their next blocklist reload.
		r.ErasedUsers.Add(res.Subject.UserID)
	}
	// The user appears in many cached lists (team members, leaderboards,
	// filters) and their points left team, superteam and church boards.
	// Erasure is rare, so drop everything rather than chase each key.
	r.Cache.Clear()

	// Identifiers are deliberately not logged: the erasure row holds them.
	slog.Info("gdpr erasure completed",
		"erasure_id", res.ErasureID,
		"erased_by", adminID,
		"had_user_row", res.Subject.UserID != "",
		"score_entries", res.Counts.ScoreEntries,
	)

	return &model.GdprErasureResult{
		ErasureID: res.ErasureID,
		UserID:    strPtrOrNil(res.Subject.UserID),
		Counts:    gdprCountsToModel(res.Counts),
	}, nil
}

// userScrubbedAt loads the user (cached) to read its scrubbed_at.
func (r *Resolver) userScrubbedAt(ctx context.Context, obj *model.User) (*scalars.DateTime, error) {
	if obj == nil {
		return nil, nil
	}
	if obj.ErasedAt == nil {
		loaded, err := r.Loaders.UserByIDLoader.Load(ctx, obj.ID)()
		if err != nil {
			return nil, fmt.Errorf("failed to load user: %w", err)
		}
		obj = loaded
	}
	if obj.ErasedAt == nil {
		return nil, nil
	}
	return &scalars.DateTime{Time: *obj.ErasedAt}, nil
}
