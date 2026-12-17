package loaders

import (
	"context"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/bcc-media/wayfarer/internal/graph/scalars"
	"github.com/graph-gophers/dataloader/v7"
)

// ConvertRowToExternalLink maps a external_links row onto the GraphQL model.
func ConvertRowToExternalLink(row *sqlc.ExternalLink) *model.ExternalLink {
	return &model.ExternalLink{
		ID:          row.ID,
		ProjectID:   row.ProjectID,
		Title:       row.Title,
		Description: row.Description,
		URL:         row.Url,
		ImageURL:    row.ImageUrl,
		SortOrder:   int(row.SortOrder),
		CreatedAt:   scalars.DateTime{Time: row.CreatedAt.Time},
		UpdatedAt:   scalars.DateTime{Time: row.UpdatedAt.Time},
	}
}

// externalLinksByProjectBatchFunc batches loading external links by project IDs.
func externalLinksByProjectBatchFunc(db *database.DB, c *cache.CacheWithRegistry) func(context.Context, []string) []*dataloader.Result[[]*model.ExternalLink] {
	return func(ctx context.Context, projectIDs []string) []*dataloader.Result[[]*model.ExternalLink] {
		linksByProject, missingProjectIDs := partitionExternalLinksByProjectCache(projectIDs, c)

		if len(missingProjectIDs) > 0 {
			rows, err := db.Queries.GetExternalLinksByProjectIDs(ctx, missingProjectIDs)
			if err != nil {
				results := make([]*dataloader.Result[[]*model.ExternalLink], len(projectIDs))
				for i := range results {
					results[i] = &dataloader.Result[[]*model.ExternalLink]{Error: err}
				}
				return results
			}
			storeExternalLinksByProjectInCache(missingProjectIDs, rows, linksByProject, c)
		}

		results := make([]*dataloader.Result[[]*model.ExternalLink], len(projectIDs))
		for i, projectID := range projectIDs {
			links := linksByProject[projectID]
			if links == nil {
				links = []*model.ExternalLink{}
			}
			results[i] = &dataloader.Result[[]*model.ExternalLink]{Data: links}
		}
		return results
	}
}

// partitionExternalLinksByProjectCache splits project IDs into cached and
// (deduplicated) missing.
func partitionExternalLinksByProjectCache(projectIDs []string, c *cache.CacheWithRegistry) (cached map[string][]*model.ExternalLink, missing []string) {
	cached = make(map[string][]*model.ExternalLink)
	missing = []string{}
	seen := make(map[string]bool)

	for _, projectID := range projectIDs {
		if seen[projectID] {
			continue
		}
		seen[projectID] = true

		cacheKey := cache.ExternalLinksByProjectKey(projectID)
		if val, ok := c.Get(cacheKey); ok {
			if links, ok := val.([]*model.ExternalLink); ok {
				cached[projectID] = links
				continue
			}
		}
		missing = append(missing, projectID)
	}

	return cached, missing
}

// storeExternalLinksByProjectInCache groups rows by project and caches each
// list, empty ones too.
func storeExternalLinksByProjectInCache(missingProjectIDs []string, rows []*sqlc.ExternalLink, linksByProject map[string][]*model.ExternalLink, c *cache.CacheWithRegistry) {
	for _, row := range rows {
		linksByProject[row.ProjectID] = append(linksByProject[row.ProjectID], ConvertRowToExternalLink(row))
	}

	for _, projectID := range missingProjectIDs {
		links := linksByProject[projectID]
		if links == nil {
			links = []*model.ExternalLink{}
		}
		linksByProject[projectID] = links
		c.Set(cache.ExternalLinksByProjectKey(projectID), links)
	}
}
