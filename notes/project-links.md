# Project links

**Status:** backend + admin done; user-facing rendering not started · **Branch:** `feature/project-links`

Admin-managed links shown on a project's front page: **title** (required),
**description** (optional), **url** (required), **image** (optional), in an order the
admin sets.

## Why a table

The one link the app had was hardcoded: `layers/user/app/utils/companion.ts` holds the
Hebrews Companion URL and a date gate (`2027-01-01`, so it is still invisible), rendered
as a primary button in `ProfileProjectCard.vue`. A second dormant one of the same shape
sits in `utils/hiddentreasures.ts`. Every project that wanted a link needed a code change.

One row per link, keyed to the project, rather than a JSON blob on `projects`: it gives
the translation pipeline a stable id per link to key titles and descriptions to, which a
blob cannot.

## Schema (migration 00124)

`project_links` — `id` (`PL` prefix), `project_id` (`ON DELETE CASCADE`), `title`,
`description`, `url`, `image_url`, `sort_order`, timestamps. Index on
`(project_id, sort_order)`, which is how every read looks.

`project_link_translations` — `(project_link_id, language_code)` primary key, `title`,
`description`. Shaped like the other `*_translations` tables.

Two things worth knowing before changing it:

- **`sort_order` is deliberately not unique.** That is what lets `reorderProjectLinks`
  write the new positions in one pass. `quiz_questions` has `UNIQUE(quiz_id,
question_order)`, which is the only reason `quizReorderPasses` exists — do not copy it.
- **No `updated_at` trigger.** Both tables set `updated_at = now()` in their write
  queries, like `quiz_questions` and the other translation tables. Postgres has no
  `CREATE TRIGGER IF NOT EXISTS`, so a trigger would also make the migration
  non-re-runnable.

## API

`gql/project_links.graphqls`. Read path is `Project.links` only — there is no
`Query.projectLink`, and the same field serves the admin page and (eventually) the
participant app.

```graphql
type ProjectLink {
  id, title, description, url, sortOrder, createdAt, updatedAt
  image: Image            # resolved from image_url via resolveImageByURL
  translationStatus: [TranslationFieldStatus!]!
}
```

Mutations: `createProjectLink`, `updateProjectLink`, `deleteProjectLink`,
`reorderProjectLinks(projectId, linkIds)`, all
`@requireRole(roles: ["admin", "superadmin", "project_admin"])`. The directive is a
coarse global-role gate; the per-project check is `RoleService.CanManageProject` inside
each resolver, which is what keeps one project's admin out of another's links.
`reorderProjectLinks` additionally verifies every id belongs to the given project.

Images follow the house rule: output is `image: Image`, input is `imageUrl: String`, and
the URL is stored as a plain string that `file_uploads` is joined against at read time for
width/height/blurhash.

**Clearing an optional field.** Every `UpdateProjectLinkInput` field is optional, so
`null` and "not sent" arrive identically. An explicitly sent **empty string** for
`description` or `imageUrl` means clear; the resolver maps it to the SQL `@cleardescription`
/ `@clearimage` flags. The admin form relies on this — `AdminFileUpload` clears to `null`
and the page submits `''`.

`url` is validated to be `http`/`https` with a host, in the resolver and again in the admin
form. The link is rendered as an anchor in the participant app, where a `javascript:` or
`data:` href would be a script injection.

## Translations

Collection `project_links`, registered in `backend/translations/service.go` alongside the
others. Only `title` and `description` are translated — `url` and `image_url` are the same
in every language. Read-time merging goes through the shared `TranslationLoader` under
entity type `"project_link"`; `Project.links` applies them in one batch
(`applyTranslationsToProjectLinks`).

Export: `POST /api/translations/export/project_links` with `X-Export-Key`.

## Admin UI

`/admin/projects/:projectId/links` — a "Lenker" entry in `PROJECT_NAV`, a drag-to-reorder
list, add and edit in a `UModal` holding `AdminProjectLinkForm`. Each modal save hits the
server directly; there is no parent form to piggyback on, since each link is its own row.
Reordering is one bulk `reorderProjectLinks` call, and a failure refetches the list with
`network-only` to restore the server's order.

No i18n keys — hardcoded Norwegian is the settled end state for the project admin panel.
`AdminTranslatableFormField` on title and description is a different thing: it surfaces
_content_ translation coverage.

## Not done

The participant-facing rendering. The Hebrews button is untouched and still hardcoded;
replacing it with rendered project links waits on the design.
