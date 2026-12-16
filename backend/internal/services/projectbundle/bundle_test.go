package projectbundle

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testProjectID = "PR01ARZ3NDEKTSV4RRFFQ69G5FAV"

func pngBytes(t *testing.T, w int) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, 2))))
	return buf.Bytes()
}

func validBundle(t *testing.T) *Bundle {
	t.Helper()
	img := pngBytes(t, 3)
	return &Bundle{
		Manifest: Manifest{
			FormatVersion: FormatVersion,
			SchemaVersion: 123,
			ProjectID:     testProjectID,
			ProjectName:   "Camp",
			ExportedAt:    time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
			Images:        []ImageEntry{{URL: "https://cdn.example/a.png", File: "images/abc.png", Filename: "a.png", MimeType: "image/png", Size: len(img)}},
			Counts:        map[string]int{TableProjects: 1},
		},
		Data: map[string][]Row{
			TableProjects: {{"id": testProjectID, "name": "Camp", "rounding": json.Number("2"), "logo_url": "https://cdn.example/a.png"}},
			"events":      {{"id": "EV1", "project_id": testProjectID, "name": "Day 1"}},
		},
		Files: map[string][]byte{"images/abc.png": img},
	}
}

func TestBundleRoundTrip(t *testing.T) {
	b := validBundle(t)
	var buf bytes.Buffer
	require.NoError(t, b.Write(&buf))

	got, err := Read(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	require.NoError(t, got.Validate())

	assert.Equal(t, b.Manifest.ProjectID, got.Manifest.ProjectID)
	assert.Equal(t, b.Manifest.ExportedAt, got.Manifest.ExportedAt)
	assert.Equal(t, b.Manifest.Images, got.Manifest.Images)
	assert.Equal(t, b.Files, got.Files)
	assert.Equal(t, json.Number("2"), got.Data[TableProjects][0]["rounding"], "numbers must stay exact")
	assert.Equal(t, "Day 1", got.Data["events"][0]["name"])
}

func TestRead_RejectsNonZip(t *testing.T) {
	_, err := Read(bytes.NewReader([]byte("nope")), 4)
	assert.ErrorIs(t, err, ErrInvalidBundle)
}

func zipOf(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		f, err := zw.Create(name)
		require.NoError(t, err)
		_, err = f.Write(content)
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestRead_RequiresManifestAndData(t *testing.T) {
	raw := zipOf(t, map[string][]byte{"manifest.json": []byte(`{}`)})
	_, err := Read(bytes.NewReader(raw), int64(len(raw)))
	assert.ErrorIs(t, err, ErrInvalidBundle)
}

func TestRead_RejectsOversizedImage(t *testing.T) {
	raw := zipOf(t, map[string][]byte{
		"manifest.json":  []byte(`{}`),
		"data.json":      []byte(`{}`),
		"images/big.png": make([]byte, MaxImageBytes+1),
	})
	_, err := Read(bytes.NewReader(raw), int64(len(raw)))
	assert.ErrorIs(t, err, ErrInvalidBundle)
}

func TestRead_RejectsTraversalNames(t *testing.T) {
	raw := zipOf(t, map[string][]byte{
		"manifest.json":         []byte(`{}`),
		"data.json":             []byte(`{}`),
		"images/../../evil.png": []byte("x"),
	})
	_, err := Read(bytes.NewReader(raw), int64(len(raw)))
	assert.ErrorIs(t, err, ErrInvalidBundle)
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(b *Bundle)
	}{
		{"format version", func(b *Bundle) { b.Manifest.FormatVersion = 99 }},
		{"no project id", func(b *Bundle) { b.Manifest.ProjectID = "" }},
		{"unknown table", func(b *Bundle) { b.Data["users"] = []Row{{"id": "US1"}} }},
		{"no project row", func(b *Bundle) { b.Data[TableProjects] = nil }},
		{"project id mismatch", func(b *Bundle) { b.Data[TableProjects][0]["id"] = "PR_OTHER" }},
		{"row of another project", func(b *Bundle) { b.Data["events"][0]["project_id"] = "PR_OTHER" }},
		{"missing image file", func(b *Bundle) { b.Files = map[string][]byte{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := validBundle(t)
			tt.mutate(b)
			assert.ErrorIs(t, b.Validate(), ErrInvalidBundle)
		})
	}
	assert.NoError(t, validBundle(t).Validate())
}

func TestTablesRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, tbl := range Tables {
		assert.False(t, seen[tbl.Name], "duplicate table %s", tbl.Name)
		seen[tbl.Name] = true
		assert.NotEmpty(t, tbl.Scope, tbl.Name)
	}
	for _, name := range RuntimeTables {
		assert.False(t, seen[name], "%s is both content and runtime", name)
	}
	_, ok := TableByName("nope")
	assert.False(t, ok)
}
