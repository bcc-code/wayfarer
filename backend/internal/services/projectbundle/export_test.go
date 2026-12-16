package projectbundle_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	pb "github.com/bcc-media/wayfarer/internal/services/projectbundle"
	"github.com/bcc-media/wayfarer/internal/services/projectbundle/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func exportStore(t *testing.T, data map[string][]pb.Row) *mocks.MockStore {
	store := mocks.NewMockStore(t)
	store.EXPECT().SchemaVersion(mock.Anything).Return(123, nil)
	store.EXPECT().ExportRows(mock.Anything, mock.Anything, projectID).RunAndReturn(
		func(_ context.Context, tbl pb.Table, _ string) ([]pb.Row, error) {
			rows := data[tbl.Name]
			if rows == nil {
				rows = []pb.Row{}
			}
			return rows, nil
		}).Maybe()
	return store
}

func TestExport_BuildsBundle(t *testing.T) {
	img := testPNG(t)
	data := map[string][]pb.Row{
		pb.TableProjects: {{"id": projectID, "name": "Camp", "logo_url": "https://cdn.example/logo.png", "banner_url": "https://cdn.example/logo-copy.png",
			"rules": `<img src="https://cdn.example/inline.png"> <a href="https://website.example/">site</a>`}},
		pb.TableWebhooks:           {{"id": "WH1", "project_id": projectID, "secret": "s3cret"}},
		pb.TableLeaderboardConfigs: {{"id": "LC1", "project_id": projectID, "filter": map[string]any{"churchId": "CH1", "teamId": "TM1"}}},
		pb.TableChallenges:         {{"id": "CL1", "project_id": projectID, "name": "Plugin", "plugin_data": map[string]any{"k": "v"}}},
		"achievements":             {{"id": "AC1", "project_id": projectID, "image_pending": "https://cdn.example/broken.png", "image_completed": ""}},
	}
	store := exportStore(t, data)
	store.EXPECT().ChurchExternalIDs(mock.Anything, []string{"CH1"}).Return(map[string]int32{"CH1": 5}, nil)
	w := int32(2)
	store.EXPECT().FileUploadsByURLs(mock.Anything, mock.Anything).Return([]*sqlc.GetFileUploadsByURLsRow{
		{PublicUrl: "https://cdn.example/inline.png", Width: &w},
		{PublicUrl: "https://cdn.example/logo.png"},
	}, nil)

	fetcher := mocks.NewMockImageFetcher(t)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/logo.png").Return(img, nil)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/logo-copy.png").Return(img, nil)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/inline.png").Return(img, nil)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/broken.png").Return(nil, errors.New("HTTP 404"))
	// https://website.example/ is not an uploaded file: never fetched.

	ex := pb.NewExporter(store, fetcher)
	ex.Now = func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }
	b, err := ex.Export(context.Background(), projectID, "https://src.example")
	require.NoError(t, err)

	m := b.Manifest
	assert.Equal(t, int64(123), m.SchemaVersion)
	assert.Equal(t, "Camp", m.ProjectName)
	assert.Equal(t, "https://src.example", m.SourceURL)
	assert.Equal(t, map[string]int32{"CH1": 5}, m.Churches)
	assert.Nil(t, b.Data[pb.TableWebhooks][0]["secret"], "webhook secrets must not be exported")

	require.Len(t, m.Images, 3)
	assert.Len(t, b.Files, 1, "identical images are stored once")
	for _, e := range m.Images {
		assert.True(t, strings.HasPrefix(e.File, "images/") && strings.HasSuffix(e.File, ".png"))
		assert.Equal(t, "image/png", e.MimeType)
	}
	assert.Equal(t, map[string]any{"churchId": "CH1"}, b.Data[pb.TableLeaderboardConfigs][0]["filter"], "team ids are not exported")
	require.Len(t, m.Warnings, 3)
	assert.Contains(t, m.Warnings[0], "teamId")
	assert.Contains(t, m.Warnings[1], "plugin_data")
	assert.Contains(t, m.Warnings[2], "broken.png")
	assert.NoError(t, b.Validate())
}

func TestExport_ProjectNotFound(t *testing.T) {
	store := exportStore(t, map[string][]pb.Row{})
	_, err := pb.NewExporter(store, mocks.NewMockImageFetcher(t)).Export(context.Background(), projectID, "")
	assert.ErrorIs(t, err, pb.ErrProjectNotFound)
}

func TestHTTPFetcher(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_, _ = w.Write([]byte("hello"))
		case "/big":
			_, _ = w.Write([]byte(strings.Repeat("x", 20)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	f := pb.NewHTTPFetcher()
	f.MaxBytes = 10

	got, err := f.Fetch(context.Background(), srv.URL+"/ok")
	require.NoError(t, err)
	assert.Equal(t, "hello", string(got))

	_, err = f.Fetch(context.Background(), srv.URL+"/big")
	assert.ErrorContains(t, err, "larger than")

	_, err = f.Fetch(context.Background(), srv.URL+"/missing")
	assert.ErrorContains(t, err, "HTTP 404")
}
