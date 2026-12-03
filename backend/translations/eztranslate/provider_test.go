package eztranslate

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/common"
	"github.com/bcc-media/wayfarer/translations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testData = []common.TranslationData{
	{ID: "CL01", Language: "no", Value: json.RawMessage(`{"name":"Utfordring"}`)},
	{ID: "CL02", Language: "no", Value: json.RawMessage(`{"name":"Annen"}`)},
}

type uploadCapture struct {
	called       bool
	filename     string
	contentType  string
	pretranslate []string
	content      map[string]json.RawMessage
	externalIDs  []string
	targetLangs  []string
	titles       []string
}

func captureMultipart(t *testing.T, r *http.Request, fileField string, c *uploadCapture) {
	t.Helper()
	require.NoError(t, r.ParseMultipartForm(1<<20))
	files := r.MultipartForm.File[fileField]
	require.Len(t, files, 1)
	f, err := files[0].Open()
	require.NoError(t, err)
	defer f.Close()
	raw, err := io.ReadAll(f)
	require.NoError(t, err)

	c.called = true
	c.filename = files[0].Filename
	c.contentType = files[0].Header.Get("Content-Type")
	c.pretranslate = r.MultipartForm.Value["pretranslate"]
	require.NoError(t, json.Unmarshal(raw, &c.content))
	c.externalIDs = r.MultipartForm.Value["external_ids"]
	c.targetLangs = r.MultipartForm.Value["target_langs"]
	c.titles = r.MultipartForm.Value["titles"]
}

func TestProvider_SendCreatesDocument(t *testing.T) {
	var upload uploadCapture
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/projects/prj_1/documents":
			assert.Equal(t, "wayfarer:challenges", r.URL.Query().Get("external_id"))
			writeJSON(w, http.StatusOK, map[string]any{"data": []Document{}, "next_cursor": nil})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/projects/prj_1/documents":
			captureMultipart(t, r, "files[]", &upload)
			writeJSON(w, http.StatusCreated, map[string]any{"data": []Document{{ID: "doc_1", Version: 1}}})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"en", "de"})

	require.NoError(t, p.SendToTranslation(context.Background(), "challenges", testData))

	require.True(t, upload.called)
	assert.Equal(t, "challenges.json", upload.filename)
	assert.Equal(t, []string{"wayfarer:challenges"}, upload.externalIDs)
	assert.Equal(t, []string{"en", "de"}, upload.targetLangs)
	assert.Equal(t, []string{"challenges.json"}, upload.titles)
	assert.Equal(t, "application/json", upload.contentType)
	assert.Equal(t, []string{"true"}, upload.pretranslate)
	assert.JSONEq(t, `{"name":"Utfordring"}`, string(upload.content["CL01"]))
	assert.JSONEq(t, `{"name":"Annen"}`, string(upload.content["CL02"]))
}

func TestProvider_SendReplacesExistingDocument(t *testing.T) {
	var replace uploadCapture
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/projects/prj_1/documents":
			ext := "wayfarer:challenges"
			writeJSON(w, http.StatusOK, map[string]any{"data": []Document{{ID: "doc_1", ExternalID: &ext}}, "next_cursor": nil})
		case r.Method == http.MethodPut && r.URL.Path == "/v1/documents/doc_1/file":
			captureMultipart(t, r, "file", &replace)
			writeJSON(w, http.StatusOK, Document{ID: "doc_1", Version: 2})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"en"})

	require.NoError(t, p.SendToTranslation(context.Background(), "challenges", testData))
	require.True(t, replace.called)
	assert.Equal(t, "challenges.json", replace.filename)
	assert.Equal(t, "application/json", replace.contentType)
	assert.Equal(t, []string{"true"}, replace.pretranslate)
	assert.Len(t, replace.content, 2)
}

func TestProvider_SendRenamesDocumentWithoutExtension(t *testing.T) {
	tests := []struct {
		name        string
		title       *string
		expectPatch bool
	}{
		{"old title without extension", strPtr("challenges"), true},
		{"title already has extension", strPtr("challenges.json"), false},
		{"no title", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var patched map[string]string
			api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodGet:
					ext := "wayfarer:challenges"
					writeJSON(w, http.StatusOK, map[string]any{"data": []Document{{ID: "doc_1", ExternalID: &ext, Title: tt.title}}, "next_cursor": nil})
				case r.Method == http.MethodPut:
					writeJSON(w, http.StatusOK, Document{ID: "doc_1", Version: 2})
				case r.Method == http.MethodPatch && r.URL.Path == "/v1/documents/doc_1":
					require.NoError(t, json.NewDecoder(r.Body).Decode(&patched))
					writeJSON(w, http.StatusOK, Document{ID: "doc_1"})
				default:
					t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
				}
			})
			p := NewProvider(api.client("prj_1"), nil, []string{"en"})

			require.NoError(t, p.SendToTranslation(context.Background(), "challenges", testData))
			if tt.expectPatch {
				assert.Equal(t, map[string]string{"title": "challenges.json"}, patched)
			} else {
				assert.Nil(t, patched)
			}
		})
	}
}

