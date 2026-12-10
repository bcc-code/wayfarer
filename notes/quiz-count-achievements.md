# Quiz count achievements (`QuizCountAchievement`)

An achievement a user earns by finalizing **X quizzes from a list the admin
picks** ("Definere x antall quizer gjennomført"). The single-quiz
`QuizAchievement` is a separate type and works as before.

## Rules

| Rule | Behaviour |
| --- | --- |
| Which quizzes count | The admin's list (`quizIds`), all in the achievement's project |
| How many | `requiredCount`, 1..list length |
| When a quiz counts | When the user's submission is **finalized** (`finalizeQuiz`, or M2M `createQuizSubmission` with `completedAt`) |
| Score | Doesn't matter: any finalized submission counts |
| Auto-submitted submissions | **Don't count** (session closed before the user finalized) |
| Retakes | A quiz counts **once** per user, however often it's finalized |
| Who earns it | Users only (no team / super-team awards) |
| Existing qualifiers | Awarded right away on create and on update (**backfill**), with push notification |
| Deleted quiz | Drops out of the list (also when its challenge is deleted); the threshold is capped at the list size |
| Editing | Never revokes an award. Only changed criteria are validated, so a list shrunk by deletes stays editable |

### Qualifying submission

One definition, used by live awarding, backfill and progress:

```sql
completed_at IS NOT NULL AND NOT auto_submitted
```

### Effective threshold

`LEAST(required_count, number of quizzes still in the list)`. **0 never awards**:
if every listed quiz is deleted the achievement can't be earned until an admin
edits it. The API exposes it as `totalItems`.

### Progress

`completedItemCount = min(qualifying quizzes from the list, totalItems)`, so a
user with 5 qualifying quizzes on a "3 of 5" achievement shows 3/3, not 5/3.

## API (`gql/achievements.graphqls`)

- `type QuizCountAchievement implements Achievement`, with `quizzes`,
  `requiredCount`, `totalItems`, `completedItemCount`.
  `totalItems` / `completedItemCount` have the same meaning as on
  Content/Streak, so the user app shows progress with the existing
  `AchievementDetails.vue` ("{completed} av {total}").
- `createQuizCountAchievement(input)`, `updateQuizCountAchievement(id, input)`:
  admin. `quizIds` on update replaces the whole list.
- `recalculateQuizCountAchievements(projectId, achievementId, force)`: re-runs
  the backfill; same shape as `recalculateContentAchievements`.
- Part of the `ScoreSource` union (`gql/scoring.graphqls`).
- Delete, reorder, generic `updateAchievement` and the `achievement(s)` queries
  work through the interface.

## Admin UI

- Type "Antall quizer" in `AdminAchievementTypeSelector`; criteria in
  `AdminQuizCountSelector` (multi-select of the project's quizzes, required
  count capped at the picked list).
- The edit page caps a stored `requiredCount` at the quizzes still listed, so a
  list shrunk by deletes saves without a validation error.
- Not supported yet: the admin progress check on a user's achievements
  (`admin_achievement_check.go`) only handles content and streak achievements.

## Data model

- `achievements.achievement_type = 'QUIZ_COUNT'`.
- `quiz_count_achievements(achievement_id, required_count)`.
- `quiz_count_achievement_quizzes(achievement_id, quiz_id, sort_order)`; both
  foreign keys cascade, so deleting a quiz removes it from every list.
- Partial index `quiz_submissions(user_id, quiz_id) WHERE completed_at IS NOT NULL AND NOT auto_submitted`
  for the counting queries.

## Awarding

- **Live**: `FinalizeQuiz` and M2M `CreateQuizSubmission` check the count
  achievements that list the quiz (`quizcount.CheckAndAward`), inside the same
  transaction as the submission, and award idempotently. An award failure rolls
  the whole submission back. `FinalizeQuiz` includes these awards in its push,
  Firebase notify and the `quizFinalized` webhook's `achievementsAwarded`; the
  M2M path sends push and Firebase notify.
- **Backfill**: `createQuizCountAchievement`, `updateQuizCountAchievement` and
  `recalculateQuizCountAchievements` award every user who already qualifies in
  one `AwardUserAchievementsBatch` insert (returns only new awards), then
  invalidate once and push/notify the newly awarded users. The backfill after
  a create, update or quiz delete is skipped while `awardableFrom` is in the
  future or the project is finished; the change itself still succeeds.
- **Quiz deleted**: `DeleteQuiz` and `DeleteChallenge` (the admin UI deletes
  quizzes through their challenge; `quizzes.challenge_id` cascades) read the
  linked achievements before the delete and recalculate them afterwards, since
  the effective threshold may have dropped. `quizzes` skips a quiz deleted
  since the list was cached.
- Points go to `score_journal` through the existing `user_achievements` trigger.

### Hot path

`FinalizeQuiz` holds a `FOR UPDATE` lock on the submission. The IDs of the
count achievements listing the quiz are loaded before the transaction (cached
under `QuizCountAchievementIDsByQuizKey`); when there are none (the common
case) no extra queries run and no lock is taken. If that lookup fails,
`FinalizeQuiz` logs it and finalizes without count awards; the M2M path returns
the error.
Otherwise the transaction (`FinalizeQuiz` or M2M `CreateQuizSubmission`) takes a
per-user advisory lock
(`pg_advisory_xact_lock(hashtextextended('quiz_count:' || user_id, 0))`), then
one batched query (`GetQuizCountAchievementsMetForUser`) returns the
achievement IDs whose threshold is met and whose `awardableFrom` has passed.

The lock makes the same user's simultaneous finalizes run one after another.
Under READ COMMITTED the waiting transaction's count query starts after the
other one commits, so it sees that submission and no award is missed. It can't
deadlock: each transaction holds the row lock on its own submission plus at
most one advisory lock.

### Caching

- An achievement's quiz list: `QuizCountQuizzesByAchievementKey`, dropped by
  `InvalidateAchievement`.
- The achievements listing a quiz: `QuizCountAchievementIDsByQuizKey`, dropped
  by `InvalidateQuiz` and by `InvalidateQuizCountAchievementIDs` with the old
  and new quiz lists on create, update and delete.
- User progress (`completedItemCount`) is not cached; it changes with every
  finalized quiz.

## Known limitations

- **`awardableFrom` passing later** doesn't award by itself (same as content
  achievements); run `recalculateQuizCountAchievements`.
- **The generic `updateAchievement`** (base fields only) doesn't backfill, so
  moving `awardableFrom` into the past there needs a recalculation too.
  `updateQuizCountAchievement` backfills when the quiz list, required count or
  `awardableFrom` changes.
- **Editing while users finalize**: a create or edit that commits while a user
  is finalizing a listed quiz can miss that user's award (the finalize and the
  backfill don't see each other). Set achievements up before the event; run
  `recalculateQuizCountAchievements` after a live edit.
- **Progress after a stricter edit** (other quizzes, higher count):
  `completedItemCount` follows the current criteria and edits never revoke, so
  a holder can show less than full progress (same as content achievements).
- **M2M `createQuizSubmission`** awards quiz count achievements but, as before,
  not single-quiz achievements, and doesn't complete the challenge.
