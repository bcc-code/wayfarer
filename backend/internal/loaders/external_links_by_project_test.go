package loaders

import (
	"context"
	"testing"

	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/graph/api/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCachedExternalLinks(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(c.Close)

	link := &model.ExternalLink{ID: "EL001", Title: "Cached link"}
	c.Set(cache.ExternalLinksByProjectKey("PR001"), []*model.ExternalLink{link})
	c.Set(cache.ExternalLinksByProjectKey("PR002"), []*model.ExternalLink{})
	c.Wait() // flush ristretto's async write buffer

	t.Run("every project cached", func(t *testing.T) {
		got, ok := cachedExternalLinks([]string{"PR001", "PR002"}, c)
		require.True(t, ok)
		assert.Equal(t, []*model.ExternalLink{link}, got["PR001"])
		assert.Empty(t, got["PR002"])
	})

	t.Run("one project missing", func(t *testing.T) {
		_, ok := cachedExternalLinks([]string{"PR001", "PR003"}, c)
		assert.False(t, ok)
	})
}

// With every project cached, the batch function never touches the database
// (db is nil here and would panic).
func TestExternalLinksByProjectBatchFunc_ServesFromCache(t *testing.T) {
	c, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	require.NoError(t, err)
	t.Cleanup(c.Close)

	link := &model.ExternalLink{ID: "EL001"}
	c.Set(cache.ExternalLinksByProjectKey("PR001"), []*model.ExternalLink{link})
	c.Wait()

	results := externalLinksByProjectBatchFunc(nil, c)(context.Background(), []string{"PR001"})
	require.Len(t, results, 1)
	require.NoError(t, results[0].Error)
	assert.Equal(t, []*model.ExternalLink{link}, results[0].Data)
}

func TestGroupExternalLinksByProject(t *testing.T) {
	rows := []*sqlc.ExternalLink{
		{ID: "EL001", ProjectID: "PR001", Title: "First", SortOrder: 0},
		{ID: "EL002", ProjectID: "PR001", Title: "Second", SortOrder: 1},
		{ID: "EL003", ProjectID: "PR002", Title: "Other project", SortOrder: 0},
	}

	got := groupExternalLinksByProject([]string{"PR001", "PR002", "PR404"}, rows)

	require.Len(t, got["PR001"], 2)
	assert.Equal(t, "EL001", got["PR001"][0].ID)
	assert.Equal(t, "EL002", got["PR001"][1].ID)
	require.Len(t, got["PR002"], 1)
	require.NotNil(t, got["PR404"], "a project without links gets an empty list, so it is cached")
	assert.Empty(t, got["PR404"])
}

func TestConvertRowToExternalLink(t *testing.T) {
	description := "Les Hebreerbrevet"
	imageURL := "https://cdn.example.com/hebrews.png"

	link := ConvertRowToExternalLink(&sqlc.ExternalLink{
		ID:          "EL001",
		ProjectID:   "PR001",
		Title:       "Hebrews Companion",
		Description: &description,
		Url:         "https://companion.bcc.media/read/1/",
		ImageUrl:    &imageURL,
		SortOrder:   3,
	})

	assert.Equal(t, "EL001", link.ID)
	assert.Equal(t, "PR001", link.ProjectID)
	assert.Equal(t, "Hebrews Companion", link.Title)
	require.NotNil(t, link.Description)
	assert.Equal(t, description, *link.Description)
	assert.Equal(t, "https://companion.bcc.media/read/1/", link.URL)
	require.NotNil(t, link.ImageURL)
	assert.Equal(t, imageURL, *link.ImageURL)
	assert.Equal(t, 3, link.SortOrder)
}
