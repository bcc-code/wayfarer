package projectbundle

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"
)

// FormatVersion is the bundle layout version. Bump it on any change an older
// importer could misread.
const FormatVersion = 1

const (
	manifestFile = "manifest.json"
	dataFile     = "data.json"
	imagesDir    = "images/"
)

// Limits applied when reading a bundle, as a guard against zip bombs.
const (
	MaxDataBytes       = 256 << 20 // data.json, uncompressed
	MaxImageBytes      = 30 << 20  // one image, same as /api/upload
	MaxTotalImageBytes = 2 << 30   // all images, uncompressed
)

// ErrInvalidBundle wraps every problem with the bundle's contents.
var ErrInvalidBundle = errors.New("invalid project bundle")

// Row is one table row as produced by to_jsonb. Numbers stay json.Number so
// DECIMAL and BIGINT values round-trip exactly.
type Row map[string]any

// Manifest describes a bundle.
type Manifest struct {
	FormatVersion int       `json:"formatVersion"`
	SchemaVersion int64     `json:"schemaVersion"`
	ProjectID     string    `json:"projectId"`
	ProjectName   string    `json:"projectName"`
	ExportedAt    time.Time `json:"exportedAt"`
	SourceURL     string    `json:"sourceUrl,omitempty"`
	// Churches maps church ids referenced by leaderboard filters to their
	// Members external id, which is stable across instances.
	Churches map[string]int32 `json:"churches,omitempty"`
	Images   []ImageEntry     `json:"images"`
	Counts   map[string]int   `json:"counts"`
	Warnings []string         `json:"warnings,omitempty"`
}

// ImageEntry maps one URL used in the data to a file in the bundle. Several
// URLs may share a file.
type ImageEntry struct {
	URL      string  `json:"url"`
	File     string  `json:"file"`
	Filename string  `json:"filename"`
	MimeType string  `json:"mimeType"`
	Size     int     `json:"size"`
	Width    *int32  `json:"width,omitempty"`
	Height   *int32  `json:"height,omitempty"`
	Blurhash *string `json:"blurhash,omitempty"`
}

// Bundle is a decoded project bundle.
type Bundle struct {
	Manifest Manifest
	// Data maps table name to rows.
	Data map[string][]Row
	// Files maps a file path inside the bundle (images/...) to its bytes.
	Files map[string][]byte
}

// Write encodes b as a zip.
func (b *Bundle) Write(w io.Writer) error {
	zw := zip.NewWriter(w)

	writeJSON := func(name string, v any) error {
		f, err := zw.Create(name)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		return enc.Encode(v)
	}

	if err := writeJSON(manifestFile, b.Manifest); err != nil {
		return fmt.Errorf("failed to write manifest: %w", err)
	}
	if err := writeJSON(dataFile, b.Data); err != nil {
		return fmt.Errorf("failed to write data: %w", err)
	}
	for name, content := range b.Files {
		// Images are already compressed; storing them avoids wasted CPU.
		f, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return fmt.Errorf("failed to write %s: %w", name, err)
		}
		if _, err := f.Write(content); err != nil {
			return fmt.Errorf("failed to write %s: %w", name, err)
		}
	}
	return zw.Close()
}

// Read decodes a zip bundle.
func Read(r io.ReaderAt, size int64) (*Bundle, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("%w: not a zip file", ErrInvalidBundle)
	}

	b := &Bundle{Files: map[string][]byte{}}
	var haveManifest, haveData bool
	var totalImages int64

	for _, f := range zr.File {
		switch {
		case f.Name == manifestFile:
			raw, err := readZipFile(f, MaxDataBytes)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(raw, &b.Manifest); err != nil {
				return nil, fmt.Errorf("%w: manifest.json: %v", ErrInvalidBundle, err)
			}
			haveManifest = true
		case f.Name == dataFile:
			raw, err := readZipFile(f, MaxDataBytes)
			if err != nil {
				return nil, err
			}
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.UseNumber()
			if err := dec.Decode(&b.Data); err != nil {
				return nil, fmt.Errorf("%w: data.json: %v", ErrInvalidBundle, err)
			}
			haveData = true
		case strings.HasPrefix(f.Name, imagesDir) && !strings.HasSuffix(f.Name, "/"):
			if path.Clean(f.Name) != f.Name || strings.Contains(f.Name, "..") {
				return nil, fmt.Errorf("%w: bad file name %q", ErrInvalidBundle, f.Name)
			}
			raw, err := readZipFile(f, MaxImageBytes)
			if err != nil {
				return nil, err
			}
			totalImages += int64(len(raw))
			if totalImages > MaxTotalImageBytes {
				return nil, fmt.Errorf("%w: images exceed %d bytes", ErrInvalidBundle, int64(MaxTotalImageBytes))
			}
			b.Files[f.Name] = raw
		}
	}

	if !haveManifest || !haveData {
		return nil, fmt.Errorf("%w: manifest.json and data.json are required", ErrInvalidBundle)
	}
	return b, nil
}

func readZipFile(f *zip.File, limit int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidBundle, f.Name, limit)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInvalidBundle, f.Name, err)
	}
	defer func() { _ = rc.Close() }()
	// The header's size can lie; cap the actual read too.
	raw, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInvalidBundle, f.Name, err)
	}
	if int64(len(raw)) > limit {
		return nil, fmt.Errorf("%w: %s exceeds %d bytes", ErrInvalidBundle, f.Name, limit)
	}
	return raw, nil
}

// Validate checks the bundle is one this build can import, independent of
// the database.
func (b *Bundle) Validate() error {
	m := b.Manifest
	if m.FormatVersion != FormatVersion {
		return fmt.Errorf("%w: format version %d is not supported (expected %d)", ErrInvalidBundle, m.FormatVersion, FormatVersion)
	}
	if m.ProjectID == "" {
		return fmt.Errorf("%w: manifest has no project id", ErrInvalidBundle)
	}
	for name := range b.Data {
		if _, ok := TableByName(name); !ok {
			return fmt.Errorf("%w: unknown table %q", ErrInvalidBundle, name)
		}
	}
	projects := b.Data[TableProjects]
	if len(projects) != 1 {
		return fmt.Errorf("%w: expected exactly one project row, got %d", ErrInvalidBundle, len(projects))
	}
	if id, _ := projects[0]["id"].(string); id != m.ProjectID {
		return fmt.Errorf("%w: project row id %q does not match manifest %q", ErrInvalidBundle, id, m.ProjectID)
	}
	// Rows that name a project must name this one.
	for name, rows := range b.Data {
		for _, row := range rows {
			if pid, ok := row["project_id"]; ok && pid != nil && pid != m.ProjectID {
				return fmt.Errorf("%w: %s row belongs to project %v", ErrInvalidBundle, name, pid)
			}
		}
	}
	for _, img := range m.Images {
		if _, ok := b.Files[img.File]; !ok {
			return fmt.Errorf("%w: image file %q for %s is missing", ErrInvalidBundle, img.File, img.URL)
		}
	}
	return nil
}
