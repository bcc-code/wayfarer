# Quiz retakes (`allowRetakes`)

## Status: stored, never enforced — hidden from admin (2026-12-15)

`quizzes.allow_retakes` exists (migration `00034_add_quiz_system.sql`) and is
carried through `createQuiz`/`updateQuiz`, but **no code path enforces it**.
The admin controls for it were removed so admins can't set an expectation the
backend does not keep.

## Why it does nothing

The real gate on attempts is session-based. `startQuizSession`
(`backend/internal/graph/api/quiz_sessions.resolvers.go`) keys on
`(session_id, user_id)` and never reads `allow_retakes`:

- **Within a session** — the existing submission is returned as-is. Never a
  retake, whatever the flag says.
- **Across sessions** — a new session on the same quiz always lets the user
  start again, whatever the flag says.

The only backend read is the `Quiz.userCanStart` field resolver
(`quizzes.resolvers.go`), itself marked legacy in favour of
`userActiveSession`. It feeds `canStartQuiz` in `QuizChallenge.vue`, which
only picks between the `results` and `results-fallback` view states — both
render the same `QuizResult`/`QuizReviewMode`. There is no "take again"
button in the user UI.

So "retaking" today means the host opening a new session.

## What was hidden

- `AdminQuizForm.vue` — the "Tillat brukere å ta quizen på nytt" checkbox.
- `AdminChallengeQuizSection.vue` — the "Forsøk" fact row, and the field in
  the feeding query in `challenges/[challengeId]/index.vue`.

The field stays in the form's state and in the `quiz.vue` read/write path, so
a save carries each quiz's stored value through untouched rather than
silently resetting rows that currently hold `true`. `challenges/new.vue`
still sends `allowRetakes: false` because `CreateQuizInput.allowRetakes` is
non-null.

## If retakes are ever implemented

Enforce in `startQuizSession`, not in `userCanStart`. The open question is
scoring, not gating: `finalizeQuiz` is idempotent per _submission_
(`FOR UPDATE` plus a re-check of `completed_at`) but not per _quiz_, and the
score journal's `source_id` is the quiz ID with no unique constraint — so a
second session's finalize awards the quiz's points a second time. Best
attempt / first attempt / every attempt is a product decision.

See also `notes/quiz-session-reset.md`, which lists this and the missing
unique `(session_id, user_id)` index under "Known gaps".
