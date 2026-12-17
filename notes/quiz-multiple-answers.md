# Multiple answers on a PREDEFINED question (`allowMultipleSelection`)

## Status: works end to end since 2026-12-15

Before then the flag was enforced by the backend but ignored by the only
component that could act on it, so no user could ever select a second answer.

## How it grades

`quizgrading.SelectionCorrect` (`backend/internal/services/quizgrading/grading.go`)
compares the selection to the correct answers **as a set**: every correct
answer, no wrong one, order irrelevant. There is no partial credit — a
PREDEFINED response earns the question's points or nothing
(`scoreQuizResponse` in `backend/internal/graph/api/quiz_grading.go`).

`quizgrading.CheckSelection` rejects an unknown ID, a repeated ID, and more
than one ID when the question does not take several. It runs on both the
submit and update paths through `gradeQuizResponse`.

## What was broken

`QuizPredefinedQuestion.vue` held a single `selectedAnswer` ref: clicking
replaced it, submit wrapped it in a one-element array, and a resumed or
reviewed response read only `selectedAnswers[0]`. The component never read
`allowMultipleSelection` — it was not even in its props.

Because grading wants an exact set match, a question with two correct answers
was therefore **impossible**: the UI could only ever submit one ID, so every
attempt graded wrong and the points were unreachable. This did not depend on
the checkbox — two correct answers with it _off_ broke the question the same
way, and `quizQuestionValidation.ts` only required _at least_ one correct
answer, so nothing stopped an admin saving it.

## The fix

- `QuizPredefinedQuestion.vue` keeps `selectedAnswerIds: string[]`. A question
  that takes several toggles; one that takes a single answer replaces, so
  single-answer questions behave exactly as before. Review and resume restore
  the whole set.
- A hint (`quiz.selectMultiple`, `nb` + `en_us`) appears above the
  alternatives when several are wanted — without it the alternatives look like
  the single-answer ones and nobody tries a second tap.
- `quizQuestionValidation.ts` now refuses to save more than one correct answer
  unless the question takes several, which closes the impossible-question trap.

The admin preview renders the real component, so it shows the same behaviour.

## Known gap

The multi-correct guard is client-side, like the rest of
`validateQuizQuestion`. `createQuizQuestion`/`updateQuizQuestion` still accept
two correct answers on a single-answer question over the API.
