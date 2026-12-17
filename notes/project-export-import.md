# Project export / import

**Status:** Implemented
**Branch:** `feature/project-export-import`

Superadmins can download a project's authored content as a self-contained zip
(images included) and import it on another instance. The import **wipes the
project with the same id** on the target and replaces it. Typical use: copy a
prod project to staging or local to test against real content.

## What is in a bundle

Content only. The registry is `backend/internal/services/projectbundle/tables.go`
(`Tables`, in insert order):

- projects, external links, events, challenges, quizzes (+ questions, predefined answers),
  achievements and all their subtype/item tables, leaderboard_configs,
  webhooks, project-scoped consents, and the `*_translations` of all of them.
- `external_content` (+ translations) referenced by content/streak achievement
  items. These are **global** (no project_id, synced from SSF): on import an
  existing row with the same `(plan_id, task_id)` is reused and the items are
  pointed at it; otherwise the bundle's row is inserted.

Not included (listed in `RuntimeTables`): users and anything per user, scores,
leaderboards, quiz sessions/submissions/responses, consent history, feedback,
bulk jobs, push/auth data, **teams and super teams** (decision: users create
teams at runtime), churches, settings, global consents.

Deliberate changes:

- Webhook `secret` is never exported; imported webhooks are `active = false`
  so a staging copy never calls real endpoints.
- Leaderboard filters: `teamId`/`superTeamId` are stripped **at export**
  (teams are runtime data and are not in the bundle), with a manifest warning.
  `churchId` is carried as the church's Members `external_id`
  (`manifest.churches`) and mapped to the target's church; unknown churches are
  dropped with a warning on import.
- `challenges.plugin_data` is free-form plugin JSON and is exported as-is; every
  challenge that has it gets a manifest warning to check it before sharing.
- Webhook URLs travel unchanged. Accepted.

## Format

```
manifest.json   formatVersion, schemaVersion (goose), projectId/name, exportedAt,
                sourceUrl, churches, images[{url,file,filename,mimeType,...}],
                counts, warnings
data.json       { "<table>": [ <row as to_jsonb> ... ] }
images/<sha256>.<ext>
```

Rows are copied generically: export is `SELECT to_jsonb(t) … WHERE <scope>`,
import is `INSERT INTO t SELECT * FROM jsonb_populate_recordset(NULL::t, $1)`.
New columns therefore travel without code changes. Numbers are decoded with
`UseNumber` so DECIMALs round-trip exactly; `POINT`/`POINT[]` (map pin
questions) round-trip through their text form (covered by e2e).

**The import requires the same goose schema version on both sides.** Deploy
the same release before moving bundles.

## Images

**The import never reads image files; images keep their URLs.** Both
instances can load the same CDN URLs, so there is nothing to copy. (Bundles
used to carry the files and be re-uploaded on import; that made them larger
than Cloud Run's 32 MiB HTTP/1 request limit, which answers 413.)

Export lists every image the content uses in `manifest.images`: the values of
image columns (`projects.logo_url/banner_url`, `challenges.image_url`,
`quizzes.image_url`, `quiz_questions.image_url/map_image_url`,
`achievements.image_pending/image_completed`) plus URLs in text fields (HTML
descriptions, rules, plugin_data) that are rows in `file_uploads`. Each entry
carries that upload's metadata: filename, type, size, width/height, blurhash.
URLs with no `file_uploads` row are not listed.

Import registers each listed URL in `file_uploads` (uploader: the importing
superadmin) where the target has no row for it yet, so the image metadata
loader resolves dimensions and blurhash there too. The row's
`stored_filename` is the URL's last path segment; no object exists in the
target's bucket.

Export has an off-by-default **"Ta med bilder"** option (`?images=true`) that
also downloads the files into `images/<sha256>.<ext>`, for archiving. Such a
zip is much larger and may not pass the 32 MiB limit on Cloud Run.

## Import procedure (one transaction)

1. Refuse in production: `projectbundle.IsProduction` matches `production` or
   `prod`, case- and whitespace-insensitive. The handler returns 403
   `code: PRODUCTION` before authentication or reading the body, and the
   importer (the only caller of the wipe) refuses again. **The guard relies on
   prod setting `ENVIRONMENT`**: it defaults to `development` when unset.
   Replacing a project deliberately deletes everything about it on the target,
   consent history included; that is why it never runs in production.
2. Validate the bundle: format version, known tables only, exactly one project
   row matching the manifest, every `project_id` equal to it.
3. Schema version must match.
4. Sanitise webhooks.
5. In the transaction: wipe the project if it exists, resolve external content,
   remap leaderboard filters, check conflicts, insert all tables, verify
   that each table's in-scope row count equals what was inserted (catches rows
   that would attach to something outside the project), register image URLs.
