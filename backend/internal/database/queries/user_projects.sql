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

-- name: CountUsersToAddToProject :one
-- Same conditions as AddMatchingUsersToProject.
-- NOT IN rather than NOT EXISTS, in both: when the statistics don't know the
-- project has grown, NOT EXISTS is planned as every user times every member.
-- NOT IN reads the members once into a hash. user_id is never NULL.
SELECT COUNT(*)
FROM users u
WHERE u.scrubbed_at IS NULL
  AND (sqlc.narg('minage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) >= sqlc.narg('minage')::int)
  AND (sqlc.narg('maxage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) <= sqlc.narg('maxage')::int)
  AND u.id NOT IN (
      SELECT up.user_id FROM user_projects up
      WHERE up.project_id = @projectid::char(28)
  );

-- name: AddMatchingUsersToProject :many
-- Adds the users who are not in the project yet, optionally limited to an age
-- range, and returns them. GDPR-erased users are never included.
INSERT INTO user_projects (user_id, project_id)
SELECT u.id, @projectid::text
FROM users u
WHERE u.scrubbed_at IS NULL
  AND (sqlc.narg('minage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) >= sqlc.narg('minage')::int)
  AND (sqlc.narg('maxage')::int IS NULL OR (EXTRACT(YEAR FROM CURRENT_DATE) - EXTRACT(YEAR FROM u.birthdate)) <= sqlc.narg('maxage')::int)
  AND u.id NOT IN (
      SELECT up.user_id FROM user_projects up
      WHERE up.project_id = @projectid::char(28)
  )
ON CONFLICT (user_id, project_id) DO NOTHING
RETURNING user_id;

-- name: ApplyAddedUsersToChurchLeaderboard :exec
-- Does for a whole set of added users what the per-row trigger
-- trigger_user_projects_recalculate_church_average does for one: adds their
-- points to their church's total and recounts its members. Keep the two in
-- step. Like the trigger, it only creates a church's row when points are added.
WITH added AS (
    SELECT u.church_id, s.points, s.last_score_at
    FROM users u
    CROSS JOIN LATERAL (
        SELECT COALESCE(SUM(sj.points), 0)::bigint AS points, MAX(sj.created_at) AS last_score_at
        FROM score_journal sj
        WHERE sj.user_id = u.id AND sj.project_id = @projectid::char(28)
    ) s
    WHERE u.id = ANY(@userids::char(28)[]) AND u.church_id IS NOT NULL
),
per_church AS (
    SELECT church_id,
           SUM(points)::bigint AS points,
           BOOL_OR(points > 0) AS has_points,
           MAX(last_score_at) FILTER (WHERE points > 0) AS last_score_at
    FROM added
    GROUP BY church_id
),
members AS (
    SELECT u.church_id, COUNT(*)::int AS member_count
    FROM user_projects up
    JOIN users u ON u.id = up.user_id
    WHERE up.project_id = @projectid::char(28)
    GROUP BY u.church_id
)
INSERT INTO leaderboard_project_churches AS l (project_id, church_id, total_points, member_count, score, updated_at, last_score_at)
SELECT @projectid::char(28), c.church_id, c.points, m.member_count,
       calculate_average_score(c.points, m.member_count), NOW(), c.last_score_at
FROM per_church c
JOIN members m ON m.church_id = c.church_id
WHERE c.has_points
   OR EXISTS (
       SELECT 1 FROM leaderboard_project_churches e
       WHERE e.project_id = @projectid::char(28) AND e.church_id = c.church_id
   )
ORDER BY c.church_id
ON CONFLICT (project_id, church_id) DO UPDATE SET
    total_points = l.total_points + EXCLUDED.total_points,
    member_count = EXCLUDED.member_count,
    score = calculate_average_score(l.total_points + EXCLUDED.total_points, EXCLUDED.member_count),
    updated_at = NOW(),
    last_score_at = GREATEST(l.last_score_at, EXCLUDED.last_score_at);
