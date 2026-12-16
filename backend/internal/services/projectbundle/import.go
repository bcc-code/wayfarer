package projectbundle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
)

// EnvironmentProduction is the ENVIRONMENT value the importer refuses to run in.
const EnvironmentProduction = "production"

// IsProduction reports whether environment names production. It is lenient
// about spelling ("Production", " prod ") so a variation cannot switch the
// guard off.
func IsProduction(environment string) bool {
	switch strings.ToLower(strings.TrimSpace(environment)) {
	case EnvironmentProduction, "prod":
		return true
	}
	return false
}

var (
	// ErrProductionRefused is returned for any import on production.
	ErrProductionRefused = errors.New("project import is disabled in production")
	// ErrSchemaMismatch is returned when the bundle was exported from a
	// database at another migration version.
	ErrSchemaMismatch = errors.New("schema version mismatch")
	// ErrConflict is returned when the bundle's rows collide with data
	// outside the project on this instance.
	ErrConflict = errors.New("bundle conflicts with existing data")
)

// FileStore stores an uploaded file, as /api/upload does.
type FileStore interface {
	StoreFile(ctx context.Context, data []byte, filename, uploadedBy string) (*sqlc.FileUpload, error)
}

// Importer replaces a project with a bundle's contents.
type Importer struct {
	Store       Store
	Files       FileStore // nil: images keep their original URLs
	Environment string
}

// NewImporter creates an Importer. files may be nil when object storage is
// not configured.
func NewImporter(store Store, files FileStore, environment string) *Importer {
	return &Importer{Store: store, Files: files, Environment: environment}
}

// ImportOptions control one import.
type ImportOptions struct {
	// UserID is the importing superadmin, recorded as the uploader of images.
	UserID string
	// DryRun runs every check and the whole transaction, then rolls back.
	// Images are not uploaded.
	DryRun bool
}

// ImportResult summarises an import.
type ImportResult struct {
	ProjectID       string         `json:"projectId"`
	ProjectName     string         `json:"projectName"`
	DryRun          bool           `json:"dryRun"`
	ReplacedProject bool           `json:"replacedProject"`
	Counts          map[string]int `json:"counts"`
	Images          int            `json:"images"`
	ReusedContent   int            `json:"reusedExternalContent"`
	Warnings        []string       `json:"warnings"`
}

