package loaders

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/graph/scalars"
	"github.com/google/uuid"
	"github.com/graph-gophers/dataloader/v7"
)

// userByIDBatchFunc batches user loading by IDs
func userByIDBatchFunc(db *database.DB, c *cache.CacheWithRegistry) func(context.Context, []string) []*dataloader.Result[*model.User] {
	return func(ctx context.Context, ids []string) []*dataloader.Result[*model.User] {
		// Check cache first for each ID
		userMap := make(map[string]*model.User)
		missingIDs := []string{}

		for _, id := range ids {
			cacheKey := cache.UserKey(id)
			if cached, ok := c.Get(cacheKey); ok {
				if user, ok := cached.(*model.User); ok {
					userMap[id] = user
					continue
				}
			}
			missingIDs = append(missingIDs, id)
		}

		// Query database only for cache misses
		if len(missingIDs) > 0 {
			rows, err := db.Queries.GetUsersByIDs(ctx, missingIDs)
			if err != nil {
				// Return error for all IDs
				results := make([]*dataloader.Result[*model.User], len(ids))
				for i := range results {
					results[i] = &dataloader.Result[*model.User]{Error: err}
				}
				return results
			}

			// Fetch consent data for all users
			latestConsents, userConsentsMap := fetchConsentDataForUsers(ctx, db, c, missingIDs)

			// Convert to GraphQL model and populate cache
			for _, row := range rows {
				// Convert birthdate to string (always valid since birthdate is required)
				birthdateStr := row.Birthdate.Time.Format("2006-01-02")

				// Build consent status for this user
				consentStatus := buildConsentStatus(row.ID, row.Birthdate.Time, latestConsents, userConsentsMap)

				// Use display_name if available, otherwise fall back to name
				displayName := row.Name
				if row.DisplayName != nil && *row.DisplayName != "" {
					displayName = *row.DisplayName
				}

				// Convert PersonUuid if valid
				var personUUID *string
				if row.PersonUuid.Valid {
					s := uuid.UUID(row.PersonUuid.Bytes).String()
					personUUID = &s
				}

				var churchLockedUntil *scalars.DateTime
				if row.ChurchLockedUntil.Valid {
					dt := scalars.DateTime{Time: row.ChurchLockedUntil.Time}
					churchLockedUntil = &dt
				}

				var erasedAt *time.Time
				if row.ScrubbedAt.Valid {
					t := row.ScrubbedAt.Time
					erasedAt = &t
				}

				user := &model.User{
					ID:                row.ID,
					MembersID:         row.MembersID,
					PersonUUID:        personUUID,
					Gender:            model.Gender(row.Gender),
					ChurchID:          row.ChurchID,
					ChurchLockedUntil: churchLockedUntil,
					Birthdate:         birthdateStr,
					Email:             row.Email,
					Name:              displayName,
					ImageURL:          row.AvatarUrl,
					ConsentStatus:     consentStatus,
					Language:          row.Language,
					CreatedAt:         scalars.DateTime{Time: row.CreatedAt.Time},
					ErasedAt:          erasedAt,
				}

				userMap[row.ID] = user
				// Store in cache with default TTL (15 minutes)
				c.Set(cache.UserKey(row.ID), user)
			}
		}

		// Return results in same order as input IDs
		results := make([]*dataloader.Result[*model.User], len(ids))
		for i, id := range ids {
			if user, ok := userMap[id]; ok {
				results[i] = &dataloader.Result[*model.User]{Data: user}
			} else {
				results[i] = &dataloader.Result[*model.User]{
					Error: fmt.Errorf("user not found: %s", id),
				}
			}
		}
		return results
	}
}

// currentProjectID reads the setting directly — internal/services imports this
// package, so SettingsService can't be used here. Empty on failure (global only).
func currentProjectID(ctx context.Context, db *database.DB) string {
	value, err := db.Queries.GetSettingText(ctx, "current_project_id")
	if err != nil {
		slog.Error("loaders: failed to read current project for consent scoping", "error", err)
		return ""
	}
	if value == nil {
		return ""
	}

	return *value
}

