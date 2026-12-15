<script
  setup
  lang="ts"
  generic="
    TQuestionData extends
      | PredefinedQuestionData
      | OrderingQuestionData
      | NumberQuestionData
      | FreeTextQuestionData
      | MapPinQuestionData,
    TResponseData extends
      | PredefinedResponseData
      | OrderingResponseData
      | NumberResponseData
      | FreeTextResponseData
      | MapPinResponseData
  "
>
import type {
  PredefinedQuestionData,
  PredefinedResponseData,
  OrderingQuestionData,
  OrderingResponseData,
  QuizActionState,
  QuizActionHandlers,
  QuizQuestionExposed,
  NumberQuestionData,
  NumberResponseData,
  FreeTextQuestionData,
  FreeTextResponseData,
  MapPinQuestionData,
  MapPinResponseData,
  OrderedQuestion,
} from './types'

const props = defineProps<{
  questions: TQuestionData[]
  responses: TResponseData[]
  revealCorrectAnswers: boolean
}>()

const emit = defineEmits<{
  finish: []
}>()

const currentQuestionIndex = ref(0)

// Build a map from questionId to response for O(1) lookup
const responseMap = computed(() => {
  const map = new Map<string, TResponseData>()
  for (const response of props.responses) {
    map.set(response.question.id, response)
  }
  return map
})

const currentQuestion = computed(() => {
  return props.questions[currentQuestionIndex.value]
})

const currentResponse = computed(() => {
  if (!currentQuestion.value) return undefined
  return responseMap.value.get(currentQuestion.value.id)
})

const preSelectedAnswerIds = computed(() => {
  const response = currentResponse.value
  if (!response || response.__typename !== 'PredefinedResponse') return []
  return response.selectedAnswers.map((a) => a.id)
})

const preSubmittedOrder = computed(() => {
  const response = currentResponse.value
  if (!response || response.__typename !== 'OrderingResponse') return []
  return response.submittedOrder
})

const preSelectedNumber = computed(() => {
  const response = currentResponse.value
  if (!response || response.__typename !== 'NumberResponse') return undefined
  return response.numberResponse ?? undefined
})

const preSelectedText = computed(() => {
  const response = currentResponse.value
  if (!response || response.__typename !== 'FreeTextResponse') return undefined
  return response.textResponse ?? undefined
})

// Narrowing a generic union member does not survive into the template, so
// the shape is asserted here rather than at the call site.
const mapPinResponse = computed<MapPinResponseData | undefined>(() => {
  const response = currentResponse.value
  if (!response || response.__typename !== 'MapPinResponse') return undefined
  return response as MapPinResponseData
})

/**
 * Deliberately widened: every typename has a branch today, so TypeScript
 * narrows the fallback below to `never`. Adding a type to the schema would
 * otherwise silently render nothing there and kill the footer.
 */
const unsupportedQuestion = computed(
  () => currentQuestion.value as OrderedQuestion | undefined,
)

/** A map question's image is the map the body already renders at full size. */
const headingImage = computed(() =>
  currentQuestion.value?.__typename === 'MapPinQuestion'
    ? null
    : currentQuestion.value?.image,
)

const isFirstQuestion = computed(() => currentQuestionIndex.value === 0)
const isLastQuestion = computed(
  () => currentQuestionIndex.value === props.questions.length - 1,
)

function handlePrevious() {
  if (!isFirstQuestion.value) {
    currentQuestionIndex.value--
  }
}

function handleNext() {
  if (isLastQuestion.value) {
    emit('finish')
  } else {
    currentQuestionIndex.value++
  }
}

// Template ref for the current question component
const currentQuestionRef = ref<QuizQuestionExposed | null>(null)

// Forward the action state from the current question component
const actionState = computed<QuizActionState | undefined>(() => {
  return currentQuestionRef.value?.actionState
})

// Forward the handlers from the current question component
// These must be methods that delegate to the current question's handlers
const handlers: QuizActionHandlers = {
  submit: async () => {
    await currentQuestionRef.value?.handlers.submit()
  },
  continue: () => {
    currentQuestionRef.value?.handlers.continue()
  },
  changeBet: () => {
    currentQuestionRef.value?.handlers.changeBet()
  },
  previous: () => {
    currentQuestionRef.value?.handlers.previous()
  },
  next: () => {
    currentQuestionRef.value?.handlers.next()
  },
}