// Import replaces the bundle's project on this instance: it deletes the
// project if it exists, with everything about it (users' progress, scores,
// teams), and inserts the bundle's content in one transaction.
func (im *Importer) Import(ctx context.Context, b *Bundle, opts ImportOptions) (*ImportResult, error) {
	if IsProduction(im.Environment) {
		return nil, ErrProductionRefused
	}
	if err := b.Validate(); err != nil {
		return nil, err
	}
	version, err := im.Store.SchemaVersion(ctx)
	if err != nil {
		return nil, err
	}
	if version != b.Manifest.SchemaVersion {
		return nil, fmt.Errorf("%w: bundle is at migration %d, this instance at %d", ErrSchemaMismatch, b.Manifest.SchemaVersion, version)
	}

	projectID := b.Manifest.ProjectID
	result := &ImportResult{
		ProjectID:   projectID,
		ProjectName: b.Manifest.ProjectName,
		DryRun:      opts.DryRun,
		Counts:      map[string]int{},
		Warnings:    append([]string{}, b.Manifest.Warnings...),
	}

	// Rows are modified below; work on the bundle's own maps is fine as the
	// bundle is used once.
	data := b.Data

	for _, row := range data[TableWebhooks] {
		row["secret"] = nil
		row["active"] = false
	}
	if len(data[TableWebhooks]) > 0 {
		result.Warnings = append(result.Warnings, fmt.Sprintf("%d webhook(s) imported inactive and without secret", len(data[TableWebhooks])))
	}

	urlMap, warnings, err := im.storeImages(ctx, b, opts)
	if err != nil {
		return nil, err
	}
	result.Warnings = append(result.Warnings, warnings...)
	result.Images = len(urlMap)
	for _, t := range Tables {
		if !t.Global {
			RewriteURLs(data[t.Name], urlMap)
		}
	}

	err = im.Store.InTx(ctx, !opts.DryRun, func(tx TxStore) error {
		exists, err := tx.ProjectExists(ctx, projectID)
		if err != nil {
			return err
		}
		if exists {
			if err := tx.WipeProject(ctx, projectID); err != nil {
				return err
			}
		}
		result.ReplacedProject = exists

		reused, err := im.resolveExternalContent(ctx, tx, data)
		if err != nil {
			return err
		}
		result.ReusedContent = reused

		targetChurches, err := tx.ChurchIDsByExternalIDs(ctx, churchExternalIDs(b.Manifest.Churches))
		if err != nil {
			return err
		}
		result.Warnings = append(result.Warnings, RemapLeaderboardFilters(data[TableLeaderboardConfigs], b.Manifest.Churches, targetChurches)...)

		if err := checkConflicts(ctx, tx, data); err != nil {
			return err
		}

		for _, t := range Tables {
			rows := data[t.Name]
			if err := tx.InsertRows(ctx, t, rows); err != nil {
				return err
			}
			result.Counts[t.Name] = len(rows)
		}

		// Every inserted row must be in the project's scope; anything else
		// was attached to rows outside the project and must not go in.
		for _, t := range Tables {
			if t.Global {
				continue
			}
			n, err := tx.CountScoped(ctx, t, projectID)
			if err != nil {
				return err
			}
			if n != len(data[t.Name]) {
				return fmt.Errorf("%w: %s has %d rows in the project after import, bundle had %d", ErrInvalidBundle, t.Name, n, len(data[t.Name]))
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// storeImages uploads the bundle's images and returns old URL → new URL.
func (im *Importer) storeImages(ctx context.Context, b *Bundle, opts ImportOptions) (map[string]string, []string, error) {
	urlMap := map[string]string{}
	if len(b.Manifest.Images) == 0 {
		return urlMap, nil, nil
	}
	if opts.DryRun {
		return urlMap, []string{fmt.Sprintf("dry run: %d image(s) would be uploaded", len(b.Manifest.Images))}, nil
	}
	if im.Files == nil {
		return urlMap, []string{"object storage is not configured: images keep their original URLs"}, nil
	}

	byFile := map[string]string{}
	for _, img := range b.Manifest.Images {
		if newURL, ok := byFile[img.File]; ok {
			urlMap[img.URL] = newURL
			continue
		}
		rec, err := im.Files.StoreFile(ctx, b.Files[img.File], img.Filename, opts.UserID)
		if err != nil {
			// Files already stored are orphaned; acceptable, and logged.
			slog.Error("Project import: failed to store image; earlier images in this import are orphaned",
				"url", img.URL, "stored", len(byFile), "error", err)
			return nil, nil, fmt.Errorf("failed to store image %s: %w", img.URL, err)
		}
		byFile[img.File] = rec.PublicUrl
		urlMap[img.URL] = rec.PublicUrl
	}
	return urlMap, nil, nil
}

// resolveExternalContent reuses this instance's external content rows where
// the plan/task already exists, pointing the achievement items at them and
// dropping the bundle's copies. It returns how many were reused.
func (im *Importer) resolveExternalContent(ctx context.Context, tx TxStore, data map[string][]Row) (int, error) {
	remap := map[string]string{}
	var keep []Row
	for _, row := range data[TableExternalContent] {
		id, _ := row["id"].(string)
		plan, _ := row["plan_id"].(string)
		task, _ := row["task_id"].(string)
		existing, found, err := tx.ExternalContentIDByPlanTask(ctx, plan, task)
		if err != nil {
			return 0, err
		}
		if found {
			remap[id] = existing
			continue
		}
		keep = append(keep, row)
	}
	if len(remap) == 0 {
		return 0, nil
	}
	data[TableExternalContent] = keep

	var translations []Row
	for _, row := range data[TableExternalContentTranslations] {
		id, _ := row["external_content_id"].(string)
		if _, reused := remap[id]; !reused {
			translations = append(translations, row)
		}
	}
	data[TableExternalContentTranslations] = translations

	RemapColumn(data[TableContentAchievementItems], "external_content_id", remap)
	RemapColumn(data[TableStreakAchievementItems], "external_content_id", remap)
	return len(remap), nil
}

// checkConflicts runs after the wipe: anything the bundle would insert that
// still exists belongs to something outside the project.
func checkConflicts(ctx context.Context, tx TxStore, data map[string][]Row) error {
	var problems []string
	for _, t := range Tables {
		if t.IDColumn == "" {
			continue
		}
		ids := StringColumn(data[t.Name], t.IDColumn)
		existing, err := tx.ExistingIDs(ctx, t, ids)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			sort.Strings(existing)
			problems = append(problems, fmt.Sprintf("%s ids already used elsewhere: %s", t.Name, strings.Join(existing, ", ")))
		}
	}
	for _, row := range data[TableConsents] {
		key, _ := row["key"].(string)
		version, _ := intValue(row["version"])
		taken, err := tx.ConsentKeyVersionExists(ctx, key, int32(version))
		if err != nil {
			return err
		}
		if taken {
			problems = append(problems, fmt.Sprintf("consent %q version %d already exists outside the project", key, version))
		}
	}
	for _, row := range data[TableChallenges] {
		pid, ok := row["plugin_challenge_id"].(string)
		if !ok || pid == "" {
			continue
		}
		taken, err := tx.PluginChallengeIDExists(ctx, pid)
		if err != nil {
			return err
		}
		if taken {
			problems = append(problems, fmt.Sprintf("plugin challenge id %q is already used by another challenge", pid))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%w: %s", ErrConflict, strings.Join(problems, "; "))
	}
	return nil
}

func churchExternalIDs(m map[string]int32) []int32 {
	out := make([]int32, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
