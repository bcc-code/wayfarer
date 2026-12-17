package projectbundle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store is the database access the exporter and importer need outside a
// transaction.
type Store interface {
	SchemaVersion(ctx context.Context) (int64, error)
	ExportRows(ctx context.Context, t Table, projectID string) ([]Row, error)
	FileUploadsByURLs(ctx context.Context, urls []string) ([]*sqlc.BundleGetFileUploadsByURLsRow, error)
	ChurchExternalIDs(ctx context.Context, churchIDs []string) (map[string]int32, error)
	// InTx runs fn in a transaction. It commits when fn succeeds and commit is
	// true, and rolls back otherwise.
	InTx(ctx context.Context, commit bool, fn func(tx TxStore) error) error
}

// TxStore is the database access the importer needs inside its transaction.
type TxStore interface {
	ProjectExists(ctx context.Context, projectID string) (bool, error)
	WipeProject(ctx context.Context, projectID string) error
	// ExistingIDs returns which of ids are present in t's IDColumn.
	ExistingIDs(ctx context.Context, t Table, ids []string) ([]string, error)
	ConsentKeyVersionExists(ctx context.Context, key string, version int32) (bool, error)
	PluginChallengeIDExists(ctx context.Context, pluginChallengeID string) (bool, error)
	// ExternalContentIDByPlanTask returns the id of the external content row
	// with this plan and task, if there is one.
	ExternalContentIDByPlanTask(ctx context.Context, planID, taskID string) (string, bool, error)
	ChurchIDsByExternalIDs(ctx context.Context, externalIDs []int32) (map[int32]string, error)
	InsertRows(ctx context.Context, t Table, rows []Row) error
	CountScoped(ctx context.Context, t Table, projectID string) (int, error)
	// InsertFileUploadIfMissing records an image by URL unless a row for the
	// URL exists. It reports whether a row was inserted.
	InsertFileUploadIfMissing(ctx context.Context, arg sqlc.BundleInsertFileUploadIfMissingParams) (bool, error)
}

// PgStore implements Store with pgx and sqlc.
type PgStore struct {
	Pool    *pgxpool.Pool
	Queries *sqlc.Queries
}

// NewPgStore creates a PgStore.
func NewPgStore(pool *pgxpool.Pool, queries *sqlc.Queries) *PgStore {
	return &PgStore{Pool: pool, Queries: queries}
}

// SchemaVersion returns the highest applied goose migration.
func (s *PgStore) SchemaVersion(ctx context.Context) (int64, error) {
	var v int64
	err := s.Pool.QueryRow(ctx, `SELECT COALESCE(MAX(version_id), 0)::bigint FROM goose_db_version WHERE is_applied`).Scan(&v)
	if err != nil {
		return 0, fmt.Errorf("failed to read schema version: %w", err)
	}
	return v, nil
}

