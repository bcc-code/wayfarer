<script setup lang="ts">
import type {
  OrderedQuestion,
  QuestionResult,
  QuizActionHandlers,
  QuizActionState,
} from '../types'

/**
 * A question of a type this app cannot answer yet.
 *
 * A component rather than an inline notice because the footer renders only
 * while the active question exposes an `actionState`; without one the
 * participant is left on a screen with no button at all.
 */

const props = defineProps<{
  question: OrderedQuestion
  totalQuestions: number
  currentIndex: number
  submissionId: string
  readonly?: boolean
  showPreviousButton?: boolean
  isLastQuestion?: boolean
}>()

const emit = defineEmits<{
  answerSubmitted: [result: QuestionResult]
  previous: []
  next: []
}>()

/** `isAnswerLocked` is what `resolveFooterState` turns into a continue button. */
const actionState = computed<QuizActionState>(() => ({
  mode: props.readonly ? 'review' : 'normal',
  canSubmit: false,
  isSubmitting: false,
  isAnswerLocked: true,
  isBetSaved: false,
  canChangeBet: false,
  isEditing: false,
  showPreviousButton: props.showPreviousButton ?? false,
  isLastQuestion: props.isLastQuestion ?? false,
}))

const handlers: QuizActionHandlers = {
  submit: async () => {},
  // `isCorrect: null` renders neutrally in the progress bar, as free text does.
  continue: () =>
    emit('answerSubmitted', {
      questionId: props.question.id,
      isCorrect: null,
    }),
  changeBet: () => {},
  previous: () => emit('previous'),
  next: () => emit('next'),
}

defineExpose({ actionState, handlers })
</script>

<template>
  <div
    class="grow p-default text-center flex flex-col items-center gap-default"
  >
    <IconInfo class="opacity-40" />
    <p class="opacity-70">{{ $t('quiz.unsupportedQuestion') }}</p>
  </div>
</template>