6. Commit (or roll back for `?dryRun=true`), then the server clears the whole
   cache and sends the Firestore `current_project`/`challenges` nudges.

### Wipe order (`WipeProject`)

`DELETE FROM projects` cascades almost everything, except:

| Blocker | Why | Handled by |
| --- | --- | --- |
| `consents.project_id` ON DELETE RESTRICT | | delete project consents first… |
| `user_consent_history.consent_id` RESTRICT | | …after their history |
| `bulk_jobs.project_id` no action | | delete first |
| `score_journal` DELETE trigger upserts leaderboard rows | would recreate rows for a deleted project | delete score_journal while the project still exists |
| `leaderboard_apply_queue` has no FK | stale rows break the drain worker | delete explicitly |

### Conflicts

After the wipe, any bundle id that still exists in its table belongs to
another project and aborts the import (409). Also checked: consent
`(key, version)` and `challenges.plugin_challenge_id`, both globally unique.

## Endpoints

| Route | Notes |
| --- | --- |
| `GET /api/admin/projects/:projectId/export[?images=true]` | superadmin; zip download, allowed in prod |
| `POST /api/admin/projects/import[?dryRun=true]` | superadmin; multipart `file`; refused in prod; JSON `{result, manifest}` |

Both use `middleware.JWTAuth` and check superadmin against the DB
(`RoleService.IsSuperAdmin`). They extend the connection's read/write
deadlines to 30 minutes and run detached from request cancellation.
`PROJECT_IMPORT_MAX_BYTES` caps the upload (default 500 MB). On Cloud Run the
platform caps HTTP/1 request bodies at 32 MiB first. A reverse proxy
in front may have its own body limit.

Errors: 400 invalid bundle / schema mismatch, 403 production or not
superadmin, 409 conflict, 500 otherwise.

## Frontend

- Project overview (`/admin/projects/:id`): "Eksporter prosjekt" button,
  shown with `canManageSettings` (superadmin). It opens a dialog with the
  "Ta med bilder" checkbox (off, with a note that images are not needed for
  import). `useProjectBundle().exportProject`.
- `/admin/maintenance/project-import`: choose a zip, a dry run runs
  automatically and shows project, new vs replace, counts and warnings; the
  import itself needs confirmation.

## Code

| File | Role |
| --- | --- |
| `backend/internal/services/projectbundle/tables.go` | registry (content + runtime lists) |
| `…/bundle.go` | zip format, limits, validation |
| `…/export.go` | exporter, HTTP image fetcher |
| `…/import.go` | importer |
| `…/rewrite.go` | URL rewrite, filter remap |
| `…/store.go` | pgx/sqlc store, wipe |
| `backend/internal/database/queries/project_bundle.sql` | fixed queries |
| `backend/internal/handlers/project_bundle.go` | REST handlers |
| `backend/e2e/project_bundle_test.go` | round trip over seeded data + registry guard |

**Adding a table:** `TestProjectBundleRegistryCoversSchema` fails until the new
table is listed in `Tables` (with a scope, in FK order) or `RuntimeTables`.
