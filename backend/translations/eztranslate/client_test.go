package eztranslate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAPI is an httptest server that answers the token endpoint and delegates
// API calls to handler.
type fakeAPI struct {
	server       *httptest.Server
	tokenCalls   atomic.Int32
	tokenCounter atomic.Int32
}

func newFakeAPI(t *testing.T, handler http.HandlerFunc) *fakeAPI {
	t.Helper()
	f := &fakeAPI{}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/token" {
			f.tokenCalls.Add(1)
			require.NoError(t, r.ParseForm())
			assert.Equal(t, "client_credentials", r.PostForm.Get("grant_type"))
			assert.Equal(t, "cid", r.PostForm.Get("client_id"))
			assert.Equal(t, "csecret", r.PostForm.Get("client_secret"))
			n := f.tokenCounter.Add(1)
			writeJSON(w, http.StatusOK, map[string]any{
				"token_type":   "Bearer",
				"expires_in":   86400,
				"access_token": "token-" + string(rune('0'+n)),
			})
			return
		}
		handler(w, r)
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAPI) client(projectID string) *Client {
	c := NewClient(Config{
		BaseURL:       f.server.URL + "/v1",
		TokenURL:      f.server.URL + "/oauth/token",
		ClientID:      "cid",
		ClientSecret:  "csecret",
		ProjectID:     projectID,
		WebhookSecret: testSecret(),
	})
	c.sleep = func(context.Context, time.Duration) error { return nil }
	return c
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeProblem(w http.ResponseWriter, status int, code string, extra map[string]any) {
	body := map[string]any{"type": "about:blank", "title": code, "status": status, "code": code}
	for k, v := range extra {
		body[k] = v
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func TestClient_TokenIsCachedAndRefreshedOn401(t *testing.T) {
	var calls atomic.Int32
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		// Second API call: the first token was revoked.
		if n == 2 {
			assert.Equal(t, "Bearer token-1", r.Header.Get("Authorization"))
			writeProblem(w, http.StatusUnauthorized, CodeUnauthenticated, nil)
			return
		}
		writeJSON(w, http.StatusOK, Project{ID: "prj_1", Name: "Wayfarer"})
	})
	c := api.client("prj_1")
	ctx := context.Background()

	_, err := c.GetProject(ctx, "prj_1")
	require.NoError(t, err)
	assert.EqualValues(t, 1, api.tokenCalls.Load(), "token fetched once")

	p, err := c.GetProject(ctx, "prj_1")
	require.NoError(t, err)
	assert.Equal(t, "prj_1", p.ID)
	assert.EqualValues(t, 2, api.tokenCalls.Load(), "token fetched again after 401")

	_, err = c.GetProject(ctx, "prj_1")
	require.NoError(t, err)
	assert.EqualValues(t, 2, api.tokenCalls.Load(), "new token reused")
}

func TestClient_TokenRefreshedAfterExpiry(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, Project{ID: "prj_1"})
	})
	c := api.client("prj_1")
	now := time.Unix(1_700_000_000, 0)
	c.now = func() time.Time { return now }

	_, err := c.GetProject(context.Background(), "prj_1")
	require.NoError(t, err)
	now = now.Add(25 * time.Hour)
	_, err = c.GetProject(context.Background(), "prj_1")
	require.NoError(t, err)
	assert.EqualValues(t, 2, api.tokenCalls.Load())
}

func TestClient_Persistent401ReturnsError(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusUnauthorized, CodeUnauthenticated, nil)
	})
	_, err := api.client("prj_1").GetProject(context.Background(), "prj_1")
	assert.True(t, IsAPIError(err, CodeUnauthenticated))
	assert.EqualValues(t, 2, api.tokenCalls.Load())
}

func TestClient_RetriesOnRateLimit(t *testing.T) {
	var calls atomic.Int32
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) <= 2 {
			w.Header().Set("Retry-After", "2")
			writeProblem(w, http.StatusTooManyRequests, "rate_limited", nil)
			return
		}
		writeJSON(w, http.StatusOK, Project{ID: "prj_1"})
	})
	c := api.client("prj_1")
	var slept []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }

	p, err := c.GetProject(context.Background(), "prj_1")
	require.NoError(t, err)
	assert.Equal(t, "prj_1", p.ID)
	assert.Equal(t, []time.Duration{2 * time.Second, 2 * time.Second}, slept)
}

func TestClient_GivesUpAfterRateLimitRetries(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusTooManyRequests, "rate_limited", nil)
	})
	_, err := api.client("prj_1").GetProject(context.Background(), "prj_1")
	assert.True(t, IsAPIError(err, "rate_limited"))
}

func TestClient_DecodesProblem(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusUnprocessableEntity, "validation_failed", map[string]any{
			"detail": "bad input",
			"errors": map[string][]string{"files": {"required"}},
		})
	})
	_, err := api.client("prj_1").GetProject(context.Background(), "prj_1")

	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusUnprocessableEntity, apiErr.Status)
	assert.Equal(t, "validation_failed", apiErr.Code)
	assert.Equal(t, "bad input", apiErr.Detail)
	assert.Equal(t, []string{"required"}, apiErr.Errors["files"])
}

func TestClient_NonProblemErrorBody(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("upstream down"))
	})
	_, err := api.client("prj_1").GetProject(context.Background(), "prj_1")

	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusBadGateway, apiErr.Status)
	assert.Equal(t, "upstream down", apiErr.Detail)
}

func TestClient_ListProjectsFollowsCursor(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/projects", r.URL.Path)
		assert.Equal(t, "Wayfarer", r.URL.Query().Get("q"))
		assert.Equal(t, "200", r.URL.Query().Get("limit"))
		switch r.URL.Query().Get("cursor") {
		case "":
			writeJSON(w, http.StatusOK, map[string]any{"data": []Project{{ID: "prj_1"}}, "next_cursor": "c2"})
		case "c2":
			writeJSON(w, http.StatusOK, map[string]any{"data": []Project{{ID: "prj_2"}}, "next_cursor": nil})
		default:
			t.Fatalf("unexpected cursor %q", r.URL.Query().Get("cursor"))
		}
	})
	projects, err := api.client("").ListProjects(context.Background(), "Wayfarer")
	require.NoError(t, err)
	require.Len(t, projects, 2)
	assert.Equal(t, "prj_1", projects[0].ID)
	assert.Equal(t, "prj_2", projects[1].ID)
}

func TestProject_CanUpload(t *testing.T) {
	s := func(v string) *string { return &v }
	assert.False(t, Project{}.CanUpload())
	assert.False(t, Project{IntegrationAccess: s("read")}.CanUpload())
	assert.True(t, Project{IntegrationAccess: s("upload")}.CanUpload())
	assert.True(t, Project{IntegrationAccess: s("owner")}.CanUpload())
}

func TestFileContentType(t *testing.T) {
	assert.Equal(t, "application/json", fileContentType("consents.json"))
	assert.Equal(t, "application/json", fileContentType("CONSENTS.JSON"))
	assert.Equal(t, "text/markdown; charset=utf-8", fileContentType("rules.md"))
	assert.Equal(t, "text/plain; charset=utf-8", fileContentType("notes.txt"))
	assert.Equal(t, "application/octet-stream", fileContentType("noext"))
}
