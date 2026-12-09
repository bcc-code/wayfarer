-- GDPR erasure queries (notes/gdpr-erasure.md).
-- EraseUser runs these in one transaction, in the order of the file, while the
-- user row still exists: the leaderboard triggers need it.
-- (Member import suppression reads gdpr_erasures in services/member_import.go.)

-- name: GetUserForErasureByID :one
SELECT id, members_id, person_uuid, name, scrubbed_at
FROM users
WHERE id = @id::char(28);

-- name: GetUserForErasureByMembersID :one
SELECT id, members_id, person_uuid, name, scrubbed_at
FROM users
WHERE members_id = @members_id::text;

-- name: GetUserForErasureByPersonUUID :one
SELECT id, members_id, person_uuid, name, scrubbed_at
FROM users
WHERE person_uuid = @person_uuid::uuid;

-- name: LockUserForErasure :one
-- Serializes concurrent erasures of the same user, and blocks writes that
-- take a key-share lock on the row (inserts into tables referencing it).
SELECT id, scrubbed_at
FROM users
WHERE id = @id::char(28)
FOR UPDATE;

-- name: GetGdprErasureByIdentifiers :one
-- The most recent erasure matching any given identifier. Empty / NULL
-- arguments match nothing.
SELECT id, user_id, members_id, person_uuid, erased_by, created_at
FROM gdpr_erasures
WHERE (@user_id::text <> '' AND user_id = @user_id::char(28))
   OR (@members_id::text <> '' AND members_id = @members_id::text)
   OR (@person_uuid::uuid IS NOT NULL AND person_uuid = @person_uuid::uuid)
ORDER BY created_at DESC
LIMIT 1;

-- name: CountUserErasureData :one
-- Per-category row counts for the erasure preview. user_id may be '' (no
-- user row), person_uuid may be NULL, members_id may be ''.
SELECT
    (SELECT count(*) FROM score_journal sj WHERE sj.user_id = @user_id::char(28))::bigint AS score_entries,
    (SELECT COALESCE(sum(sj.points), 0) FROM score_journal sj WHERE sj.user_id = @user_id::char(28))::bigint AS total_points,
    (SELECT count(*) FROM user_achievements ua WHERE ua.user_id = @user_id::char(28))::bigint AS achievements,
    ((SELECT count(*) FROM user_challenge_completions c WHERE c.user_id = @user_id::char(28))
     + (SELECT count(*) FROM user_challenge_enrollments e WHERE e.user_id = @user_id::char(28)))::bigint AS challenge_records,
    ((SELECT count(*) FROM team_members tm WHERE tm.user_id = @user_id::char(28))
     + (SELECT count(*) FROM user_projects up WHERE up.user_id = @user_id::char(28))
     + (SELECT count(*) FROM user_events ue WHERE ue.user_id = @user_id::char(28)))::bigint AS memberships,
    ((SELECT count(*) FROM user_content_progress cp WHERE cp.user_id = @user_id::char(28))
     + (SELECT count(*) FROM user_streak_progress sp WHERE sp.user_id = @user_id::char(28)))::bigint AS progress_records,
    ((SELECT count(*) FROM quiz_submissions qs WHERE qs.user_id = @user_id::char(28))
     + (SELECT count(*) FROM quiz_session_access qa WHERE qa.user_id = @user_id::char(28)))::bigint AS quiz_records,
    (SELECT count(*) FROM user_consent_history ch WHERE ch.user_id = @user_id::char(28))::bigint AS consent_records,
    (SELECT count(*) FROM user_feedback f WHERE f.user_id = @user_id::char(28))::bigint AS feedback,
    ((SELECT count(*) FROM push_subscriptions ps WHERE ps.user_id = @user_id::char(28))
     + (SELECT count(*) FROM push_notification_preferences pp WHERE pp.user_id = @user_id::char(28)))::bigint AS push_records,
    (SELECT count(*) FROM auth_sessions s WHERE s.user_id = @user_id::char(28))::bigint AS auth_sessions,
    (SELECT count(*) FROM user_roles r WHERE r.user_id = @user_id::char(28))::bigint AS roles,
    (SELECT count(*) FROM external_content_events ece
     WHERE @person_uuid::uuid IS NOT NULL AND ece.person_id = @person_uuid::uuid)::bigint AS content_events,
    (SELECT count(*) FROM pending_consent_events pce
     WHERE (@person_uuid_text::text <> '' AND pce.members_id = @person_uuid_text::text)
        OR (@members_id::text <> '' AND pce.members_id = @members_id::text))::bigint AS pending_consent_events,
    (SELECT count(*) FROM webhook_logs wl
     WHERE @user_id::text <> ''
       AND (wl.request_payload->'user'->>'id' = @user_id::text
            OR wl.request_payload->'data'->'results' @> jsonb_build_array(jsonb_build_object('user_id', @user_id::text))))::bigint AS webhook_logs;

