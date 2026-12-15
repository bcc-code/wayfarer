# MAP_PIN quiz question ("Find the position in the temple")

A photo taken inside a 3D model of the temple is shown on a physical screen.
In the app, participants see a top-down map of the temple and drop a single
pin where they think the photo was taken. The pin is scored against the
correct answer, up to the question's maximum points.

Coordinates are covered in `quiz-map-pin-coordinates.md`.

## Model

`MAP_PIN` is a quiz question type, next to `PREDEFINED`, `FREE_TEXT`,
`NUMBER`, `JSON` and `ORDERING`. It reuses the quiz machinery: sessions
(OPEN while the group is at the screen; access can be granted per team),
`quiz_responses`, finalize and the QUIZ `score_journal` entry.

There is **one** question type with **two scoring modes**, because the
participant's interaction is identical in both — one pin on one map. Only the
correct-answer geometry and the scoring differ:

| Mode           | Correct answer                                      | Scoring                                                |
| -------------- | --------------------------------------------------- | ------------------------------------------------------ |
| `POINT_RADIUS` | One point + `fullPointsRadius` + `zeroPointsRadius` | Linear partial credit by distance                      |
| `POLYGON`      | An area drawn as an ordered list of vertices        | Binary: inside (or on the boundary) = max, outside = 0 |

- **The map** is `quiz_questions.map_image_url` (GraphQL: `mapImage`, written
  through `mapPin.imageUrl`), a column of its own since migration 00123. The
  question's `image_url` keeps the meaning it has on every other type: the
  picture shown above the question text, optional, and above the map here. Up
  to 00123 the map *was* `image_url`, which left a map question no way to show
  a picture of its own; that migration moves every stored map across.
- **Maximum points** is the existing `quiz_questions.points` (required, > 0).
- **The answer** is stored in `quiz_responses.map_position` (a `point`, whole
  pixels), in both modes; `json_response` stays NULL. A pin outside
  `[0, mapWidth] × [0, mapHeight]` is rejected. On `MAP_PIN` only
  `mapPosition` is accepted; other answer fields (including `jsonResponse`)
  are rejected, so `map_position` only ever holds a validated pin. Unlike the
  other types, which accept an empty answer on submit, `mapPosition` is
  required: there is no unanswered pin to score. `mapPosition` on any other
  type is rejected too. This holds for `submitQuizAnswer`, `updateQuizAnswer`
  and the M2M `createQuizSubmission`.
