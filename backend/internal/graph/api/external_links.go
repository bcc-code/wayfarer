package api

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
)

func validateExternalLinkTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return "", fmt.Errorf("title is required")
	}
	return trimmed, nil
}

// validateExternalLinkURL accepts only http(s): the link is rendered as an
// anchor, where a javascript: or data: href would be a script injection.
func validateExternalLinkURL(raw string) (string, error) {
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

// optionalExternalLinkText maps an omitted field to "keep" and an empty one to
// "clear".
func optionalExternalLinkText(value *string) (stored *string, clear bool) {
	if value == nil {
		return nil, false
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, true
	}
	return &trimmed, false
}

// validateExternalLinkOrder checks that ordered is exactly the project's links,
// each once.
func validateExternalLinkOrder(existing, ordered []string) error {
	if len(ordered) != len(existing) {
		return fmt.Errorf("link order must list all %d links of the project", len(existing))
	}
	remaining := make(map[string]bool, len(existing))
	for _, id := range existing {
		remaining[id] = true
	}
	for _, id := range ordered {
		if !remaining[id] {
			return fmt.Errorf("link %s is not in this project or is listed twice", id)
		}
		delete(remaining, id)
	}
	return nil
}

// getExternalLinks loads a project's links, translated.
func (r *Resolver) getExternalLinks(ctx context.Context, projectID string) ([]model.ExternalLink, error) {
	thunk := r.Loaders.ExternalLinksByProjectLoader.Load(ctx, projectID)
	links, err := thunk()
	if err != nil {
		return nil, fmt.Errorf("failed to load external links: %w", err)
	}

	// Copy: the loader returns pointers into the cache.
	result := make([]model.ExternalLink, 0, len(links))
	for _, link := range links {
		result = append(result, *link)
	}

	r.applyTranslationsToExternalLinks(ctx, result)
	return result, nil
}

// authorizeExternalLink loads a link the caller may manage.
func (r *Resolver) authorizeExternalLink(ctx context.Context, userID, linkID string) (*sqlc.ExternalLink, error) {
	link, err := r.DB.Queries.GetExternalLinkByID(ctx, linkID)
	if err != nil {
		return nil, fmt.Errorf("external link not found: %w", err)
	}

	if !r.RoleService.CanManageProject(ctx, userID, link.ProjectID) {
		return nil, fmt.Errorf("unauthorized to manage links in this project")
	}

	return link, nil
}