-- name: ApplyUserLeaderboardQueue :one
-- Applies the user's queued (not yet applied) score deltas now, so deleting
-- their score_journal rows below subtracts only points that were added. A
-- worker holding some of these rows makes the DELETE wait for its commit; the
-- rows are then gone and are not applied twice.
WITH q AS (
    DELETE FROM leaderboard_apply_queue
    WHERE user_id = @user_id::char(28)
    RETURNING id, user_id, project_id, event_id, points_delta, score_at
)
SELECT count(*)::bigint
FROM (
    SELECT apply_score_journal_delta(q.user_id, q.project_id, q.event_id, q.points_delta, q.score_at)
    FROM q
) applied;

-- name: GetUserScoreScopes :many
-- Projects and events the user scored in, for leaderboard cache invalidation.
SELECT DISTINCT project_id, event_id
FROM score_journal
WHERE user_id = @user_id::char(28);

-- name: DeleteUserScoreJournal :execrows
-- AFTER DELETE trigger subtracts each row from the person, team, superteam
-- and church boards. Must run before the memberships go.
DELETE FROM score_journal WHERE user_id = @user_id::char(28);

-- name: DeleteUserTeamMemberships :execrows
DELETE FROM team_members WHERE user_id = @user_id::char(28);

-- name: DeleteUserEventMemberships :execrows
DELETE FROM user_events WHERE user_id = @user_id::char(28);

-- name: DeleteUserProjectMemberships :execrows
DELETE FROM user_projects WHERE user_id = @user_id::char(28);

-- name: DeleteUserLeaderboardPersonRows :one
WITH p AS (
    DELETE FROM leaderboard_project_persons WHERE user_id = @user_id::char(28) RETURNING 1
), e AS (
    DELETE FROM leaderboard_event_persons WHERE user_id = @user_id::char(28) RETURNING 1
)
SELECT ((SELECT count(*) FROM p) + (SELECT count(*) FROM e))::bigint AS deleted;

-- name: DeleteUserAchievementsForErasure :execrows
DELETE FROM user_achievements WHERE user_id = @user_id::char(28);

-- name: DeleteUserChallengeCompletionsForErasure :execrows
DELETE FROM user_challenge_completions WHERE user_id = @user_id::char(28);

-- name: DeleteUserChallengeEnrollmentsForErasure :execrows
DELETE FROM user_challenge_enrollments WHERE user_id = @user_id::char(28);

-- name: DeleteUserContentProgressForErasure :execrows
DELETE FROM user_content_progress WHERE user_id = @user_id::char(28);

-- name: DeleteUserStreakProgressForErasure :execrows
DELETE FROM user_streak_progress WHERE user_id = @user_id::char(28);

-- name: DeleteUserQuizSubmissionsForErasure :execrows
-- Cascades to quiz_responses (the free-text answers).
DELETE FROM quiz_submissions WHERE user_id = @user_id::char(28);

