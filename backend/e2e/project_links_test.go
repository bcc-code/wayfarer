package e2e

import (
	"context"
	"testing"

	"github.com/bcc-media/wayfarer/e2e/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	createProjectLinkMutation = `mutation($input: CreateProjectLinkInput!) {
		createProjectLink(input: $input) { id title description url sortOrder image { url } }
	}`
	updateProjectLinkMutation = `mutation($id: ID!, $input: UpdateProjectLinkInput!) {
		updateProjectLink(id: $id, input: $input) { id title description url image { url } }
	}`
	deleteProjectLinkMutation  = `mutation($id: ID!) { deleteProjectLink(id: $id) }`
	reorderProjectLinksMuation = `mutation($projectId: ID!, $linkIds: [ID!]!) {
		reorderProjectLinks(projectId: $projectId, linkIds: $linkIds) { id sortOrder }
	}`
	projectLinksQuery = `query($id: ID!) {
		project(id: $id) { links { id title description url sortOrder image { url } } }
	}`
)

type projectLinkNode struct {
	ID          string
	Title       string
	Description *string
	URL         string
	SortOrder   int
	Image       *struct{ URL string }
}

// createProjectLink creates a link and returns its ID.
func createProjectLink(t *testing.T, client *testutil.GraphQLClient, token string, input map[string]any) projectLinkNode {
	t.Helper()
	resp := client.WithAuth(token).MustExecute(t, createProjectLinkMutation, map[string]any{"input": input})
	require.False(t, resp.HasErrors(), resp.ErrorMessage())
	var created struct {
		CreateProjectLink projectLinkNode
	}
	require.NoError(t, resp.UnmarshalData(&created))
	return created.CreateProjectLink
}

func TestProjectLinks(t *testing.T) {
	ctx := context.Background()
	dbMgr, _ := GetTestEnv()
	require.NoError(t, dbMgr.Clean(ctx))
	setupLeaderboardTestData(t, ctx, dbMgr)
	require.NoError(t, dbMgr.AssignRole(ctx, userAdult20ID, testutil.RoleAdmin))

	router, cleanup, err := testutil.SetupTestServer(ctx, dbMgr)
	require.NoError(t, err)
	t.Cleanup(cleanup)
	client := testutil.NewGraphQLClient(router)
	t.Cleanup(client.Close)

	adminToken, err := testutil.GenerateAdminToken(userAdult20ID)
	require.NoError(t, err)
	userToken, err := testutil.GenerateUserToken(userYoung16ID)
	require.NoError(t, err)

	t.Run("creates a link with only the required fields", func(t *testing.T) {
		link := createProjectLink(t, client, adminToken, map[string]any{
			"projectId": testProjectID,
			"title":     "Hebrews Companion",
			"url":       "https://companion.bcc.media/read/1/",
		})

		assert.Equal(t, "Hebrews Companion", link.Title)
		assert.Equal(t, "https://companion.bcc.media/read/1/", link.URL)
		assert.Nil(t, link.Description)
		assert.Nil(t, link.Image)
		assert.Equal(t, 0, link.SortOrder, "the first link of a project starts at 0")
	})

	t.Run("rejects a non-http url", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, createProjectLinkMutation, map[string]any{
			"input": map[string]any{
				"projectId": testProjectID,
				"title":     "Bad",
				"url":       "javascript:alert(1)",
			},
		})
		assert.True(t, resp.HasErrors(), "a javascript: url must be refused")
	})

	t.Run("rejects a blank title", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, createProjectLinkMutation, map[string]any{
			"input": map[string]any{
				"projectId": testProjectID,
				"title":     "   ",
				"url":       "https://example.com",
			},
		})
		assert.True(t, resp.HasErrors(), "a whitespace-only title must be refused")
	})

	t.Run("new links go to the end of the list", func(t *testing.T) {
		second := createProjectLink(t, client, adminToken, map[string]any{
			"projectId":   testProjectID,
			"title":       "Sangbok",
			"description": "Alle sangene",
			"url":         "https://songs.bcc.no",
			"imageUrl":    "https://cdn.example.com/songs.png",
		})

		assert.Equal(t, 1, second.SortOrder)
		require.NotNil(t, second.Description)
		assert.Equal(t, "Alle sangene", *second.Description)
		require.NotNil(t, second.Image)
		assert.Equal(t, "https://cdn.example.com/songs.png", second.Image.URL)
	})

	t.Run("project exposes its links in sort order", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())

		var data struct {
			Project struct {
				Links []projectLinkNode
			}
		}
		require.NoError(t, resp.UnmarshalData(&data))
		require.Len(t, data.Project.Links, 2)
		assert.Equal(t, "Hebrews Companion", data.Project.Links[0].Title)
		assert.Equal(t, "Sangbok", data.Project.Links[1].Title)
	})

	t.Run("an empty string clears an optional field", func(t *testing.T) {
		link := createProjectLink(t, client, adminToken, map[string]any{
			"projectId":   testProjectID,
			"title":       "Temporary",
			"description": "To be cleared",
			"url":         "https://example.com/tmp",
			"imageUrl":    "https://cdn.example.com/tmp.png",
		})

		resp := client.WithAuth(adminToken).MustExecute(t, updateProjectLinkMutation, map[string]any{
			"id":    link.ID,
			"input": map[string]any{"description": "", "imageUrl": ""},
		})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())

		var updated struct {
			UpdateProjectLink projectLinkNode
		}
		require.NoError(t, resp.UnmarshalData(&updated))
		assert.Nil(t, updated.UpdateProjectLink.Description)
		assert.Nil(t, updated.UpdateProjectLink.Image)
		assert.Equal(t, "Temporary", updated.UpdateProjectLink.Title, "an omitted field keeps its value")

		resp = client.WithAuth(adminToken).MustExecute(t, deleteProjectLinkMutation, map[string]any{"id": link.ID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
	})

	t.Run("reorder rewrites sort order", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var before struct {
			Project struct{ Links []projectLinkNode }
		}
		require.NoError(t, resp.UnmarshalData(&before))
		require.Len(t, before.Project.Links, 2)

		reversed := []string{before.Project.Links[1].ID, before.Project.Links[0].ID}
		resp = client.WithAuth(adminToken).MustExecute(t, reorderProjectLinksMuation, map[string]any{
			"projectId": testProjectID,
			"linkIds":   reversed,
		})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())

		resp = client.WithAuth(adminToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var after struct {
			Project struct{ Links []projectLinkNode }
		}
		require.NoError(t, resp.UnmarshalData(&after))
		require.Len(t, after.Project.Links, 2)
		assert.Equal(t, reversed[0], after.Project.Links[0].ID)
		assert.Equal(t, reversed[1], after.Project.Links[1].ID)
		assert.Equal(t, 0, after.Project.Links[0].SortOrder)
		assert.Equal(t, 1, after.Project.Links[1].SortOrder)
	})

	t.Run("reorder rejects a partial list and changes nothing", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var before struct {
			Project struct{ Links []projectLinkNode }
		}
		require.NoError(t, resp.UnmarshalData(&before))
		require.Len(t, before.Project.Links, 2)

		for name, ids := range map[string][]string{
			"partial":   {before.Project.Links[1].ID},
			"duplicate": {before.Project.Links[1].ID, before.Project.Links[1].ID},
		} {
			resp = client.WithAuth(adminToken).MustExecute(t, reorderProjectLinksMuation, map[string]any{
				"projectId": testProjectID,
				"linkIds":   ids,
			})
			assert.True(t, resp.HasErrors(), name)
		}

		resp = client.WithAuth(adminToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var after struct {
			Project struct{ Links []projectLinkNode }
		}
		require.NoError(t, resp.UnmarshalData(&after))
		assert.Equal(t, before.Project.Links, after.Project.Links)
	})

	t.Run("delete removes the link", func(t *testing.T) {
		link := createProjectLink(t, client, adminToken, map[string]any{
			"projectId": testProjectID,
			"title":     "Doomed",
			"url":       "https://example.com/doomed",
		})

		resp := client.WithAuth(adminToken).MustExecute(t, deleteProjectLinkMutation, map[string]any{"id": link.ID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())

		resp = client.WithAuth(adminToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var data struct {
			Project struct{ Links []projectLinkNode }
		}
		require.NoError(t, resp.UnmarshalData(&data))
		for _, l := range data.Project.Links {
			assert.NotEqual(t, link.ID, l.ID, "the deleted link must be gone")
		}
	})

	t.Run("a plain user cannot mutate links", func(t *testing.T) {
		resp := client.WithAuth(adminToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var data struct {
			Project struct{ Links []projectLinkNode }
		}
		require.NoError(t, resp.UnmarshalData(&data))
		require.NotEmpty(t, data.Project.Links)
		existingID := data.Project.Links[0].ID

		for name, call := range map[string]struct {
			query     string
			variables map[string]any
		}{
			"create": {createProjectLinkMutation, map[string]any{"input": map[string]any{
				"projectId": testProjectID, "title": "Nope", "url": "https://example.com",
			}}},
			"update": {updateProjectLinkMutation, map[string]any{
				"id": existingID, "input": map[string]any{"title": "Nope"},
			}},
			"delete":  {deleteProjectLinkMutation, map[string]any{"id": existingID}},
			"reorder": {reorderProjectLinksMuation, map[string]any{"projectId": testProjectID, "linkIds": []string{existingID}}},
		} {
			t.Run(name, func(t *testing.T) {
				resp := client.WithAuth(userToken).MustExecute(t, call.query, call.variables)
				assert.True(t, resp.HasErrors(), "a plain user must not be allowed to %s a link", name)
			})
		}
	})

	t.Run("links are readable by a plain user", func(t *testing.T) {
		resp := client.WithAuth(userToken).MustExecute(t, projectLinksQuery, map[string]any{"id": testProjectID})
		require.False(t, resp.HasErrors(), resp.ErrorMessage())
		var data struct {
			Project struct{ Links []projectLinkNode }
		}
		require.NoError(t, resp.UnmarshalData(&data))
		assert.NotEmpty(t, data.Project.Links)
	})
}
