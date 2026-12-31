-- ==================== Quiz Session CRUD ====================

-- name: CreateQuizSession :one
INSERT INTO quiz_sessions (
    id,
    quiz_id,
    name,
    state,
    open_at,
    lock_at,
    finish_at,
    created_by
)
VALUES (
    @id::text,
    @quizid::text,
    sqlc.narg('name')::text,
    'DRAFT',
    sqlc.narg('openat')::timestamptz,
    sqlc.narg('lockat')::timestamptz,
    sqlc.narg('finishat')::timestamptz,
    @createdby::text
)
RETURNING *;

-- name: GetQuizSession :one
SELECT *
FROM quiz_sessions
WHERE id = @id::char(28);

-- name: GetQuizSessionForUpdate :one
SELECT *
FROM quiz_sessions
WHERE id = @id::char(28)
FOR UPDATE;

-- name: GetQuizSessionsByQuiz :many
SELECT *
FROM quiz_sessions
WHERE quiz_id = @quizid::char(28)
    AND (@state::text = '' OR state = @state::text)
ORDER BY created_at DESC;

-- name: GetQuizSessionsByIDs :many
SELECT *
FROM quiz_sessions
WHERE id = ANY(@ids::char(28)[]);

-- name: UpdateQuizSession :one
UPDATE quiz_sessions
SET
    name = COALESCE(sqlc.narg('name')::text, name),
    open_at = sqlc.narg('openat')::timestamptz,
    lock_at = sqlc.narg('lockat')::timestamptz,
    finish_at = sqlc.narg('finishat')::timestamptz,
    updated_at = now()
WHERE id = @id::char(28)
RETURNING *;

-- name: UpdateQuizSessionState :one
-- Moves a session from @fromstate to @state. Returns no row (pgx.ErrNoRows)
-- when the session is not in @fromstate, e.g. because a concurrent call moved
-- it first, so only one caller acts on each transition.
UPDATE quiz_sessions
SET
    state = @state::text,
    open_at = CASE WHEN @state::text = 'OPEN' AND open_at IS NULL THEN now() ELSE open_at END,
    lock_at = CASE WHEN @state::text = 'LOCKED' AND lock_at IS NULL THEN now() ELSE lock_at END,
    finish_at = CASE WHEN @state::text = 'FINISHED' AND finish_at IS NULL THEN now() ELSE finish_at END,
    updated_at = now()
WHERE id = @id::char(28)
  AND state = @fromstate::text
RETURNING *;

-- name: ReopenQuizSession :one
-- LOCKED -> OPEN. Times that have passed are cleared so the scheduler doesn't
-- lock or finish the session again. pgx.ErrNoRows when not LOCKED.
UPDATE quiz_sessions
SET
    state = 'OPEN',
    lock_at = CASE WHEN lock_at <= now() THEN NULL ELSE lock_at END,
    finish_at = CASE WHEN finish_at <= now() THEN NULL ELSE finish_at END,
    updated_at = now()
WHERE id = @id::char(28)
  AND state = 'LOCKED'
RETURNING *;

-- name: DeleteQuizSession :exec
DELETE FROM quiz_sessions
WHERE id = @id::char(28);

-- ==================== Scheduled Transitions ====================

-- name: OpenDueSessions :many
-- DRAFT -> OPEN for every session whose open_at has passed. Of two concurrent
-- calls the second waits, then skips the sessions the first one moved.
UPDATE quiz_sessions
SET state = 'OPEN', updated_at = now()
WHERE state = 'DRAFT'
    AND open_at IS NOT NULL
    AND open_at <= NOW()
RETURNING *;

-- name: LockDueSessions :many
-- OPEN -> LOCKED for every session whose lock_at has passed. No SKIP LOCKED: a
-- player's submission insert locks the session row too, and would delay the lock.
UPDATE quiz_sessions
SET state = 'LOCKED', updated_at = now()
WHERE state = 'OPEN'
    AND lock_at IS NOT NULL
    AND lock_at <= NOW()
RETURNING *;

-- name: GetSessionsPendingFinish :many
SELECT *
FROM quiz_sessions
WHERE state = 'LOCKED'
    AND finish_at IS NOT NULL
    AND finish_at <= NOW();

-- ==================== Quiz Session Access ====================