// ExportRows returns t's rows for the project as JSON objects.
func (s *PgStore) ExportRows(ctx context.Context, t Table, projectID string) ([]Row, error) {
	// Table names and scopes come from the registry only.
	q := fmt.Sprintf(`SELECT to_jsonb(t)::text FROM %s t WHERE %s ORDER BY 1`, pgx.Identifier{t.Name}.Sanitize(), t.Scope)
	rows, err := s.Pool.Query(ctx, q, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to export %s: %w", t.Name, err)
	}
	defer rows.Close()

	out := []Row{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, fmt.Errorf("failed to read %s row: %w", t.Name, err)
		}
		row, err := decodeRow([]byte(raw))
		if err != nil {
			return nil, fmt.Errorf("failed to decode %s row: %w", t.Name, err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to export %s: %w", t.Name, err)
	}
	return out, nil
}

func decodeRow(raw []byte) (Row, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var row Row
	if err := dec.Decode(&row); err != nil {
		return nil, err
	}
	return row, nil
}

// FileUploadsByURLs returns the file_uploads rows with these public URLs.
func (s *PgStore) FileUploadsByURLs(ctx context.Context, urls []string) ([]*sqlc.BundleGetFileUploadsByURLsRow, error) {
	if len(urls) == 0 {
		return nil, nil
	}
	return s.Queries.BundleGetFileUploadsByURLs(ctx, urls)
}

// ChurchExternalIDs maps church ids to their Members external id.
func (s *PgStore) ChurchExternalIDs(ctx context.Context, churchIDs []string) (map[string]int32, error) {
	out := map[string]int32{}
	if len(churchIDs) == 0 {
		return out, nil
	}
	rows, err := s.Queries.BundleGetChurchExternalIDs(ctx, churchIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to read church external ids: %w", err)
	}
	for _, r := range rows {
		if r.ExternalID != nil {
			out[r.ID] = *r.ExternalID
		}
	}
	return out, nil
}

// InTx runs fn in a transaction.
func (s *PgStore) InTx(ctx context.Context, commit bool, fn func(tx TxStore) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(&pgTxStore{tx: tx, q: s.Queries.WithTx(tx)}); err != nil {
		return err
	}
	if !commit {
		return nil
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}
	return nil
}

type pgTxStore struct {
	tx pgx.Tx
	q  *sqlc.Queries
}

func (s *pgTxStore) ProjectExists(ctx context.Context, projectID string) (bool, error) {
	return s.q.BundleProjectExists(ctx, projectID)
}

// WipeProject deletes the project and everything about it. The order works
// around the foreign keys that do not cascade; see
// notes/project-export-import.md.
func (s *pgTxStore) WipeProject(ctx context.Context, projectID string) error {
	steps := []struct {
		name string
		fn   func(context.Context, string) error
	}{
		{"consent history", s.q.BundleDeleteConsentHistoryForProject},
		{"consents", s.q.BundleDeleteConsentsForProject},
		{"bulk jobs", s.q.BundleDeleteBulkJobsForProject},
		{"score journal", s.q.BundleDeleteScoreJournalForProject},
		{"leaderboard apply queue", s.q.BundleDeleteApplyQueueForProject},
		{"project", s.q.BundleDeleteProject},
	}
	for _, step := range steps {
		if err := step.fn(ctx, projectID); err != nil {
			return fmt.Errorf("failed to delete %s: %w", step.name, err)
		}
	}
	return nil
}

func (s *pgTxStore) ExistingIDs(ctx context.Context, t Table, ids []string) ([]string, error) {
	if t.IDColumn == "" || len(ids) == 0 {
		return nil, nil
	}
	q := fmt.Sprintf(`SELECT %[1]s::text FROM %[2]s WHERE %[1]s = ANY($1::char(28)[])`,
		pgx.Identifier{t.IDColumn}.Sanitize(), pgx.Identifier{t.Name}.Sanitize())
	rows, err := s.tx.Query(ctx, q, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to check %s ids: %w", t.Name, err)
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *pgTxStore) ConsentKeyVersionExists(ctx context.Context, key string, version int32) (bool, error) {
	return s.q.BundleConsentKeyVersionExists(ctx, sqlc.BundleConsentKeyVersionExistsParams{Key: key, Version: version})
}

func (s *pgTxStore) PluginChallengeIDExists(ctx context.Context, pluginChallengeID string) (bool, error) {
	return s.q.BundlePluginChallengeIDExists(ctx, pluginChallengeID)
}

func (s *pgTxStore) ExternalContentIDByPlanTask(ctx context.Context, planID, taskID string) (string, bool, error) {
	id, err := s.q.BundleGetExternalContentByPlanTask(ctx, sqlc.BundleGetExternalContentByPlanTaskParams{PlanID: planID, TaskID: taskID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("failed to look up external content: %w", err)
	}
	return id, true, nil
}

func (s *pgTxStore) ChurchIDsByExternalIDs(ctx context.Context, externalIDs []int32) (map[int32]string, error) {
	out := map[int32]string{}
	if len(externalIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.BundleGetChurchesByExternalIDs(ctx, externalIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to look up churches: %w", err)
	}
	for _, r := range rows {
		if r.ExternalID != nil {
			out[*r.ExternalID] = r.ID
		}
	}
	return out, nil
}

// InsertRows inserts rows with jsonb_populate_recordset, so every column of
// the target table is filled by name from the row objects.
func (s *pgTxStore) InsertRows(ctx context.Context, t Table, rows []Row) error {
	if len(rows) == 0 {
		return nil
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		return fmt.Errorf("failed to encode %s rows: %w", t.Name, err)
	}
	name := pgx.Identifier{t.Name}.Sanitize()
	q := fmt.Sprintf(`INSERT INTO %[1]s SELECT * FROM jsonb_populate_recordset(NULL::%[1]s, $1::jsonb)`, name)
	if _, err := s.tx.Exec(ctx, q, string(payload)); err != nil {
		return fmt.Errorf("failed to insert %s: %w", t.Name, err)
	}
	return nil
}

func (s *pgTxStore) CountScoped(ctx context.Context, t Table, projectID string) (int, error) {
	var n int
	q := fmt.Sprintf(`SELECT count(*) FROM %s t WHERE %s`, pgx.Identifier{t.Name}.Sanitize(), t.Scope)
	if err := s.tx.QueryRow(ctx, q, projectID).Scan(&n); err != nil {
		return 0, fmt.Errorf("failed to count %s: %w", t.Name, err)
	}
	return n, nil
}

func (s *pgTxStore) InsertFileUploadIfMissing(ctx context.Context, arg sqlc.BundleInsertFileUploadIfMissingParams) (bool, error) {
	n, err := s.q.BundleInsertFileUploadIfMissing(ctx, arg)
	if err != nil {
		return false, fmt.Errorf("failed to record image %s: %w", arg.PublicUrl, err)
	}
	return n > 0, nil
}
