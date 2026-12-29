-- name: JoinProject :exec
INSERT INTO user_projects (user_id, project_id)
VALUES (@userid::text, @projectid::text)
ON CONFLICT (user_id, project_id) DO NOTHING;

-- name: LeaveProject :exec
DELETE FROM user_projects
WHERE user_id = @userid::char(28) AND project_id = @projectid::char(28);

-- name: GetUserProjects :many
SELECT project_id, joined_at
FROM user_projects
WHERE user_id = @userid::char(28)
ORDER BY joined_at DESC;

-- name: IsUserInProject :one
SELECT EXISTS(
    SELECT 1
    FROM user_projects
    WHERE user_id = @userid::char(28) AND project_id = @projectid::char(28)
) AS is_member;

-- name: GetUserIDsInChurchAndProject :many
SELECT DISTINCT up.user_id
FROM user_projects up
JOIN users u ON u.id = up.user_id
WHERE u.church_id = @churchid::char(28)
  AND up.project_id = @projectid::char(28);

-- name: GetUserIDsInProject :many
SELECT DISTINCT user_id
FROM user_projects
WHERE project_id = @projectid::char(28);

-- name: GetUserIDsToAddToProject :many
-- Users who are not in the project yet, optionally limited to an age range.
-- GDPR-erased users are never included. Ordered by church so that each batch
-- touches few church leaderboard rows.
SELECT u.id
FROM users u
WHERE u.scrubbed_at IS NULL
  AND (sqlc.narg('minage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) >= sqlc.narg('minage')::int)
  AND (sqlc.narg('maxage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) <= sqlc.narg('maxage')::int)
  AND NOT EXISTS (
      SELECT 1 FROM user_projects up
      WHERE up.user_id = u.id AND up.project_id = @projectid::char(28)
  )
ORDER BY u.church_id, u.id;

-- name: CountUsersToAddToProject :one
-- Same conditions as GetUserIDsToAddToProject.
SELECT COUNT(*)
FROM users u
WHERE u.scrubbed_at IS NULL
  AND (sqlc.narg('minage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) >= sqlc.narg('minage')::int)
  AND (sqlc.narg('maxage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) <= sqlc.narg('maxage')::int)
  AND NOT EXISTS (
      SELECT 1 FROM user_projects up
      WHERE up.user_id = u.id AND up.project_id = @projectid::char(28)
  );

-- name: BulkJoinProject :many
-- Returns the users that were newly added. Reads from users so that someone
-- erased since the list was made is skipped.
INSERT INTO user_projects (user_id, project_id)
SELECT u.id, @projectid::text
FROM users u
WHERE u.id = ANY(@userids::char(28)[])
  AND u.scrubbed_at IS NULL
ORDER BY u.church_id, u.id
ON CONFLICT (user_id, project_id) DO NOTHING
RETURNING user_id;
