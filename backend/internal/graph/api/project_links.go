package api

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
)

// validateProjectLinkTitle checks a title that is about to be stored.
func validateProjectLinkTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return "", fmt.Errorf("title is required")
	}
	return trimmed, nil
}

// validateProjectLinkURL checks a URL that is about to be stored. Only http and
// https are accepted: the link is rendered as an anchor in the participant app,
// where a javascript: or data: href would be a script injection.
func validateProjectLinkURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("url is required")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("url is not a valid URL")
	}

	switch strings.ToLower(parsed.Scheme) {
	case "http", "https":
	default:
		return "", fmt.Errorf("url must start with http:// or https://")
	}

	if parsed.Host == "" {
		return "", fmt.Errorf("url is missing a host")
	}

	return trimmed, nil
}

// optionalProjectLinkText normalises an optional text field for storage.
// Returns the value to store and whether the field should be cleared — an
// explicitly sent empty string means "clear", an omitted field means "keep".
func optionalProjectLinkText(value *string) (stored *string, clear bool) {
	if value == nil {
		return nil, false
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, true
	}
	return &trimmed, false
}

// getProjectLinks loads a project's links through the dataloader and applies
// translations for the requested language.
func (r *Resolver) getProjectLinks(ctx context.Context, projectID string) ([]model.ProjectLink, error) {
	thunk := r.Loaders.ProjectLinksByProjectLoader.Load(ctx, projectID)
	links, err := thunk()
	if err != nil {
		return nil, fmt.Errorf("failed to load project links: %w", err)
	}

	// The loader hands out pointers into cached slices, so translation has to
	// work on copies rather than mutating what the next request will read.
	result := make([]model.ProjectLink, 0, len(links))
	for _, link := range links {
		result = append(result, *link)
	}

	r.applyTranslationsToProjectLinks(ctx, result)
	return result, nil
}

// authorizeProjectLink loads a link and checks that the caller may manage the
// project it belongs to. Returns the link row.
func (r *Resolver) authorizeProjectLink(ctx context.Context, userID, linkID string) (*sqlc.ProjectLink, error) {
	link, err := r.DB.Queries.GetProjectLinkByID(ctx, linkID)
	if err != nil {
		return nil, fmt.Errorf("project link not found: %w", err)
	}

	if !r.RoleService.CanManageProject(ctx, userID, link.ProjectID) {
		return nil, fmt.Errorf("unauthorized to manage links in this project")
	}

	return link, nil
}