func TestProvider_SendRenameFailureIsNotFatal(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ext := "wayfarer:challenges"
			writeJSON(w, http.StatusOK, map[string]any{"data": []Document{{ID: "doc_1", ExternalID: &ext, Title: strPtr("challenges")}}, "next_cursor": nil})
		case http.MethodPut:
			writeJSON(w, http.StatusOK, Document{ID: "doc_1", Version: 2})
		case http.MethodPatch:
			writeProblem(w, http.StatusForbidden, "insufficient_access", nil)
		}
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"en"})
	assert.NoError(t, p.SendToTranslation(context.Background(), "challenges", testData))
}

func TestProvider_SendResolvesUploadRace(t *testing.T) {
	replaced := false
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"data": []Document{}, "next_cursor": nil})
		case r.Method == http.MethodPost:
			writeProblem(w, http.StatusConflict, CodeExternalIDTaken, map[string]any{"document_id": "doc_9"})
		case r.Method == http.MethodPut && r.URL.Path == "/v1/documents/doc_9/file":
			replaced = true
			writeJSON(w, http.StatusOK, Document{ID: "doc_9", Version: 2})
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"en"})

	require.NoError(t, p.SendToTranslation(context.Background(), "challenges", testData))
	assert.True(t, replaced)
}

func TestProvider_SendTranslationInProgress(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ext := "wayfarer:challenges"
			writeJSON(w, http.StatusOK, map[string]any{"data": []Document{{ID: "doc_1", ExternalID: &ext}}, "next_cursor": nil})
		case http.MethodPut:
			writeProblem(w, http.StatusConflict, CodeTranslationInProgress, nil)
		}
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"en"})

	err := p.SendToTranslation(context.Background(), "challenges", testData)
	assert.True(t, IsAPIError(err, CodeTranslationInProgress))
}

func TestProvider_SendWithoutProject(t *testing.T) {
	p := NewProvider(NewClient(Config{}), nil, []string{"en"})
	assert.Error(t, p.SendToTranslation(context.Background(), "challenges", testData))
}

func jobCompletedBody(t *testing.T, projectID string, externalID *string, lang string) []byte {
	t.Helper()
	return jobEventBody(t, projectID, externalID, lang, JobStatusCompleted)
}

func jobEventBody(t *testing.T, projectID string, externalID *string, lang, jobStatus string) []byte {
	t.Helper()
	ev := map[string]any{
		"id":         "evt_1",
		"type":       EventJobCompleted,
		"created_at": "2026-12-01T10:00:00Z",
		"data": map[string]any{
			"job":      map[string]any{"id": "job_1", "source_lang": "no", "target_lang": lang, "status": jobStatus, "completion": 1},
			"document": map[string]any{"id": "doc_1", "external_id": externalID, "version": 3},
			"project":  map[string]any{"id": projectID, "name": "Wayfarer"},
			"files":    map[string]any{"target": "https://api.example/x", "source": "https://api.example/y"},
		},
	}
	b, err := json.Marshal(ev)
	require.NoError(t, err)
	return b
}

func signedRequest(t *testing.T, body []byte, now time.Time) *http.Request {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/api/translations/eztranslate/webhook", nil)
	r.Header = signedHeaders(testSecretKey, "evt_1", now, body)
	return r
}

func TestProvider_ProcessWebhookJobCompleted(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/v1/documents/doc_1/translations/de", r.URL.Path)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Job-Status", "completed")
		_, _ = w.Write([]byte(`{"CL01":{"name":"Herausforderung"},"CL02":{"name":"Andere"}}`))
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"de"})
	p.now = func() time.Time { return now }

	ext := "wayfarer:challenges"
	body := jobCompletedBody(t, "prj_1", &ext, "de")
	collection, data, err := p.ProcessWebhook(context.Background(), signedRequest(t, body, now), body)
	require.NoError(t, err)
	require.NotNil(t, collection)
	assert.Equal(t, translations.CollectionChallenges, *collection)

	sort.Slice(data, func(i, j int) bool { return data[i].ID < data[j].ID })
	require.Len(t, data, 2)
	assert.Equal(t, "CL01", data[0].ID)
	assert.Equal(t, "de", data[0].Language)
	assert.JSONEq(t, `{"name":"Herausforderung"}`, string(data[0].Value))
	assert.Equal(t, "CL02", data[1].ID)
}