-- name: CreateQuizSessionAccess :one
INSERT INTO quiz_session_access (
    id,
    session_id,
    user_id,
    granted_by,
    source_type,
    source_id
)
VALUES (
    @id::text,
    @sessionid::text,
    @userid::text,
    @grantedby::text,
    @sourcetype::text,
    sqlc.narg('sourceid')::text
)
ON CONFLICT (session_id, user_id) DO NOTHING
RETURNING *;

-- name: BulkCreateQuizSessionAccess :many
-- Returns the users who did not have access yet.
INSERT INTO quiz_session_access (id, session_id, user_id, granted_by, source_type, source_id)
SELECT
    UNNEST(@ids::text[]),
    UNNEST(@sessionids::text[]),
    UNNEST(@userids::text[]),
    UNNEST(@grantedbys::text[]),
    UNNEST(@sourcetypes::text[]),
    NULLIF(UNNEST(@sourceids::text[]), '')
ON CONFLICT (session_id, user_id) DO NOTHING
RETURNING user_id;

-- name: HasQuizSessionAccess :one
SELECT EXISTS(
    SELECT 1
    FROM quiz_session_access
    WHERE session_id = @sessionid::char(28)
        AND user_id = @userid::char(28)
) AS has_access;

-- name: GetQuizSessionAccessCount :one
SELECT COUNT(*)::int
FROM quiz_session_access
WHERE session_id = @sessionid::char(28);

-- name: GetQuizSessionAccessUserIDs :many
SELECT user_id
FROM quiz_session_access
WHERE session_id = @sessionid::char(28);

-- name: DeleteQuizSessionAccess :exec
DELETE FROM quiz_session_access
WHERE session_id = @sessionid::char(28)
    AND user_id = ANY(@userids::char(28)[]);

-- name: DeleteAllQuizSessionAccess :exec
DELETE FROM quiz_session_access
WHERE session_id = @sessionid::char(28);

-- ==================== User Resolution Helpers ====================

-- name: GetUserIDsByChurchIDs :many
SELECT DISTINCT id AS user_id
FROM users
WHERE church_id = ANY(@churchids::char(28)[]);

-- name: GetUserIDsByChurchIDsInProject :many
SELECT DISTINCT up.user_id
FROM user_projects up
JOIN users u ON u.id = up.user_id
WHERE u.church_id = ANY(@churchids::char(28)[])
    AND up.project_id = @projectid::char(28);

-- name: GetUserIDsByChurchAndProject :many
-- Returns church_id and user_id for dataloader grouping
SELECT u.church_id, up.user_id
FROM user_projects up
JOIN users u ON u.id = up.user_id
WHERE u.church_id = ANY(@churchids::char(28)[])
    AND up.project_id = @projectid::char(28);

-- ==================== Session Submissions ====================

-- name: GetActiveSubmissionsBySessionID :many
SELECT id, quiz_id, user_id, session_id, started_at, completed_at, expires_at,
       question_order, score, max_score, points_awarded, auto_submitted, created_at
FROM quiz_submissions
WHERE session_id = @sessionid::char(28)
    AND completed_at IS NULL;

-- name: GetSubmissionByUserAndSession :one
SELECT id, quiz_id, user_id, session_id, started_at, completed_at, expires_at,
       question_order, score, max_score, points_awarded, auto_submitted, created_at
FROM quiz_submissions
WHERE session_id = @sessionid::char(28)
    AND user_id = @userid::char(28)
ORDER BY started_at DESC
LIMIT 1;

-- name: WaitForSessionSubmissionLocks :exec
-- Barrier: waits until no transaction holds a lock on any of the session's
-- submissions, completed ones included (answer writes lock their submission).
-- Run outside a transaction, the locks are released right away.
SELECT id FROM quiz_submissions
WHERE session_id = @sessionid::char(28)
FOR SHARE;

-- name: AutoSubmitSessionSubmissions :exec
UPDATE quiz_submissions
SET
    completed_at = NOW(),
    auto_submitted = true
WHERE session_id = @sessionid::char(28)
    AND completed_at IS NULL;

-- name: DeleteInProgressSubmissionByUserAndSession :execrows
-- Only in-progress submissions: a completed one has already been scored and
-- journaled, so deleting it would let the user start over and score again.
-- A concurrent finalize holds FOR UPDATE on the row; this DELETE waits for it
-- and then re-checks completed_at, so the two can't interleave.
DELETE FROM quiz_submissions
WHERE session_id = @sessionid::char(28)
    AND user_id = @userid::char(28)
    AND completed_at IS NULL;

-- ==================== User Session Access ====================