- **Reading it back**, `MapPinResponse` has `submittedPosition`, the gated
  `pointsEarned` and `distance` (computed on read from the cached question
  with `MapPinScore`, so there's one formula), and an always-null `isCorrect`
  and `settledBetMultiplier`. Every stored pin is read with
  `quizgrading.PointFromPG` (via `loaders.MapPinPosition`). A missing or
  non-finite pin is logged and `submittedPosition` fails to resolve: it is
  never shown as (0, 0), a pin nobody placed. The results page skips such a
  pin instead.
- **Errors.** Invalid input comes back as a `FieldValidationError` (formerly
  `BetValidationError`, still an alias) naming the input field, e.g.
  `mapPin.polygon[2]`, `mapPosition` or `textResponse`.
- **Individual answers.** Each participant pins and scores on their own. A
  team's score moves because team leaderboards average member points.
- **No betting.** `MAP_PIN` always has points, and points and betting are
  exclusive. The DB enforces `betting_enabled = false`.

## Storage

Migration 00119 adds nullable columns to `quiz_questions`:

| Column                                                 | Used by        |
| ------------------------------------------------------ | -------------- |
| `map_scoring_mode` (`POINT_RADIUS` / `POLYGON`)        | both           |
| `map_width`, `map_height` INT                          | both           |
| `map_target` POINT                                     | `POINT_RADIUS` |
| `map_full_points_radius`, `map_zero_points_radius` INT | `POINT_RADIUS` |
| `map_polygon` POINT[]                                  | `POLYGON`      |

and `quiz_responses.map_position` POINT for the pin, with
`quiz_responses_map_position_check` requiring whole numbers (or NULL).

Everything is whole pixels. Postgres's `point` is float8 underneath, so Go
converts to `int` as soon as a row is read (`quizgrading.PointFromPG`,
rounding; NaN or infinity is an error) and writes with `PointToPG`.

One CHECK (`quiz_questions_map_pin_check`) enforces that each row has exactly
the configuration it needs: every map column NULL for other question types;
mode, a positive size, `points > 0` and betting off for `MAP_PIN`; a
whole-pixel target in bounds and `0 <= full < zero` with no polygon for
`POINT_RADIUS`; a 3–100 element array with no target or radii for `POLYGON`.
Geometric validity (simple polygon, non-zero area) and each vertex being a
non-NULL whole-pixel point are enforced in Go: a CHECK can't loop over array
elements, and `point` has no equality operator for `array_position`.

A CHECK passes when its expression is NULL, so the constraint is wrapped in
`COALESCE(…, false)`; without it, a missing width or target would make a
comparison NULL and slip through. `e2e/map_pin_question_schema_test.go`
exercises the constraint and the update semantics directly against Postgres.

GraphQL takes the whole config as one `mapPin: MapPinConfigInput` on create
and update. On update it replaces all map columns at once (omitted = leave
alone), so switching modes clears the other mode's columns. Fields that belong
to the other mode are rejected, not ignored.

`quizgrading.MapPinColumns` converts between the config and the seven columns,
for the resolvers and the questions dataloader alike. The loaded config rides
along on `MapPinQuestion` (a gqlgen extra field), so the gated fields need no
second query. A `map_polygon` with a NULL or non-finite vertex is logged and the question
still loads without its polygon; `MapPinScore` rejects that config, so it can't
award points.

## Scoring

The pure functions live in `internal/services/quizgrading/mappin.go`.

**POINT_RADIUS**

```
d = hypot(x − tx, y − ty)
d <= full → points
d >= zero → 0
otherwise → round(points × (zero − d) / (zero − full))
```

`math.Round` because `points_earned` is `INT`. `full = 0` gives plain linear
falloff.

Rounding blurs both radii slightly. A pin just outside `fullPointsRadius`
can still round up to the maximum (`points = 100`, `full = 40`,
`zero = 200`: a pin at offset (40, 6) has `d ≈ 40.45` and gets
`round(99.72) = 100`), and a pin just inside
`zeroPointsRadius` can round down to 0. The radii mark where the exact
formula reaches max and 0. The awarded integer only matches them to within
half a point.

**POLYGON**

Max points when the pin is inside the polygon **or on its boundary** (an edge
or a vertex), otherwise 0. No partial points.

The test checks the boundary first — a pin exactly on an edge or vertex is
inside — then uses the crossing-number rule with half-open edges
(`(yi > y) != (yj > y)`), which handles a ray passing exactly through a vertex
and works for concave polygons.

**Exact.** With whole-pixel coordinates every geometric test (boundary,
duplicate vertices, touching edges, zero area, the crossing comparison) is
integer arithmetic in `int64`, with no tolerance. `MapPinMaxSize = 100000`
caps the map's width and height so cross products can't overflow. Only the
`POINT_RADIUS` distance (`hypot`) is a float.

**Where points are written.** `submitQuizAnswer`, `updateQuizAnswer` and the
M2M `createQuizSubmission` all go through one helper, `scoreQuizResponse`.
`MAP_PIN` is handled before the `IsGradable` short-circuit — without that, it
would silently score 0. `updateQuizAnswer` always writes the value, including
0, because `UpdateQuizResponse` keeps the old value on NULL (`COALESCE`).
`recordBetResult(s)` rejects `MAP_PIN` responses, so nothing else can
overwrite their points.

## Polygon validation

Applied on create and update, in this order:

1. One closing vertex equal to the first is stripped (the polygon is stored
   open).
2. 3 to 100 vertices.
3. All vertices inside `[0, mapWidth] × [0, mapHeight]`.
4. No duplicate vertices, adjacent or not.
5. Non-zero area (shoelace, exact).
6. Not self-intersecting: non-adjacent edges may not touch at all, and
   adjacent edges may not overlap (a backtracking spike). The first and last
   edges count as adjacent.

Clockwise and counter-clockwise are both accepted. Concave polygons are fine,
and so are collinear vertices in the middle of an edge.

## `is_correct` is always NULL

The point-radius task is "closer is better", with no strict right or wrong,
and both modes are scored by points, not a verdict. `MAP_PIN` is not gradable
(`quizgrading.IsGradable` is false), so `is_correct` is NULL, as for
FREE_TEXT, NUMBER and JSON. That is supported everywhere:

- `quiz_responses.is_correct` is nullable and `QuizResponse.isCorrect` is
  nullable in GraphQL.
- Bet settlement skips ungraded responses and only covers
  PREDEFINED/ORDERING.
- `correctCount` only exists on the predefined/ordering results types.

Frontend: review mode must not show a NULL verdict as "wrong".

## Visibility

Hidden values are removed by the backend, not just by the UI: no per-response
field tells a user how their pin scored while the session is OPEN.

**Known gap, shared with every question type.** `finalizeQuiz` works while the
session is OPEN and returns the submission's `score`, and
`resetQuizSessionSubmission` lets a user delete their own submission and start
again. Submit, finalize, read the score and reset is a probe: a few rounds
locate a POINT_RADIUS target, and each round tells whether a pin is inside a
POLYGON. Each finalize also writes a QUIZ score journal entry that the reset
doesn't remove. Not fixed here.

| Field                                           | Visible to                                                                                                  |
| ----------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `MapPinResponse.submittedPosition`              | The respondent and project managers (existing submission access checks)                                     |
| `MapPinResponse.pointsEarned`, `distance`       | Hidden from everyone while the submission's session is OPEN; visible from LOCKED (same rule as `isCorrect`) |
| `MapPinQuestion.correctPosition`, `correctArea` | Managers always; others only when their most recent accessible session is FINISHED                          |
| `scoringMode`, radii, map size                  | Everyone                                                                                                    |

`distance` is only set in `POINT_RADIUS` mode.

**Stricter than other question types.** `canRevealQuestionAnswers` reveals
correct answers to a user with _no_ accessible session, and `quiz.questions`
has no access check. For `MAP_PIN` that would let a team whose session hasn't
been created yet read the target, so the geometry stays hidden when the user
has no session. PREDEFINED/ORDERING have the same leak, as does
`pointsEarned` while OPEN on those types; both are separate issues.

**Running sessions.** LOCK each team's session as soon as the team has
played, and FINISH all sessions together at the end. Points are visible from
LOCKED, but the correct geometry only from FINISHED — finishing a session early
lets that team tell the others where the answer is.

## Changing a question after answers exist

Nothing regrades existing responses. To keep `points_earned` consistent, a
`MAP_PIN` question that already has responses rejects changes to `mapPin` and
`points`. Resending the stored values is not a change (compared after
normalizing, so a closing vertex doesn't count), so an admin form that saves the
whole question can still fix the question text.

To change the scoring after a test run, delete the question and add a new one,
as for replacing the answers of a PREDEFINED question; deleting it cascades to
its responses. `deleteQuizSession` only works on DRAFT sessions, which have no
answers, and `resetQuizSessionSubmission` only resets the caller's own
submission while the session is OPEN.

Swapping the map is locked with the geometry: every stored pin was placed on
the old map, and a new one of the same dimensions would silently move them all.
`checkMapPinUpdate` compares `mapPin.imageUrl` to the stored `map_image_url`
along with the geometry, so an unchanged resend of either does not lock — see
also the coordinates note.

## Results

`MapPinQuestionResults` (manager-only, like all of `quizResults`):

- `question` — the `MapPinQuestion`, with its mode, radii and correct
  geometry (not duplicated on the results type)
- `responseCount`
- `fullPointsCount` — responses where `points_earned == question.points`,
  the same rule in both modes. For `POLYGON` that is exactly the pins inside
  or on the boundary. For `POINT_RADIUS` it also includes pins slightly
  beyond `fullPointsRadius` that rounded up to the maximum (see Scoring).
  It is a count of awarded points, not of distances.
- `averagePoints`
- `averageDistance` — `POINT_RADIUS` only; null for `POLYGON`, where distance
  means nothing
- `pins` — position, points and (`POINT_RADIUS` only) distance for every
  response, in the order each answer was last changed (`answered_at`, then
  the response ID for a stable order)

Like every per-question result, it pools completed submissions only, across
all sessions and M2M imports. One query (`GetQuizMapPinResponses`) loads the
pins for the whole quiz; `buildMapPinResults` computes distances in Go with
`MapPinScore`, so the panel and the scoring use the same formula. A pin that
can't be decoded is skipped and logged rather than failing the page; the API
only stores valid pins, so that only happens to damaged data, and
`responseCount` (the same count as on every results type) then exceeds the
number of pins. The averages are null when there is nothing to average.

## Implementation steps

1. Docs (this note and the coordinates note)
2. `quizgrading`: scoring, point-in-polygon, validation + tests
3. Migration 00119 + `quiz_questions.sql`
4. GraphQL `MapPinQuestion`: create/update/read, rules, geometry gating
5. Answering: `mapPosition`, `MapPinResponse`, scoring helper, guards
6. `MapPinQuestionResults`, plus the remaining e2e checks (finalize and
   results). The e2e test `e2e/map_pin_questions_test.go` grew with steps 4–6
   instead of landing as a separate step 7.

7. Admin authoring: the type is offerable in the quiz editor, with a map
   editor for the target or the polygon, the geometry rules ported to TS for
   live feedback, and a fallback in the participant app so a MAP_PIN question
   is skippable instead of stuck.

## Frontend

### What exists

- **Authoring.** `QuizQuestionType.MapPin` is one of the types in
  `AdminQuizForm.vue`'s picker ("Kart"). `AdminQuizMapEditor.vue` places the
  target or draws the area on the map (`mapPin.imageUrl`, uploaded by the
  "Kartbilde" field; the question's own "Bilde" stays the picture above the
  text, as on every other type); the geometry rules are
  ported to `layers/admin/app/utils/mapPinGeometry.ts`, which mirrors
  `quizgrading/mappin.go` function for function so a bad area is reported
  while it is drawn rather than by the server on save.
  `quizSave.ts` sends `mapPin` for MAP_PIN questions only — the backend
  rejects it on every other type — and only the active mode's fields.
- **The preview.** `AdminQuizQuestionPreview.vue` renders MAP_PIN with
  `QuizMapPinQuestion` like every other type, read-only and with the geometry
  withheld — the question as a participant meets it, not the answer, which the
  map editor above it already shows. The heading gets the question's `image`
  and the map view its `mapImage`, the same split as the participant app.
- **Coordinates.** The editor's SVG `viewBox` is the forward transform, so the
  overlay needs no redraw on resize; only the inverse (click → natural pixel)
  is computed, reading the element's box at event time. There is no zoom or
  pan: the map is fitted to the dialog and numeric X/Y fields plus arrow-key
  nudging are the precision controls.
- **The map's size.** `mapWidth`/`mapHeight` are read from the map image's
  `naturalWidth`/`naturalHeight`, and written only when there is no stored
  size or when the organizer confirms a swapped image. That is what keeps
  reopening an answered question and saving it unchanged a non-change, which
  the backend's config lock compares against. A map of different dimensions
  raises a warning offering "Behold plasseringen" or "Plasser på nytt".
- **Withheld geometry.** `correctPosition`/`correctArea` are manager-gated but
  the quiz page only needs `projects:view`. A viewer without manage rights
  gets `geometryUnavailable`, which makes the editor read-only and omits
  `mapPin` from the save, so they can still fix a typo elsewhere instead of
  being unable to save the quiz at all.
- **Participants.** `QuizMapPinQuestion.vue` renders `mapImage` with pinch-zoom,
  pan and tap-to-place, and submits `mapPosition`. The transform lives in
  `layers/user/app/utils/mapPinViewport.ts` (pure, unit-tested) and the
  gestures in `useMapPinViewport.ts`. The frame takes the map's own aspect
  ratio so it has no letterbox bars; the SVG overlay is split in two, with the
  scoring rings in map space (they are map distances) and the pin in screen
  space (it must stay finger-sized at any zoom).
- **Reveal.** `correctPosition`/`correctArea` are drawn whenever the server
  sends them — it has already decided who may see them — gated additionally by
  the quiz's `revealCorrectAnswers`, the same gate `QuizPredefinedQuestion`
  uses. No verdict is ever rendered: `isCorrect` is null, and `QuizProgress`
  shows null as a neutral dot.
- **Review.** MAP_PIN is in the three typename allowlists and in
  `QuizReviewMode`, so a completed quiz shows it with the pin that was placed.
  Both dispatch chains end in `QuizUnsupportedQuestion`, which exposes an
  `actionState` with `isAnswerLocked: true` — without that the footer has no
  state to render and the participant is stuck.

### What remains

- `MapPinQuestionResults` in the admin results panel (it currently falls
  through to the "cannot be summarized" placeholder, and
  `quizResultsExport.ts` labels it "JSON") and the CSV export.
- Keyboard placement. The admin editor nudges with the arrow keys; the
  participant's map is pointer-only.
