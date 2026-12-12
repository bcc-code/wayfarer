# GDPR erasure

A superadmin can erase a person on a GDPR request. The person's personal data
and all their activity are deleted, and their points are removed from every
leaderboard. The `users` row is kept as an anonymized **tombstone** with the
same `US…` id.

## Why a tombstone instead of `DELETE FROM users`

- **Foreign keys block a hard delete** for anyone who did admin work:
  - `user_roles.assigned_by` and `file_uploads.uploaded_by` are `RESTRICT`.
  - `quiz_sessions.created_by`, `quiz_session_access.granted_by` and
    `bulk_jobs.created_by` have no `ON DELETE`.
- **The leaderboard triggers need the user row.** The membership triggers
  (00081) and `apply_score_journal_delta` / the `score_journal` delete trigger
  (00079, 00101) read `users.church_id` and skip their work when the row is
  gone. Church boards would keep the person's points.

Once the row is anonymized, the remaining references (the admin columns above,
`bulk_jobs.input_params`, `push_notification_log.target_criteria`,
`teams.created_by_user_id`) no longer identify anyone.

## Entry points

| Where | What |
|---|---|
| Admin user page, "Faresone" section | `AdminGdprEraseDialog` for that user (superadmin only) |
| `/admin/maintenance/gdpr` | Lookup by Members id or person UUID. Also covers people with no user row. Never shows the name. |
| GraphQL `gdprErasurePreview(target)` | Counts per category. The superadmin check is in the resolver. |
| GraphQL `gdprEraseUser(input)` | `@requireRole(roles: ["superadmin"])`, checked again in the resolver |

**Confirmation** (`GdprEraseUserInput.confirmation`). The comparison ignores
case and runs of whitespace.
- userId target (the admin user page, where the name is already shown): the
  person's full name (`users.name`). Once erased, the user id instead.
- membersId or personUuid target (the maintenance lookup): the identifier
  itself. The preview returns `name: null` for these, even when a user row
  exists, so a lookup by id never discloses who the person is. The Members
  lookup for a person with no user row only supplies the person UUID; the
  Members name is not used.

## What happens (one transaction, `services/gdpr.Service.Erase`)

The order matters while the user row still exists.

1. `LockUserForErasure` (`SELECT … FOR UPDATE`). This also refuses a row that
   is already erased.
2. `ApplyUserLeaderboardQueue`: apply the user's deltas that are still queued
   in `leaderboard_apply_queue`. Otherwise step 3 would subtract points that
   were never added. If the worker has locked those rows, the `DELETE` waits
   for its commit.
3. `DeleteUserScoreJournal`: the AFTER DELETE trigger subtracts the points
   from the person, team, superteam and church boards.
4. Delete the memberships (`team_members`, `user_events`, `user_projects`).
   The triggers recount `member_count`; the user's points are already 0.
5. Delete these rows:
   - leftover person leaderboard rows
   - `user_achievements`
   - challenge completions and enrollments
   - content and streak progress
   - `quiz_submissions`, which cascades to `quiz_responses` (the free-text
     answers)
   - `quiz_session_access`
   - `user_consent_history`
   - `user_feedback`
   - push subscriptions and preferences
   - `auth_sessions`, which cascades to retired tokens
   - the user's own `user_roles` (roles they assigned to others stay)
6. Webhook logs:
   - Logs whose `request_payload.user.id` is this user are deleted.
   - Quiz-finished logs list results for many users, so only this user's
     entry is removed from `data.results`.
7. Identity-keyed rows, which have no foreign key and also exist for people
   with no user row:
   - `external_content_events` with `person_id` = the UUID
   - `pending_consent_events` with `members_id` = the UUID (that column holds
     the UUID as text) or the numeric members id
8. `AnonymizeUser`:
   - name and display_name become `Deleted user`
   - first, middle and last name become NULL
   - email becomes `deleted+<id>@invalid`
   - members_id becomes `deleted:<id>`
   - person_uuid becomes NULL
   - gender becomes UNKNOWN
   - birthdate becomes 1900-01-01
   - avatar_url and church_locked_until become NULL
   - `scrubbed_at` is set to now()
   - `church_id` stays, because it is NOT NULL
9. Insert a `gdpr_erasures` row (`GE…`): user_id, the original members_id and
   person_uuid, erased_by and created_at. This is the audit trail and the
   import suppression list.

After commit, the resolver adds the user to the token blocklist and clears
the whole cache. Erasure is rare, and the user appears in many cached lists
and boards.

## Afterwards

- **Access tokens.** They are stateless and live up to 7 days.
  `config.JWTConfig.Blocklist` is a `gdpr.ErasedUsers`: the set of user ids
  with `scrubbed_at`. Each instance reloads it every minute, and the instance
  that ran the erasure adds the id at once. `IsRevoked` checks it, so both
  requests and session refreshes of the old user get a 401.
- **Login.** The person can log in again. `findExistingUser` matches on
  person_uuid and members_id, both of which the tombstone no longer has, so a
  fresh, empty user is created.
- **Members import.** `MemberImportService` skips members ids and person UUIDs
  that are in `gdpr_erasures`, so the person is not re-created ahead of a
  login.
- **Sync cron.** `sync-user-data` only selects numeric `members_id`, so it
  skips the tombstone.
- **Admin UI.** `User.scrubbedAt` is set. The user page shows a "Slettet
  (GDPR)" notice and hides the erase section.

## Known leftovers and out of scope

- **Group boards keep `last_score_at`.** The `score_journal` delete trigger
  subtracts points but never moves a group's `last_score_at` back, so it may
  still show the time of the erased person's last score. That is not personal
  data. Points and member counts do match a full `regenerate_leaderboards()`
  (`e2e/gdpr_erase_test.go`).
- **Other instances' caches** expire by TTL (15 minutes), because there is no
  cross-instance invalidation. Their token blocklist catches up within a
  minute.
- **Outside the database:**
  - log lines shipped to VictoriaLogs, which age out with retention
  - payloads already delivered to webhook receivers
  - `webhook_logs.response_body`, if a receiver echoed the payload back
- **No hard delete of the tombstone.** `gdpr_erasures.user_id` is
  `ON DELETE SET NULL` in case one is ever added.

## Code

- Migration `00120_add_gdpr_erasures.sql`: `users.scrubbed_at`, `gdpr_erasures`
- `backend/internal/database/queries/gdpr.sql`
- `backend/internal/services/gdpr/`: `Service`, `ErasedUsers` (blocklist),
  mocks in `mocks/`
- `backend/internal/graph/api/gdpr.go` and `gql/gdpr.graphqls`
- `backend/internal/services/member_import.go`: suppression
- `frontend/layers/admin/app/components/admin/AdminGdprEraseDialog.vue`,
  `pages/admin/maintenance/gdpr.vue`, and the user page
- Tests: `services/gdpr/*_test.go`, `config_test.go` (blocklist),
  `e2e/gdpr_erase_test.go`