func TestProvider_ProcessWebhookIgnored(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("no API call expected, got %s %s", r.Method, r.URL.Path)
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"de"})
	p.now = func() time.Time { return now }

	ours := "wayfarer:challenges"
	otherEnv := "wayfarer-staging:challenges"
	unknown := "wayfarer:unknown"

	cases := map[string][]byte{
		"other project":         jobCompletedBody(t, "prj_other", &ours, "de"),
		"other env prefix":      jobCompletedBody(t, "prj_1", &otherEnv, "de"),
		"unknown collection":    jobCompletedBody(t, "prj_1", &unknown, "de"),
		"no external id":        jobCompletedBody(t, "prj_1", nil, "de"),
		"webhook.test":          []byte(`{"id":"evt_1","type":"webhook.test","created_at":"2026-12-01T10:00:00Z","data":{}}`),
		"job.translated (skip)": []byte(`{"id":"evt_1","type":"job.translated","created_at":"2026-12-01T10:00:00Z","data":{}}`),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			collection, data, err := p.ProcessWebhook(context.Background(), signedRequest(t, body, now), body)
			require.NoError(t, err)
			assert.Nil(t, collection)
			assert.Nil(t, data)
		})
	}
}

func TestProvider_ProcessWebhookRejectsBadSignature(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	p := NewProvider(NewClient(Config{ProjectID: "prj_1", WebhookSecret: testSecret()}), nil, nil)
	p.now = func() time.Time { return now }

	ext := "wayfarer:challenges"
	body := jobCompletedBody(t, "prj_1", &ext, "de")
	r := signedRequest(t, body, now)
	tampered := append([]byte{}, body...)
	tampered[len(tampered)-2] = ' '

	_, _, err := p.ProcessWebhook(context.Background(), r, tampered)
	assert.ErrorIs(t, err, translations.ErrInvalidSignature)
}

func TestProvider_ProcessWebhookWithoutSecret(t *testing.T) {
	p := NewProvider(NewClient(Config{ProjectID: "prj_1"}), nil, nil)
	_, _, err := p.ProcessWebhook(context.Background(), httptest.NewRequest(http.MethodPost, "/", nil), []byte(`{}`))
	assert.ErrorIs(t, err, translations.ErrInvalidSignature)
}

func TestProvider_ProcessWebhookDownloadFails(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusConflict, CodeTranslationInProgress, nil)
	})
	p := NewProvider(api.client("prj_1"), nil, []string{"de"})
	p.now = func() time.Time { return now }

	ext := "wayfarer:challenges"
	body := jobCompletedBody(t, "prj_1", &ext, "de")
	collection, _, err := p.ProcessWebhook(context.Background(), signedRequest(t, body, now), body)
	assert.True(t, IsAPIError(err, CodeTranslationInProgress))
	assert.NotNil(t, collection)
}

func TestProvider_CustomExternalIDPrefix(t *testing.T) {
	p := NewProvider(NewClient(Config{ExternalIDPrefix: "wf-staging"}), nil, nil)
	assert.Equal(t, "wf-staging:quizzes", p.externalID("quizzes"))
	assert.Equal(t, &translations.CollectionQuizzes, p.collectionFromExternalID("wf-staging:quizzes"))
	assert.Nil(t, p.collectionFromExternalID("wayfarer:quizzes"))
}

func TestProvider_ProcessWebhookOnlyImportsCompletedJobs(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	ext := "wayfarer:challenges"
	translated := []byte(`{"CL01":{"name":"Herausforderung"}}`)

	tests := []struct {
		name           string
		payloadStatus  string
		downloadStatus string // X-Job-Status; "" = header absent
		expectDownload bool
		expectImport   bool
	}{
		{"completed in payload and download", JobStatusCompleted, JobStatusCompleted, true, true},
		{"completed, download without status header", JobStatusCompleted, "", true, true},
		{"payload without status, download completed", "", JobStatusCompleted, true, true},
		{"payload not completed", "in_progress", JobStatusCompleted, false, false},
		{"reopened since the event was sent", JobStatusCompleted, "in_progress", true, false},
		{"cancelled since the event was sent", JobStatusCompleted, "cancelled", true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			downloaded := false
			api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, "/v1/documents/doc_1/translations/de", r.URL.Path)
				downloaded = true
				if tt.downloadStatus != "" {
					w.Header().Set("X-Job-Status", tt.downloadStatus)
				}
				_, _ = w.Write(translated)
			})
			p := NewProvider(api.client("prj_1"), nil, []string{"de"})
			p.now = func() time.Time { return now }

			body := jobEventBody(t, "prj_1", &ext, "de", tt.payloadStatus)
			collection, data, err := p.ProcessWebhook(context.Background(), signedRequest(t, body, now), body)
			require.NoError(t, err)
			assert.Equal(t, tt.expectDownload, downloaded)
			if tt.expectImport {
				require.NotNil(t, collection)
				assert.Len(t, data, 1)
			} else {
				assert.Nil(t, collection)
				assert.Nil(t, data)
			}
		})
	}
}
