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

// ConvertRowToProjectLink maps a project_links row onto the GraphQL model.
func ConvertRowToProjectLink(row *sqlc.ProjectLink) *model.ProjectLink {
	return &model.ProjectLink{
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

// projectLinksByProjectBatchFunc batches loading project links by project IDs.
// Rows arrive ordered by sort_order, and that order is preserved.
func projectLinksByProjectBatchFunc(db *database.DB, c *cache.CacheWithRegistry) func(context.Context, []string) []*dataloader.Result[[]*model.ProjectLink] {
	return func(ctx context.Context, projectIDs []string) []*dataloader.Result[[]*model.ProjectLink] {
		linksByProject, missingProjectIDs := partitionProjectLinksByProjectCache(projectIDs, c)

		if len(missingProjectIDs) > 0 {
			rows, err := db.Queries.GetProjectLinksByProjectIDs(ctx, missingProjectIDs)
			if err != nil {
				results := make([]*dataloader.Result[[]*model.ProjectLink], len(projectIDs))
				for i := range results {
					results[i] = &dataloader.Result[[]*model.ProjectLink]{Error: err}
				}
				return results
			}
			storeProjectLinksByProjectInCache(missingProjectIDs, rows, linksByProject, c)
		}

		results := make([]*dataloader.Result[[]*model.ProjectLink], len(projectIDs))
		for i, projectID := range projectIDs {
			links := linksByProject[projectID]
			if links == nil {
				links = []*model.ProjectLink{}
			}
			results[i] = &dataloader.Result[[]*model.ProjectLink]{Data: links}
		}
		return results
	}
}

// partitionProjectLinksByProjectCache splits the requested (possibly duplicated)
// project IDs into those already served from cache and the deduplicated set that
// still needs a DB round-trip.
func partitionProjectLinksByProjectCache(projectIDs []string, c *cache.CacheWithRegistry) (cached map[string][]*model.ProjectLink, missing []string) {
	cached = make(map[string][]*model.ProjectLink)
	missing = []string{}
	seen := make(map[string]bool)

	for _, projectID := range projectIDs {
		if seen[projectID] {
			continue
		}
		seen[projectID] = true

		cacheKey := cache.ProjectLinksByProjectKey(projectID)
		if val, ok := c.Get(cacheKey); ok {
			if links, ok := val.([]*model.ProjectLink); ok {
				cached[projectID] = links
				continue
			}
		}
		missing = append(missing, projectID)
	}

	return cached, missing
}

// storeProjectLinksByProjectInCache groups freshly fetched rows by project ID and writes
// each requested-but-missing project's (possibly empty) link list into both the result
// map and the cache, so a project with no links is cached as an empty slice rather than
// remaining a permanent cache miss.
func storeProjectLinksByProjectInCache(missingProjectIDs []string, rows []*sqlc.ProjectLink, linksByProject map[string][]*model.ProjectLink, c *cache.CacheWithRegistry) {
	for _, row := range rows {
		linksByProject[row.ProjectID] = append(linksByProject[row.ProjectID], ConvertRowToProjectLink(row))
	}

	for _, projectID := range missingProjectIDs {
		links := linksByProject[projectID]
		if links == nil {
			links = []*model.ProjectLink{}
		}
		linksByProject[projectID] = links
		c.Set(cache.ProjectLinksByProjectKey(projectID), links)
	}
}
