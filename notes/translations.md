# Content translations (Phrase and EZTranslate)

Database content (projects, external links, events, challenges, achievements, quizzes,
consents) is translated
by an external translation management system. Static UI strings (`frontend/i18n/locales`) are
**not** part of this; they are synced separately.

Two providers exist side by side, both implementing `translations.TranslationsProvider`
(`backend/translations/service.go`):

| Provider    | Package                             | Webhook route                                |
| ----------- | ----------------------------------- | -------------------------------------------- |
| Phrase TMS  | `backend/translations/phrase`       | `POST /api/translations/webhook`             |
| EZTranslate | `backend/translations/eztranslate`  | `POST /api/translations/eztranslate/webhook` |

Each provider gets its own `translations.Service`. Webhooks of every enabled provider are live,
so in-flight Phrase jobs still import while exports already go to EZTranslate.
`TRANSLATIONS_PROVIDER` (`phrase` default, or `eztranslate`) picks which one the export endpoints
use. All routes are only registered when `TRANSLATIONS_EXPORT_KEY` is set.

## Shared flow

- **Export** (manual): `POST /api/translations/export/all` or `/export/:collection` with
  `X-Export-Key`. `Service.SendCollectionToTranslation` loads Norwegian source rows
  (`queries/translations_export.sql`), builds one `{ "<entityID>": <value JSON> }` file per
  collection and sends it unless its SHA1 matches `translation_hashes`.
  - Providers implementing `translations.HashNamespacer` store their hash as
    `<namespace>:<collection>` (EZTranslate: `eztranslate:quizzes`); Phrase keeps the plain
    collection name. This keeps one provider's hash from suppressing the other's first export.
- **Import** (webhook): provider returns `(collection, []TranslationData)`, then
  `Service.UpdateTranslations` upserts into the `*_translations` tables
  (`queries/translations_import.sql`, empty strings never overwrite).
  A nil collection means "ignored" → 200. `translations.ErrInvalidSignature` → 401.
  Any other error → 500 so the provider retries.

## EZTranslate

API docs: https://eztranslate.org/docs/api (spec: `/docs/api/openapi.yaml`).

- Auth: OAuth2 client credentials at `https://api.eztranslate.org/oauth/token`, 24h token,
  cached and refreshed on expiry or 401. 429s are retried using `Retry-After`.
- One **document** per collection, `external_id = <EZTRANSLATE_EXTERNAL_ID_PREFIX>:<collection>`,
  file and title `<collection>.json`, sent with a matching `Content-Type` (explicit map in
  `eztranslate/client.go`; the scratch image has no `/etc/mime.types`). First export uploads it
  (`POST /projects/{prj}/documents` with `target_langs`), later exports replace the source
  (`PUT /documents/{doc}/file`), and EZTranslate reopens the jobs itself. Both send
  `pretranslate=true`. A document whose title lacks the extension is renamed on export. `409 translation_in_progress` fails the export, so the
  hash isn't stored and the next export retries.
- Import: `job.completed` webhook (Standard Webhooks HMAC signature; secret see below)
  → download `GET /documents/{doc}/translations/{lang}` synchronously → upsert. No async table
  (unlike Phrase's `phrase_async_jobs`). Events for other projects, other prefixes, or unknown
  collections are ignored.
- Only the final step is imported. The number of workflow steps can differ per language, so
  there is no step number like Phrase's `WorkflowLevel == 3`. Instead the job status must be
  `completed` (every step done) both in the event payload and in the download's `X-Job-Status`
  header. The header is the job's current state, so a late event for a job that was reopened
  since is ignored; the next `job.completed` imports it.
- Language codes are passed through unchanged (no `nb`/`en_us` mapping like Phrase), so
  `EZTRANSLATE_TARGET_LANGUAGES` must use the same codes Wayfarer stores in `language_code`.
- Webhook signing secret: stored in the `settings` table under `eztranslate_webhook_secret`
  (`eztranslate/secrets.go`), written by `cmd/eztranslate-setup`. `EZTRANSLATE_WEBHOOK_SECRET`
  overrides it (local dev). The provider caches the stored secret for a minute and re-reads it
  once when a signature fails, so a rotation applies without restart. The row is visible to
  superadmins in `Query.settings`; that is accepted. It is not editable through `setSettings`.
- **Projects can't be created through the API yet** (`POST /projects` is planned). Create the
  project in the EZTranslate app and give the integration "Read and upload" access.

### Setup

1. Set `EZTRANSLATE_CLIENT_ID`, `EZTRANSLATE_CLIENT_SECRET`, `EZTRANSLATE_PROJECT_NAME` (or
   `EZTRANSLATE_PROJECT_ID`), `EZTRANSLATE_CALLBACK_URL`.
2. `cd backend && go run ./cmd/eztranslate-setup` (needs `DATABASE_URL`). It authenticates and
   finds the project, telling you how to create it if it is missing. It also checks upload
   access and target languages and creates the `job.completed` webhook if needed. It stores the
   signing secret in settings; if the webhook exists but no secret is stored, it rotates the
   secret (the old one stays valid 24h) and stores the new one. Then it sends a test event.
3. Set `EZTRANSLATE_PROJECT_ID`, `EZTRANSLATE_ENABLED=true`, and, when switching,
   `TRANSLATIONS_PROVIDER=eztranslate`.

### Open questions (verify against the live API)

- Upload file field: we send `files[]` (docs curl example); the spec schema says `files`.
- Does `job.completed` fire only once the job's status is `completed` (final step done)? The
  import double-checks the status, so an earlier event would be ignored rather than imported.
- Does replacing the source file keep completed segments (only changed ones reopened)?