-- name: DeleteUserQuizSessionAccessForErasure :execrows
DELETE FROM quiz_session_access WHERE user_id = @user_id::char(28);

-- name: DeleteUserConsentHistoryForErasure :execrows
DELETE FROM user_consent_history WHERE user_id = @user_id::char(28);

-- name: DeleteUserFeedbackForErasure :execrows
DELETE FROM user_feedback WHERE user_id = @user_id::char(28);

-- name: DeleteUserPushSubscriptionsForErasure :execrows
DELETE FROM push_subscriptions WHERE user_id = @user_id::char(28);

-- name: DeleteUserPushPreferencesForErasure :execrows
DELETE FROM push_notification_preferences WHERE user_id = @user_id::char(28);

-- name: DeleteUserAuthSessionsForErasure :execrows
-- Cascades to auth_session_retired_tokens.
DELETE FROM auth_sessions WHERE user_id = @user_id::char(28);

-- name: DeleteUserRolesForErasure :execrows
-- Only roles held by the user. Roles they assigned to others keep
-- assigned_by pointing at the tombstone.
DELETE FROM user_roles WHERE user_id = @user_id::char(28);

-- name: DeleteExternalContentEventsByPersonUUID :execrows
DELETE FROM external_content_events WHERE person_id = @person_uuid::uuid;

-- name: DeletePendingConsentEventsForErasure :execrows
-- pending_consent_events.members_id holds the person UUID as text (see
-- handlers/auth.go); the numeric members id is matched too, for safety.
DELETE FROM pending_consent_events
WHERE (@person_uuid_text::text <> '' AND members_id = @person_uuid_text::text)
   OR (@members_id::text <> '' AND members_id = @members_id::text);

-- name: DeleteUserWebhookLogs :execrows
-- Logs of events about this one user (payload.user).
DELETE FROM webhook_logs
WHERE request_payload->'user'->>'id' = @user_id::text;

-- name: StripUserFromWebhookLogResults :execrows
-- Quiz-finished logs list results for many users: drop only this user's entry.
UPDATE webhook_logs
SET request_payload = jsonb_set(
    request_payload,
    '{data,results}',
    COALESCE((
        SELECT jsonb_agg(r)
        FROM jsonb_array_elements(request_payload->'data'->'results') r
        WHERE r->>'user_id' IS DISTINCT FROM @user_id::text
    ), '[]'::jsonb)
)
WHERE request_payload->'data'->'results' @> jsonb_build_array(jsonb_build_object('user_id', @user_id::text));

-- name: AnonymizeUser :exec
-- Turns the row into a tombstone. members_id becomes non-numeric, so the
-- Members sync cron skips it; person_uuid is cleared, so a new login creates
-- a fresh user. church_id is NOT NULL and stays.
UPDATE users
SET name = 'Deleted user',
    display_name = 'Deleted user',
    first_name = NULL,
    middle_name = NULL,
    last_name = NULL,
    email = 'deleted+' || id || '@invalid',
    members_id = 'deleted:' || id,
    person_uuid = NULL,
    gender = 'UNKNOWN',
    birthdate = DATE '1900-01-01',
    avatar_url = NULL,
    church_locked_until = NULL,
    scrubbed_at = now()
WHERE id = @id::char(28);

-- name: CreateGdprErasure :one
INSERT INTO gdpr_erasures (id, user_id, members_id, person_uuid, erased_by)
VALUES (@id::char(28), sqlc.narg('user_id')::char(28), sqlc.narg('members_id')::text, sqlc.narg('person_uuid')::uuid, sqlc.narg('erased_by')::char(28))
RETURNING id, user_id, members_id, person_uuid, erased_by, created_at;

-- name: ListErasedUserIDs :many
-- Tombstone users, for the access-token blocklist.
SELECT id FROM users WHERE scrubbed_at IS NOT NULL;
