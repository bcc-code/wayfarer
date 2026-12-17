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

// ConvertRowToExternalLink maps an external_links row onto the GraphQL model.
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

// externalLinksByProjectBatchFunc loads external links by project ID. There are
// only ever one or two active projects, so a single cache miss refetches them all.
func externalLinksByProjectBatchFunc(db *database.DB, c *cache.CacheWithRegistry) func(context.Context, []string) []*dataloader.Result[[]*model.ExternalLink] {
	return func(ctx context.Context, projectIDs []string) []*dataloader.Result[[]*model.ExternalLink] {
		results := make([]*dataloader.Result[[]*model.ExternalLink], len(projectIDs))

		if linksByProject, ok := cachedExternalLinks(projectIDs, c); ok {
			for i, projectID := range projectIDs {
				results[i] = &dataloader.Result[[]*model.ExternalLink]{Data: linksByProject[projectID]}
			}
			return results
		}

		rows, err := db.Queries.GetExternalLinksByProjectIDs(ctx, projectIDs)
		if err != nil {
			for i := range results {
				results[i] = &dataloader.Result[[]*model.ExternalLink]{Error: err}
			}
			return results
		}

		linksByProject := groupExternalLinksByProject(projectIDs, rows)
		for i, projectID := range projectIDs {
			c.Set(cache.ExternalLinksByProjectKey(projectID), linksByProject[projectID])
			results[i] = &dataloader.Result[[]*model.ExternalLink]{Data: linksByProject[projectID]}
		}
		return results
	}
}

// cachedExternalLinks returns the cached links of every project, or false if
// any project is missing.
func cachedExternalLinks(projectIDs []string, c *cache.CacheWithRegistry) (map[string][]*model.ExternalLink, bool) {
	linksByProject := make(map[string][]*model.ExternalLink, len(projectIDs))
	for _, projectID := range projectIDs {
		val, ok := c.Get(cache.ExternalLinksByProjectKey(projectID))
		if !ok {
			return nil, false
		}
		links, ok := val.([]*model.ExternalLink)
		if !ok {
			return nil, false
		}
		linksByProject[projectID] = links
	}
	return linksByProject, true
}

// groupExternalLinksByProject groups rows by project, keeping their order. Every
// requested project gets a list, empty if it has no links, so it is cached too.
func groupExternalLinksByProject(projectIDs []string, rows []*sqlc.ExternalLink) map[string][]*model.ExternalLink {
	linksByProject := make(map[string][]*model.ExternalLink, len(projectIDs))
	for _, projectID := range projectIDs {
		linksByProject[projectID] = []*model.ExternalLink{}
	}
	for _, row := range rows {
		linksByProject[row.ProjectID] = append(linksByProject[row.ProjectID], ConvertRowToExternalLink(row))
	}
	return linksByProject
}
