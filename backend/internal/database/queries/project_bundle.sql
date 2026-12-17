-- Queries used by the project export/import (internal/services/projectbundle).
-- The per-table row copies are dynamic SQL in that package; these are the
-- fixed statements around them.

-- name: BundleProjectExists :one
SELECT EXISTS (SELECT 1 FROM projects WHERE id = @project_id::char(28));

-- name: BundleDeleteConsentHistoryForProject :exec
-- user_consent_history.consent_id is ON DELETE RESTRICT, so project-scoped
-- consents cannot go until their history does.
DELETE FROM user_consent_history
WHERE consent_id IN (SELECT id FROM consents WHERE project_id = @project_id::char(28));

-- name: BundleDeleteConsentsForProject :exec
-- consents.project_id is ON DELETE RESTRICT.
DELETE FROM consents WHERE project_id = @project_id::char(28);

-- name: BundleDeleteBulkJobsForProject :exec
-- bulk_jobs.project_id has no ON DELETE action.
DELETE FROM bulk_jobs WHERE project_id = @project_id::char(28);

-- name: BundleDeleteScoreJournalForProject :exec
-- Deleted while the project still exists: the synchronous leaderboard trigger
-- on score_journal DELETE upserts leaderboard rows keyed by the project.
DELETE FROM score_journal WHERE project_id = @project_id::char(28);

-- name: BundleDeleteApplyQueueForProject :exec
-- leaderboard_apply_queue has no FK; rows left behind would make the drain
-- worker upsert leaderboard rows for a project that no longer exists.
DELETE FROM leaderboard_apply_queue WHERE project_id = @project_id::char(28);

-- name: BundleDeleteProject :exec
DELETE FROM projects WHERE id = @project_id::char(28);

-- name: BundleConsentKeyVersionExists :one
SELECT EXISTS (
    SELECT 1 FROM consents WHERE key = @key::text AND version = @version::int
);

-- name: BundlePluginChallengeIDExists :one
SELECT EXISTS (
    SELECT 1 FROM challenges WHERE plugin_challenge_id = @plugin_challenge_id::text
);

-- name: BundleGetExternalContentByPlanTask :one
SELECT id FROM external_content
WHERE plan_id = @plan_id::text AND task_id = @task_id::text;

-- name: BundleGetChurchExternalIDs :many
SELECT id, external_id FROM churches
WHERE id = ANY(@ids::char(28)[]) AND external_id IS NOT NULL;

-- name: BundleGetChurchesByExternalIDs :many
SELECT id, external_id FROM churches
WHERE external_id = ANY(@external_ids::int[]);

-- name: BundleGetFileUploadsByURLs :many
SELECT public_url, filename, mime_type, file_size, width, height, blurhash
FROM file_uploads
WHERE public_url = ANY(@urls::text[]);

-- name: BundleInsertFileUploadIfMissing :execrows
-- Records an image imported by URL (the file stays where it is) so the image
-- metadata loader finds its dimensions and blurhash on this instance.
INSERT INTO file_uploads (
    id, filename, stored_filename, file_size, mime_type, public_url,
    uploaded_by, width, height, blurhash
)
SELECT @id::text, @filename::text, @stored_filename::text, @file_size::int,
    @mime_type::text, @public_url::text, @uploaded_by::text,
    sqlc.narg(width)::int, sqlc.narg(height)::int, sqlc.narg(blurhash)::text
WHERE NOT EXISTS (SELECT 1 FROM file_uploads WHERE public_url = @public_url::text);