// fetchConsentDataForUsers fetches all consent data needed to build ConsentStatus for users
// Returns: latestConsents (map of consent ID -> Consent), userConsentsMap (map of userID -> map of consent ID -> UserConsent, per version)
func fetchConsentDataForUsers(ctx context.Context, db *database.DB, c *cache.CacheWithRegistry, userIDs []string) (map[string]*model.Consent, map[string]map[string]*model.UserConsent) {
	// 1. Get the latest published consents that apply to the current project
	// (the project's own plus global ones), cached per project
	projectID := currentProjectID(ctx, db)

	latestConsents := make(map[string]*model.Consent)
	cacheKey := cache.LatestConsentsKey(projectID)
	if cached, ok := c.Get(cacheKey); ok {
		if consents, ok := cached.(map[string]*model.Consent); ok {
			latestConsents = consents
		}
	} else {
		// Query latest consents from DB
		rows, err := db.Queries.GetLatestPublishedConsentsForProject(ctx, projectID)
		if err == nil {
			for _, row := range rows {
				var publishedAt *scalars.DateTime
				if row.PublishedAt.Valid {
					dt := scalars.DateTime{Time: row.PublishedAt.Time}
					publishedAt = &dt
				}

				var archivedAt *scalars.DateTime
				if row.ArchivedAt.Valid {
					dt := scalars.DateTime{Time: row.ArchivedAt.Time}
					archivedAt = &dt
				}

				managementType := model.ConsentManagementTypeLocal
				if row.IsRemote {
					managementType = model.ConsentManagementTypeRemote
				}

				consent := &model.Consent{
					ID:             row.ID,
					Key:            row.Key,
					Version:        int(row.Version),
					Title:          row.Title,
					ShortText:      row.ShortText,
					BodyMarkdown:   row.Body,
					URL:            row.Url,
					PublishedAt:    publishedAt,
					ArchivedAt:     archivedAt,
					ManagementType: managementType,
					ManagedBy:      row.ManagedBy,
					ProjectID:      row.ProjectID,
					IsRequired:     row.IsRequired,
				}
				latestConsents[row.ID] = consent
			}
			// Cache for 15 minutes
			c.Set(cacheKey, latestConsents)
		}
	}

	// 2. Get current user consent statuses for all users
	userConsentsMap := make(map[string]map[string]*model.UserConsent)
	if len(userIDs) > 0 {
		rows, err := db.Queries.GetCurrentUserConsentStatusesByUsers(ctx, userIDs)
		if err == nil {
			for _, row := range rows {
				action := model.ConsentActionAccepted
				if row.Action == "REJECTED" {
					action = model.ConsentActionRejected
				}

				userConsent := &model.UserConsent{
					ID:         row.ID,
					ConsentID:  row.ConsentID,
					Action:     action,
					ActionDate: scalars.DateTime{Time: row.OccurredAt.Time},
					// Consent will be resolved via resolver using ConsentByIDLoader
				}

				if userConsentsMap[row.UserID] == nil {
					userConsentsMap[row.UserID] = make(map[string]*model.UserConsent)
				}
				// Index by consent ID: answers are per version (00117), so an answer
				// to an old version leaves the latest one pending
				userConsentsMap[row.UserID][row.ConsentID] = userConsent
			}
		}
	}

	return latestConsents, userConsentsMap
}

// calculateAge returns the age in years based on a birthdate (year difference)
func calculateAge(birthdate time.Time) int {
	return time.Now().Year() - birthdate.Year()
}

// buildConsentStatus builds the ConsentStatus for a user
func buildConsentStatus(userID string, birthdate time.Time, latestConsents map[string]*model.Consent, userConsentsMap map[string]map[string]*model.UserConsent) *model.ConsentStatus {
	userConsents := userConsentsMap[userID]
	if userConsents == nil {
		userConsents = make(map[string]*model.UserConsent)
	}

	userAge := calculateAge(birthdate)

	pendingConsents := make([]model.Consent, 0)
	acceptedConsents := make([]model.UserConsent, 0)
	rejectedConsents := make([]model.UserConsent, 0)

	// Iterate through all latest published consents
	for _, consent := range latestConsents {
		// Skip LOCAL (internal) consents for users under 13
		if userAge < 13 && consent.ManagementType == model.ConsentManagementTypeLocal {
			continue
		}

		// Answers are per version: only an answer to this one counts
		if userConsent, hasAction := userConsents[consent.ID]; hasAction {
			// User has taken action on this consent
			switch userConsent.Action {
			case model.ConsentActionAccepted:
				acceptedConsents = append(acceptedConsents, *userConsent)
			case model.ConsentActionRejected:
				rejectedConsents = append(rejectedConsents, *userConsent)
			}
		} else {
			// User hasn't taken any action yet
			pendingConsents = append(pendingConsents, *consent)
		}
	}

	return &model.ConsentStatus{
		PendingConsents:  pendingConsents,
		AcceptedConsents: acceptedConsents,
		RejectedConsents: rejectedConsents,
	}
}
