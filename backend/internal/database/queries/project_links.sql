-- name: GetProjectLinkByID :one
SELECT id, project_id, title, description, url, image_url, sort_order, created_at, updated_at
FROM project_links
WHERE id = @id::char(28);

-- name: GetProjectLinksByProjectIDs :many
SELECT id, project_id, title, description, url, image_url, sort_order, created_at, updated_at
FROM project_links
WHERE project_id = ANY(@project_ids::char(28)[])
ORDER BY project_id, sort_order, id;

-- name: CreateProjectLink :one
INSERT INTO project_links (
    id,
    project_id,
    title,
    description,
    url,
    image_url,
    sort_order
)
VALUES (
    @id::text,
    @projectid::text,
    @title::text,
    NULLIF(BTRIM(sqlc.narg('description')::text, E' \t\r\n'), ''),
    @url::text,
    NULLIF(BTRIM(sqlc.narg('imageurl')::text, E' \t\r\n'), ''),
    -- New links go last.
    COALESCE(
        (SELECT MAX(sort_order) + 1 FROM project_links WHERE project_id = @projectid::text),
        0
    )
)
RETURNING id, project_id, title, description, url, image_url, sort_order, created_at, updated_at;

-- name: UpdateProjectLink :one
-- Omitted fields keep their value; the clear flags null an optional field.
UPDATE project_links
SET
    title = COALESCE(sqlc.narg('title')::text, title),
    description = CASE WHEN @cleardescription::bool THEN NULL
                       ELSE COALESCE(sqlc.narg('description')::text, description) END,
    url = COALESCE(sqlc.narg('url')::text, url),
    image_url = CASE WHEN @clearimage::bool THEN NULL
                     ELSE COALESCE(sqlc.narg('imageurl')::text, image_url) END,
    updated_at = now()
WHERE id = @id::char(28)
RETURNING id, project_id, title, description, url, image_url, sort_order, created_at, updated_at;

-- name: UpdateProjectLinkSortOrder :exec
UPDATE project_links
SET sort_order = @sortorder::int, updated_at = now()
WHERE id = @id::char(28);

-- name: DeleteProjectLink :exec
DELETE FROM project_links WHERE id = @id::char(28);

-- name: LockProjectLinkIDs :many
SELECT id FROM project_links
WHERE project_id = @project_id::char(28)
ORDER BY id
FOR UPDATE;