defineExpose({ actionState, handlers, currentQuestionIndex })
</script>

<template>
  <!-- Grows like the active question's wrapper: a question body that fills the
       height, such as the map, collapses to nothing without it. -->
  <div data-review-body class="grow flex flex-col">
    <!-- The shared heading, not a copy of it: review shows the same question,
         image included, and the two drifted apart before. -->
    <QuizQuestionHeading
      v-if="currentQuestion"
      :question-text="currentQuestion.questionText"
      :description="currentQuestion.description"
      :index="currentQuestionIndex"
      :total="questions.length"
      :image="headingImage"
    />
    <QuizPredefinedQuestion
      v-if="
        currentQuestion && currentQuestion.__typename === 'PredefinedQuestion'
      "
      ref="currentQuestionRef"
      :key="`predefined:${currentQuestion.id}`"
      :question="currentQuestion"
      :total-questions="questions.length"
      :current-index="currentQuestionIndex"
      submission-id=""
      :readonly="true"
      :pre-selected-answer-ids="preSelectedAnswerIds"
      :show-correct-answers="revealCorrectAnswers"
      :show-previous-button="!isFirstQuestion"
      :is-last-question="isLastQuestion"
      @previous="handlePrevious"
      @next="handleNext"
    />
    <QuizOrderingQuestion
      v-else-if="
        currentQuestion && currentQuestion.__typename === 'OrderingQuestion'
      "
      ref="currentQuestionRef"
      :key="`ordering:${currentQuestion.id}`"
      :question="currentQuestion"
      :total-questions="questions.length"
      :current-index="currentQuestionIndex"
      submission-id=""
      :readonly="true"
      :pre-submitted-order="preSubmittedOrder"
      :show-correct-answers="revealCorrectAnswers"
      :show-previous-button="!isFirstQuestion"
      :is-last-question="isLastQuestion"
      @previous="handlePrevious"
      @next="handleNext"
    />
    <QuizNumberQuestion
      v-else-if="
        currentQuestion && currentQuestion.__typename === 'NumberQuestion'
      "
      ref="currentQuestionRef"
      :key="`number:${currentQuestion.id}`"
      :question="currentQuestion"
      :total-questions="questions.length"
      :current-index="currentQuestionIndex"
      submission-id=""
      :readonly="true"
      :pre-selected-answer="preSelectedNumber"
      :show-previous-button="!isFirstQuestion"
      :is-last-question="isLastQuestion"
      @previous="handlePrevious"
      @next="handleNext"
    />
    <QuizFreeTextQuestion
      v-else-if="
        currentQuestion && currentQuestion.__typename === 'FreeTextQuestion'
      "
      ref="currentQuestionRef"
      :key="`freetext:${currentQuestion.id}`"
      :question="currentQuestion"
      :total-questions="questions.length"
      :current-index="currentQuestionIndex"
      submission-id=""
      :readonly="true"
      :pre-selected-answer="preSelectedText"
      :show-previous-button="!isFirstQuestion"
      :is-last-question="isLastQuestion"
      @previous="handlePrevious"
      @next="handleNext"
    />
    <QuizMapPinQuestion
      v-else-if="
        currentQuestion && currentQuestion.__typename === 'MapPinQuestion'
      "
      ref="currentQuestionRef"
      :key="`map-pin:${currentQuestion.id}`"
      :question="currentQuestion"
      :total-questions="questions.length"
      :current-index="currentQuestionIndex"
      submission-id=""
      :readonly="true"
      :existing-response="mapPinResponse"
      :show-correct-answers="revealCorrectAnswers"
      :show-previous-button="!isFirstQuestion"
      :is-last-question="isLastQuestion"
      @previous="handlePrevious"
      @next="handleNext"
    />
    <!-- Every type has a branch above; this keeps a future one from killing
         the footer, which renders only while the question exposes a state. -->
    <QuizUnsupportedQuestion
      v-else-if="unsupportedQuestion"
      ref="currentQuestionRef"
      :key="`unsupported:${unsupportedQuestion.id}`"
      :question="unsupportedQuestion"
      :total-questions="questions.length"
      :current-index="currentQuestionIndex"
      submission-id=""
      :readonly="true"
      :show-previous-button="!isFirstQuestion"
      :is-last-question="isLastQuestion"
      @previous="handlePrevious"
      @next="handleNext"
    />
  </div>
</template>
