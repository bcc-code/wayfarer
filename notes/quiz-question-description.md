# Description per quiz question

A quiz question can carry a description — an explanation, or the rules for
answering that particular question. It is shown under the question text in the
participant app, in review mode, and in the admin preview.

It is the question-level sibling of `QuizPredefinedAnswer.description`, which
explains a single alternative. Use this one when the thing being explained is
how the question is answered or scored; use the answer's when it explains one
alternative.

## Storage

`quiz_questions.description TEXT` and `quiz_question_translations.description
TEXT` — migration `00120_add_quiz_question_description.sql`. Both columns, like
`00112_add_quiz_answer_description.sql`: unlike an image, a description is
copy, so it is translated.

NULL means no description. Blank is never stored: `CreateQuizQuestion` wraps
the parameter in `NULLIF(BTRIM(…), '')` and the resolver trims it first.

## GraphQL

`description: String` on the `QuizQuestion` interface and on all six
implementations (`PredefinedQuestion`, `FreeTextQuestion`, `NumberQuestion`,
`JsonQuestion`, `OrderingQuestion`, `MapPinQuestion`). It is a plain model
field, not a force resolver — nothing has to be loaded to serve it.

Write side: `description: String` on `CreateQuizQuestionInput` and
`UpdateQuizQuestionInput`.

**Clearing:** an empty string clears it, the same convention as `imageUrl` on
the same input. `UpdateQuizQuestion`'s SQL is `COALESCE(narg, column)`
throughout, so a null means "leave alone" and could never remove a value. The
resolver treats a blank (or whitespace-only) description as an explicit clear
and the query takes a separate `cleardescription` flag:

```sql
description = CASE WHEN @cleardescription::bool THEN NULL
                   ELSE COALESCE(sqlc.narg('description')::text, description) END
```

`normalizeOptionalText` (`quiz_helpers.go`) does the trim-or-nil for both this
field and `imageUrl`. It was `normalizeImageURL` until this field needed the
same thing.

## Backend touch points

The same set as any other `quiz_questions` column — see
`notes/quiz-question-image.md`, which lists why there are two independent
row→model switches:

- `internal/graph/api/quiz_helpers.go` — the `quizQuestionRow` interface, its
  three adapters and the five `convertTo*Question` functions.
- `internal/graph/api/quiz_map_pin.go` — `MapPinQuestion` is converted here,
  not in `quiz_helpers.go`.
- `internal/loaders/quiz_questions_by_quiz.go` — the batch loader's own copy of
  the switch, all seven branches.
- `internal/database/queries/quiz_questions.sql` — every SELECT list,
  `RETURNING`, the INSERT and the UPDATE.

Translation plumbing, which the image did not need:

- `queries/translations.sql` (`GetQuizQuestionTranslationsByIDs`),
  `translations_import.sql` (`UpsertQuizQuestionTranslation`),
  `translations_export.sql` (`GetQuizQuestionsForTranslation`),
  `translations_status.sql` (`GetQuizQuestionTranslationStatus`).
- `internal/loaders/translation.go` — the `quiz_question` case fills
  `Translation.Description`.
- `internal/graph/api/i18n.go` — `applyQuizQuestionTranslation` applies it in
  all six type cases.
- `internal/graph/api/translation_status.go` — reports `description` as a
  translated field, so the admin shows the indicator.
- `translations/types.go` `QuestionWithID` plus the export and import collection
  handlers. `description` is `omitzero`, so questions without one export
  exactly as they did before.

## Frontend touch points

- `app/graphql/fragments/quiz.gql` — `description` on both
  `QuizQuestionFields` (admin) and `QuizQuestionUserFields` (participant).
- `AdminQuizForm.vue` — `description?: string` on `QuizQuestionFormData`.
- `AdminQuizQuestionEditor.vue` — an `AdminTranslatableFormField` under the
  question text, carried through `handleSave` for every question type.
- `quizSave.ts` (`quizQuestionInput`) — sends `description ?? ''`, so emptying
  the field in the editor actually clears it.
- `challenges/[challengeId]/quiz.vue` — maps it back into the form state.
- `QuizQuestionHeading.vue` — renders it under the `<h1>` with
  `whitespace-pre-line`: it is typed in a textarea and is often rules on
  separate lines. The heading is shared, so `QuizChallenge`, `QuizReviewMode`
  and `AdminQuizQuestionPreview` all show it.

The admin results view (`challenges/[challengeId]/results.vue`) deliberately
does not fetch it — results are about the answers given, not the rules.
