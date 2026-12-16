package projectbundle

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/services"
)

// ErrProjectNotFound is returned when exporting a project that does not exist.
var ErrProjectNotFound = errors.New("project not found")

// ImageFetcher downloads an image by URL.
type ImageFetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

// Exporter builds bundles.
type Exporter struct {
	Store   Store
	Fetcher ImageFetcher
	Now     func() time.Time
}

// NewExporter creates an Exporter.
func NewExporter(store Store, fetcher ImageFetcher) *Exporter {
	return &Exporter{Store: store, Fetcher: fetcher, Now: time.Now}
}

// ExportOptions control one export.
type ExportOptions struct {
	// SourceURL is recorded in the manifest for information only.
	SourceURL string
	// IncludeImages downloads copies of the images into the zip. They are
	// for archiving: the import keeps the original URLs and never reads them.
	IncludeImages bool
}

// Export reads the project's content into a bundle, with the metadata of
// every image it uses and, optionally, copies of the image files.
func (e *Exporter) Export(ctx context.Context, projectID string, opts ExportOptions) (*Bundle, error) {
	version, err := e.Store.SchemaVersion(ctx)
	if err != nil {
		return nil, err
	}

	b := &Bundle{
		Manifest: Manifest{
			FormatVersion:  FormatVersion,
			SchemaVersion:  version,
			ProjectID:      projectID,
			ExportedAt:     e.Now().UTC(),
			SourceURL:      opts.SourceURL,
			IncludesImages: opts.IncludeImages,
			Counts:         map[string]int{},
			Images:         []ImageEntry{},
		},
		Data:  map[string][]Row{},
		Files: map[string][]byte{},
	}

	for _, t := range Tables {
		rows, err := e.Store.ExportRows(ctx, t, projectID)
		if err != nil {
			return nil, err
		}
		b.Data[t.Name] = rows
		b.Manifest.Counts[t.Name] = len(rows)
	}

	projects := b.Data[TableProjects]
	if len(projects) == 0 {
		return nil, ErrProjectNotFound
	}
	b.Manifest.ProjectName, _ = projects[0]["name"].(string)

	// A webhook secret is a credential; it does not leave the instance.
	for _, row := range b.Data[TableWebhooks] {
		row["secret"] = nil
	}

	// Team and super team ids are runtime data the bundle leaves out.
	b.Manifest.Warnings = append(b.Manifest.Warnings, StripTeamFilters(b.Data[TableLeaderboardConfigs])...)
	b.Manifest.Warnings = append(b.Manifest.Warnings, PluginDataWarnings(b.Data[TableChallenges])...)

	churches, err := e.Store.ChurchExternalIDs(ctx, FilterChurchIDs(b.Data[TableLeaderboardConfigs]))
	if err != nil {
		return nil, err
	}
	if len(churches) > 0 {
		b.Manifest.Churches = churches
	}

	if err := e.collectImages(ctx, b, opts.IncludeImages); err != nil {
		return nil, err
	}
	return b, nil
}

// collectImages records the images the content uses: every image column
// value, plus URLs inside free text (HTML, markdown) that are files uploaded
// to this instance. Links to arbitrary websites are not images.
//
// Each entry carries the upload's metadata (dimensions, blurhash, name,
// type), which the import registers on the target. With includeFiles the
// files are downloaded into the zip as well; a failed download is a warning.
func (e *Exporter) collectImages(ctx context.Context, b *Bundle, includeFiles bool) error {
	candidates := map[string]bool{}
	var textRows []Row
	for _, t := range Tables {
		if t.Global {
			continue
		}
		rows := b.Data[t.Name]
		for _, u := range ImageColumnURLs(t, rows) {
			candidates[u] = true
		}
		textRows = append(textRows, rows...)
	}
	textURLs := URLsInText(textRows)

	lookup := append([]string{}, textURLs...)
	for u := range candidates {
		lookup = append(lookup, u)
	}
	uploads, err := e.Store.FileUploadsByURLs(ctx, lookup)
	if err != nil {
		return fmt.Errorf("failed to look up uploaded files: %w", err)
	}
	known := map[string]*sqlc.BundleGetFileUploadsByURLsRow{}
	for _, u := range uploads {
		known[u.PublicUrl] = u
	}
	for _, u := range textURLs {
		if _, ok := known[u]; ok {
			candidates[u] = true
		}
	}

	urls := make([]string, 0, len(candidates))
	for u := range candidates {
		urls = append(urls, u)
	}
	sort.Strings(urls)

	for _, u := range urls {
		entry := ImageEntry{URL: u}
		if up, ok := known[u]; ok {
			entry.Filename = up.Filename
			entry.MimeType = up.MimeType
			entry.Size = int(up.FileSize)
			entry.Width, entry.Height, entry.Blurhash = up.Width, up.Height, up.Blurhash
		}

		if includeFiles {
			if err := e.downloadImage(ctx, b, &entry); err != nil {
				slog.Warn("Project export: image not bundled", "url", u, "error", err)
				b.Manifest.Warnings = append(b.Manifest.Warnings, fmt.Sprintf("image not bundled: %s (%v)", u, err))
			}
		}

		// Without metadata or a file there is nothing to record.
		if entry.MimeType == "" && entry.File == "" {
			continue
		}
		b.Manifest.Images = append(b.Manifest.Images, entry)
	}
	return nil
}

// downloadImage fetches entry's URL into the bundle, stored once per content.
func (e *Exporter) downloadImage(ctx context.Context, b *Bundle, entry *ImageEntry) error {
	data, err := e.Fetcher.Fetch(ctx, entry.URL)
	if err != nil {
		return err
	}
	mimeType, ext, _, err := services.DetectUploadType(data, path.Base(entry.URL))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	file := imagesDir + hex.EncodeToString(sum[:]) + ext
	b.Files[file] = data

	entry.File = file
	if entry.MimeType == "" {
		entry.MimeType = mimeType
		entry.Size = len(data)
		entry.Filename = filenameFromURL(entry.URL, ext)
	}
	return nil
}

func filenameFromURL(u, ext string) string {
	base := path.Base(strings.SplitN(strings.SplitN(u, "?", 2)[0], "#", 2)[0])
	if base == "" || base == "." || base == "/" {
		return "image" + ext
	}
	return base
}

// HTTPFetcher downloads images over HTTP.
type HTTPFetcher struct {
	Client   *http.Client
	MaxBytes int64
}

// NewHTTPFetcher creates an HTTPFetcher with a timeout and the upload size cap.
func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{Client: &http.Client{Timeout: 60 * time.Second}, MaxBytes: MaxImageBytes}
}

// Fetch downloads url.
func (f *HTTPFetcher) Fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, f.MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > f.MaxBytes {
		return nil, fmt.Errorf("larger than %d bytes", f.MaxBytes)
	}
	return data, nil
}
