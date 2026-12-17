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

func exportData() map[string][]pb.Row {
	return map[string][]pb.Row{
		pb.TableProjects: {{"id": projectID, "name": "Camp", "logo_url": "https://cdn.example/logo.png", "banner_url": "https://cdn.example/logo-copy.png",
			"rules": `<img src="https://cdn.example/inline.png"> <a href="https://website.example/">site</a>`}},
		pb.TableWebhooks:           {{"id": "WH1", "project_id": projectID, "secret": "s3cret"}},
		pb.TableLeaderboardConfigs: {{"id": "LC1", "project_id": projectID, "filter": map[string]any{"churchId": "CH1", "teamId": "TM1"}}},
		pb.TableChallenges:         {{"id": "CL1", "project_id": projectID, "name": "Plugin", "plugin_data": map[string]any{"k": "v"}}},
		"achievements":             {{"id": "AC1", "project_id": projectID, "image_pending": "https://cdn.example/broken.png", "image_completed": ""}},
	}
}

func exportUploads(store *mocks.MockStore) {
	w, bh := int32(2), "LKO2?U%2Tw=w]~RBVZRi};RPxuwH"
	store.EXPECT().FileUploadsByURLs(mock.Anything, mock.Anything).Return([]*sqlc.BundleGetFileUploadsByURLsRow{
		{PublicUrl: "https://cdn.example/inline.png", Filename: "inline.png", MimeType: "image/png", FileSize: 70, Width: &w, Blurhash: &bh},
		{PublicUrl: "https://cdn.example/logo.png", Filename: "logo.png", MimeType: "image/png", FileSize: 70},
	}, nil)
}

func TestExport_WithoutImages(t *testing.T) {
	store := exportStore(t, exportData())
	store.EXPECT().ChurchExternalIDs(mock.Anything, []string{"CH1"}).Return(map[string]int32{"CH1": 5}, nil)
	exportUploads(store)

	ex := pb.NewExporter(store, mocks.NewMockImageFetcher(t)) // nothing is downloaded
	ex.Now = func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }
	b, err := ex.Export(context.Background(), projectID, pb.ExportOptions{SourceURL: "https://src.example"})
	require.NoError(t, err)

	m := b.Manifest
	assert.False(t, m.IncludesImages)
	assert.Equal(t, int64(123), m.SchemaVersion)
	assert.Equal(t, "Camp", m.ProjectName)
	assert.Equal(t, "https://src.example", m.SourceURL)
	assert.Equal(t, map[string]int32{"CH1": 5}, m.Churches)
	assert.Nil(t, b.Data[pb.TableWebhooks][0]["secret"], "webhook secrets must not be exported")
	assert.Equal(t, map[string]any{"churchId": "CH1"}, b.Data[pb.TableLeaderboardConfigs][0]["filter"], "team ids are not exported")
	assert.Empty(t, b.Files)

	// Only uploads this instance knows carry metadata; the website link and
	// URLs without an upload row are not listed.
	require.Len(t, m.Images, 2)
	assert.Equal(t, "https://cdn.example/inline.png", m.Images[0].URL)
	assert.Equal(t, "inline.png", m.Images[0].Filename)
	assert.NotNil(t, m.Images[0].Blurhash)
	assert.Empty(t, m.Images[0].File)
	assert.Equal(t, "https://cdn.example/logo.png", m.Images[1].URL)

	require.Len(t, m.Warnings, 2)
	assert.Contains(t, m.Warnings[0], "teamId")
	assert.Contains(t, m.Warnings[1], "plugin_data")
	assert.NoError(t, b.Validate())
}

func TestExport_WithImages(t *testing.T) {
	img := testPNG(t)
	store := exportStore(t, exportData())
	store.EXPECT().ChurchExternalIDs(mock.Anything, mock.Anything).Return(map[string]int32{}, nil)
	exportUploads(store)

	fetcher := mocks.NewMockImageFetcher(t)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/logo.png").Return(img, nil)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/logo-copy.png").Return(img, nil)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/inline.png").Return(img, nil)
	fetcher.EXPECT().Fetch(mock.Anything, "https://cdn.example/broken.png").Return(nil, errors.New("HTTP 404"))
	// https://website.example/ is not an uploaded file: never fetched.

	b, err := pb.NewExporter(store, fetcher).Export(context.Background(), projectID, pb.ExportOptions{IncludeImages: true})
	require.NoError(t, err)

	m := b.Manifest
	assert.True(t, m.IncludesImages)
	require.Len(t, m.Images, 3, "the broken image has neither metadata nor a file")
	assert.Len(t, b.Files, 1, "identical images are stored once")
	for _, e := range m.Images {
		assert.True(t, strings.HasPrefix(e.File, "images/") && strings.HasSuffix(e.File, ".png"), e.URL)
		assert.Equal(t, "image/png", e.MimeType)
	}
	assert.Equal(t, "logo-copy.png", m.Images[1].Filename, "a URL without an upload row is named from the URL")
	assert.Contains(t, m.Warnings[len(m.Warnings)-1], "broken.png")
}

func TestExport_ProjectNotFound(t *testing.T) {
	store := exportStore(t, map[string][]pb.Row{})
	_, err := pb.NewExporter(store, mocks.NewMockImageFetcher(t)).Export(context.Background(), projectID, pb.ExportOptions{})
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
