# External links

**Status:** done (backend, admin, participant app) · **Branch:** `feature/project-links`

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

`external_links` — `id` (`EL` prefix), `project_id` (`ON DELETE CASCADE`), `title`,
`description`, `url`, `image_url`, `sort_order`, timestamps. Index on
`(project_id, sort_order)`, which is how every read looks.

`external_link_translations` — `(external_link_id, language_code)` primary key, `title`,
`description`. Shaped like the other `*_translations` tables.

Two things worth knowing before changing it:

- **`sort_order` is deliberately not unique.** That is what lets `reorderExternalLinks`
  write the new positions in one pass. `quiz_questions` has `UNIQUE(quiz_id,
question_order)`, which is the only reason `quizReorderPasses` exists — do not copy it.
- **No `updated_at` trigger.** Both tables set `updated_at = now()` in their write
  queries, like `quiz_questions` and the other translation tables. Postgres has no
  `CREATE TRIGGER IF NOT EXISTS`, so a trigger would also make the migration
  non-re-runnable.

## API

`gql/external_links.graphqls`. Read path is `Project.externalLinks` only — there is no
`Query.externalLink`, and the same field serves the admin page and (eventually) the
participant app.

```graphql
type ExternalLink {
  id, title, description, url, sortOrder, createdAt, updatedAt
  image: Image            # resolved from image_url via resolveImageByURL
  translationStatus: [TranslationFieldStatus!]!
}
```

Mutations: `createExternalLink`, `updateExternalLink`, `deleteExternalLink`,
`reorderExternalLinks(projectId, linkIds)`, all
`@requireRole(roles: ["admin", "superadmin", "project_admin"])`. The directive is a
coarse global-role gate; the per-project check is `RoleService.CanManageProject` inside
each resolver, which is what keeps one project's admin out of another's links.
`reorderExternalLinks` additionally verifies every id belongs to the given project.

Images follow the house rule: output is `image: Image`, input is `imageUrl: String`, and
the URL is stored as a plain string that `file_uploads` is joined against at read time for
width/height/blurhash.

**Clearing an optional field.** Every `UpdateExternalLinkInput` field is optional, so
`null` and "not sent" arrive identically. An explicitly sent **empty string** for
`description` or `imageUrl` means clear; the resolver maps it to the SQL `@cleardescription`
/ `@clearimage` flags. The admin form relies on this — `AdminFileUpload` clears to `null`
and the page submits `''`.

`url` is validated to be `http`/`https` with a host, in the resolver and again in the admin
form. The link is rendered as an anchor in the participant app, where a `javascript:` or
`data:` href would be a script injection.

## Translations

Collection `external_links`, registered in `backend/translations/service.go` alongside the
others. Only `title` and `description` are translated — `url` and `image_url` are the same
in every language. Read-time merging goes through the shared `TranslationLoader` under
entity type `"external_link"`; `Project.externalLinks` applies them in one batch
(`applyTranslationsToExternalLinks`).

Export: `POST /api/translations/export/external_links` with `X-Export-Key`.

## Project export / import

`external_links` (with `image_url` as an image column) and `external_link_translations`
are in the bundle registry (`projectbundle.Tables`), right after the project's own
translations. Importing wipes them through the `ON DELETE CASCADE` from `projects`, so
`WipeProject` needs no extra step. See `notes/project-export-import.md`.

## Admin UI

`/admin/projects/:projectId/links` — a "Lenker" entry in `PROJECT_NAV`, a drag-to-reorder
list, add and edit in a `UModal` holding `AdminExternalLinkForm`. Each modal save hits the
server directly; there is no parent form to piggyback on, since each link is its own row.
Reordering is one bulk `reorderExternalLinks` call, and a failure refetches the list with
`network-only` to restore the server's order.

No i18n keys — hardcoded Norwegian is the settled end state for the project admin panel.
`AdminTranslatableFormField` on title and description is a different thing: it surfaces
_content_ translation coverage.

## Participant app

`ProfileLinks.vue` (`layers/user/app/components/profile/`) renders one `DesignPanel` with
a row per link — thumbnail, title, description, and a diagonal arrow — below the project
card on the front page. The links come from `myCurrentProject.externalLinks` in the ProfilePage
query, so they cost one batched, cached dataloader call and none of the expensive
per-project fields the front-page performance report warns about.

Two things that look like style choices but are not:

- **The row divider sits on the content column, not across the panel.** A link may have no
  image, and a panel-wide rule would then start in a different place on each row.
- **The row affordance is `IconExternalLink` at `size-5`**, and that is now the app-wide
  rule for a link that leaves Wayfarer: the external-link rows, the privacy-policy row in
  `settings/index.vue`, and the "go to consent" button in `ConsentCard.vue` all use it,
  while `IconChevronRight` means the destination stays in the app. `size-5` rather than
  the chevron's `size-6` because this glyph fills its whole box, where a chevron fills
  about half — matched box sizes would not be matched visual weights.

  Two alternatives were tried and dropped on the way, worth not repeating: a chevron
  rotated `-45deg` reads as a **corner bracket** (a chevron is two arms meeting at a
  vertex, so rotating it just leaves them axis-aligned — a diagonal arrow needs a shaft
  to read as a direction), and a purpose-drawn stroked `IconArrowUpRight`.

  The one external link with no icon at all is the external-challenge CTA in
  `ChallengeCard.vue`, whose button is shared with the internal case.

- **Thumbnails are `rounded-thumbnail` (12px), a radius token added for them.** Every
  other radius in `main.css` is surface-scale; the smallest, `--radius-button-small` at
  18px, is nearly half of a 44px tile and renders it as a circle — which reads as an
  avatar rather than a logo. They also carry a `border-border-default` hairline, the same
  translucent token as the row dividers, so a dark logo does not dissolve into the card.

Row padding is `py-4`, which is the feedback card's inset — the two cards are adjacent, so
a tighter rhythm on one of them shows.

**The front page stacks its cards at `space-y-medium` (16px), not the `list-section-gap`
(8px) every other page uses.** The feedback card used to carry a lone `pt-small` on top,
which made the gap above a new card 8px and the gap below it 16px. One rhythm for the
whole stack fixes that, and 8px proved too tight for cards this tall — 16px is what the
project-to-feedback gap had always been in practice.

## The Hebrews button is gone

`ProfileProjectCard.vue` no longer renders the hardcoded companion button, and
`layers/user/app/utils/companion.ts` and its unit test are deleted. **A Hebrews link now
has to exist as an external link**, or there will be no Hebrews link at all — the old button
was date-gated to 2027-01-01 and had not appeared yet when it was removed.

The `goToHebrewsCompanion` and `goToHiddenTreasures` i18n keys are removed from every
locale: a front-page link to either now comes from an external link, whose title is
translated as content. `hiddentreasures.ts` is untouched and still unrendered.