-- name: GetUserAccessibleSessions :many
SELECT qs.*
FROM quiz_sessions qs
JOIN quiz_session_access qsa ON qsa.session_id = qs.id
WHERE qsa.user_id = @userid::char(28)
    AND qs.quiz_id = @quizid::char(28)
ORDER BY qs.created_at DESC;

-- name: GetUserAccessibleOpenSessions :many
SELECT qs.*
FROM quiz_sessions qs
JOIN quiz_session_access qsa ON qsa.session_id = qs.id
WHERE qsa.user_id = @userid::char(28)
    AND qs.state = 'OPEN'
ORDER BY qs.created_at DESC;

-- name: GetSessionSubmissionsWithUserData :many
SELECT
    qs.id AS submission_id,
    qs.user_id,
    qs.score,
    qs.max_score,
    CASE WHEN qs.completed_at IS NOT NULL THEN true ELSE false END AS completed,
    qs.auto_submitted,
    u.members_id,
    u.church_id
FROM quiz_submissions qs
JOIN users u ON u.id = qs.user_id
WHERE qs.session_id = @sessionid::char(28)
ORDER BY qs.started_at;

-- ==================== User Active Session ====================

-- name: GetUserActiveSessionForQuiz :one
SELECT qs.*
FROM quiz_sessions qs
JOIN quiz_session_access qsa ON qsa.session_id = qs.id
WHERE qs.quiz_id = @quizid::char(28)
    AND qsa.user_id = @userid::char(28)
    AND qs.state IN ('OPEN', 'LOCKED', 'FINISHED')
ORDER BY qs.created_at DESC
LIMIT 1;

-- name: UserHasAccessToVisibleSession :one
SELECT EXISTS (
    SELECT 1
    FROM quiz_sessions qs
    JOIN quiz_session_access qsa ON qsa.session_id = qs.id
    WHERE qs.quiz_id = @quizid::char(28)
        AND qsa.user_id = @userid::char(28)
        AND qs.state IN ('OPEN', 'LOCKED', 'FINISHED')
) AS has_access;

-- name: GetBulkUserSessionAccessQuizIDs :many
-- Returns quiz_ids that the user has access to from the given list
SELECT DISTINCT qs.quiz_id
FROM quiz_sessions qs
JOIN quiz_session_access qsa ON qsa.session_id = qs.id
WHERE qs.quiz_id = ANY(@quizids::char(28)[])
    AND qsa.user_id = @userid::char(28)
    AND qs.state IN ('OPEN', 'LOCKED', 'FINISHED');

-- name: GetBulkUsersSessionAccessQuizIDsByProject :many
-- Returns (user_id, quiz_id) pairs for quizzes in the project each user has
-- session access to (sessions in a visible state), with has_live_session
-- true when at least one of those sessions is still OPEN or LOCKED
SELECT qsa.user_id, qs.quiz_id,
    bool_or(qs.state IN ('OPEN', 'LOCKED')) AS has_live_session
FROM quiz_sessions qs
JOIN quiz_session_access qsa ON qsa.session_id = qs.id
JOIN quizzes q ON q.id = qs.quiz_id
WHERE q.project_id = @projectid::char(28)
    AND qsa.user_id = ANY(@userids::char(28)[])
    AND qs.state IN ('OPEN', 'LOCKED', 'FINISHED')
GROUP BY qsa.user_id, qs.quiz_id;

-- name: GetUsersAccessibleSessionsForQuiz :many
-- Every session each user can access for a quiz, any state, newest first per
-- user (bulk variant of GetUserAccessibleSessions)
SELECT qsa.user_id AS access_user_id, qs.*
FROM quiz_sessions qs
JOIN quiz_session_access qsa ON qsa.session_id = qs.id
WHERE qs.quiz_id = @quizid::char(28)
    AND qsa.user_id = ANY(@userids::char(28)[])
ORDER BY qsa.user_id, qs.created_at DESC;

-- name: GetUsersActiveSessionForQuiz :many
-- Latest visible session per user for a quiz (bulk variant of
-- GetUserActiveSessionForQuiz)
SELECT DISTINCT ON (qsa.user_id) qsa.user_id AS access_user_id, qs.*
FROM quiz_sessions qs
JOIN quiz_session_access qsa ON qsa.session_id = qs.id
WHERE qs.quiz_id = @quizid::char(28)
    AND qsa.user_id = ANY(@userids::char(28)[])
    AND qs.state IN ('OPEN', 'LOCKED', 'FINISHED')
ORDER BY qsa.user_id, qs.created_at DESC;
