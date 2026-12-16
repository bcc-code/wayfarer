package loaders

import (
	"testing"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPartitionProjectLinksByProjectCache_DeduplicatesInput(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(c.Close)

	cached, missing := partitionProjectLinksByProjectCache(
		[]string{"PR001", "PR002", "PR001", "PR002", "PR001"}, c,
	)

	assert.Empty(t, cached)
	assert.ElementsMatch(t, []string{"PR001", "PR002"}, missing)
	assert.Len(t, missing, 2, "each project ID should appear at most once in missing")
}

func TestPartitionProjectLinksByProjectCache_MixOfCachedAndUncached(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(c.Close)

	cachedLink := &model.ProjectLink{ID: "PL001", Title: "Cached link"}
	c.Set(cache.ProjectLinksByProjectKey("PR001"), []*model.ProjectLink{cachedLink})
	c.Wait() // deterministically flush ristretto's async write buffer

	cached, missing := partitionProjectLinksByProjectCache(
		[]string{"PR001", "PR002"}, c,
	)

	require.Contains(t, cached, "PR001")
	assert.Equal(t, []*model.ProjectLink{cachedLink}, cached["PR001"])
	assert.NotContains(t, cached, "PR002")
	assert.Equal(t, []string{"PR002"}, missing)
}

func TestStoreProjectLinksByProjectInCache_GroupsByProjectAndKeepsOrder(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(c.Close)

	rows := []*sqlc.ProjectLink{
		{ID: "PL001", ProjectID: "PR001", Title: "First", Url: "https://example.com/1", SortOrder: 0},
		{ID: "PL002", ProjectID: "PR001", Title: "Second", Url: "https://example.com/2", SortOrder: 1},
		{ID: "PL003", ProjectID: "PR002", Title: "Other project", Url: "https://example.com/3", SortOrder: 0},
	}

	linksByProject := make(map[string][]*model.ProjectLink)
	storeProjectLinksByProjectInCache([]string{"PR001", "PR002"}, rows, linksByProject, c)

	require.Len(t, linksByProject["PR001"], 2)
	assert.Equal(t, "PL001", linksByProject["PR001"][0].ID)
	assert.Equal(t, "PL002", linksByProject["PR001"][1].ID)
	require.Len(t, linksByProject["PR002"], 1)
	assert.Equal(t, "PL003", linksByProject["PR002"][0].ID)
}

// A project with no links must be cached as an empty slice, or it stays a
// permanent cache miss and hits the database on every request.
func TestStoreProjectLinksByProjectInCache_CachesEmptySliceForProjectWithNoLinks(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(c.Close)

	linksByProject := make(map[string][]*model.ProjectLink)
	storeProjectLinksByProjectInCache([]string{"PR404"}, []*sqlc.ProjectLink{}, linksByProject, c)
	c.Wait()

	assert.NotNil(t, linksByProject["PR404"])
	assert.Empty(t, linksByProject["PR404"])

	cached, missing := partitionProjectLinksByProjectCache([]string{"PR404"}, c)
	assert.Empty(t, missing, "an empty link list should be served from cache, not re-queried")
	assert.Contains(t, cached, "PR404")
}

func TestConvertRowToProjectLink(t *testing.T) {
	description := "Les Hebreerbrevet"
	imageURL := "https://cdn.example.com/hebrews.png"

	link := ConvertRowToProjectLink(&sqlc.ProjectLink{
		ID:          "PL001",
		ProjectID:   "PR001",
		Title:       "Hebrews Companion",
		Description: &description,
		Url:         "https://companion.bcc.media/read/1/",
		ImageUrl:    &imageURL,
		SortOrder:   3,
	})

	assert.Equal(t, "PL001", link.ID)
	assert.Equal(t, "PR001", link.ProjectID)
	assert.Equal(t, "Hebrews Companion", link.Title)
	require.NotNil(t, link.Description)
	assert.Equal(t, description, *link.Description)
	assert.Equal(t, "https://companion.bcc.media/read/1/", link.URL)
	require.NotNil(t, link.ImageURL)
	assert.Equal(t, imageURL, *link.ImageURL)
	assert.Equal(t, 3, link.SortOrder)
}
