<script setup lang="ts">
import type { QuizSessionState } from '~/api/generated'
import type {
  MapPinQuestionData,
  MapPinResponseData,
  QuestionResult,
  QuizActionHandlers,
  QuizActionState,
} from '../types'
import {
  mapPinNaturalToScreen,
  type MapPinPoint,
} from '../../../../utils/mapPinViewport'

/**
 * One pin on a map, pinched and panned in the transform of
 * notes/quiz-map-pin-coordinates.md §2. The map is `mapImage`, which the
 * heading never renders: `image` above it is the question's own picture.
 */

const props = defineProps<{
  question: MapPinQuestionData
  totalQuestions: number
  currentIndex: number
  submissionId: string
  revealCorrectAnswers?: boolean
  sessionState?: QuizSessionState
  existingResponse?: MapPinResponseData
  readonly?: boolean
  showCorrectAnswers?: boolean
  showPreviousButton?: boolean
  isLastQuestion?: boolean
}>()

const emit = defineEmits<{
  answerSubmitted: [result: QuestionResult]
  previous: []
  next: []
}>()

const { track } = useAnalytics()

/**
 * A teardrop whose tip sits on the point, drawn in screen pixels so it stays
 * the same size at any zoom. Sized for a thumb on a phone, not for the
 * desktop preview.
 */
const PIN_PATH =
  'M 0 0 C -8 -11 -14 -17 -14 -25 A 14 14 0 1 1 14 -25 C 14 -17 8 -11 0 0 Z'

/** urql injects `__typename`, which `MapPointInput` rejects on the way back. */
const toPoint = (point: { x: number; y: number }): MapPinPoint => ({
  x: point.x,
  y: point.y,
})

const pin = ref<MapPinPoint | undefined>(
  props.existingResponse
    ? toPoint(props.existingResponse.submittedPosition)
    : undefined,
)

const session = useQuizSessionAnswer({
  submissionId: () => props.submissionId,
  questionId: () => props.question.id,
  sessionState: () => props.sessionState,
  readonly: () => props.readonly,
  existingResponseId: () => props.existingResponse?.id,
  buildAnswer: () => ({ mapPosition: pin.value && toPoint(pin.value) }),
  // The database forbids betting on a map question outright.
  betAmount: () => undefined,
})
const {
  actionMode,
  isBetSaved,
  isEditing,
  isSubmitting,
  isSessionLocked,
  isSessionFinished,
} = session

const lockedOutsideSession = ref(Boolean(props.existingResponse))

const isAnswerConfirmed = computed(() => {
  if (props.readonly) return true
  if (actionMode.value === 'session-betting') return false
  if (actionMode.value === 'normal') return lockedOutsideSession.value
  return true
})

const isAnswerLocked = computed(() => {
  if (props.readonly) return true
  if (actionMode.value === 'session-betting')
    return isBetSaved.value && !isEditing.value
  return isAnswerConfirmed.value
})

const map = computed(() => ({
  width: props.question.mapWidth,
  height: props.question.mapHeight,
}))

const imageFailed = ref(false)
const reloadKey = ref(0)
const imageUrl = computed(() => props.question.mapImage?.url ?? '')

/** No map means no question; the action state below gives a way past it. */
const canAnswer = computed(
  () =>
    !!props.question.mapImage?.url &&
    !imageFailed.value &&
    map.value.width > 0 &&
    map.value.height > 0,
)

const frameEl = useTemplateRef<HTMLElement>('frameEl')

const { viewport, isZoomed, resetView, bindings } = useMapPinViewport({
  element: frameEl,
  map: () => map.value,
  // Zoom and pan stay live in every state; only placing is gated.
  canPlace: () =>
    !props.readonly &&
    !isAnswerLocked.value &&
    !isSessionLocked.value &&
    !isSessionFinished.value,
  onPlace: (point) => {
    pin.value = point
  },
})

/**
 * The same gate as QuizPredefinedQuestion's: the backend has already decided
 * whether this user may see the answer, so what is sent is simply drawn.
 */
const canReveal = computed(() => {
  if (!isAnswerConfirmed.value) return false
  if (props.readonly && !props.showCorrectAnswers) return false
  // Falsiness, not `=== false`: Vue casts an absent Boolean prop to `false`,
  // so a quiz that forgot to pass it keeps its answers hidden either way.
  if (!props.readonly && !props.revealCorrectAnswers) return false
  return true
})

const target = computed(() =>
  canReveal.value ? props.question.correctPosition : null,
)
const area = computed(() =>
  canReveal.value ? props.question.correctArea : null,
)

/** Unique per instance, so two maps on a page don't share a pattern. */
const hatchId = useId()

/**
 * The hatch is sized against the zoom so its stripes stay the same width on
 * screen; inside the transformed group they would otherwise grow with the map.
 */
const hatchSize = computed(() =>
  viewport.value.scale > 0 ? 12 / viewport.value.scale : 12,
)

const areaPoints = computed(() =>
  area.value?.map((vertex) => `${vertex.x},${vertex.y}`).join(' '),
)

const pinScreen = computed(() =>
  pin.value ? mapPinNaturalToScreen(pin.value, viewport.value) : undefined,
)
const targetScreen = computed(() =>
  target.value
    ? mapPinNaturalToScreen(toPoint(target.value), viewport.value)
    : undefined,
)

const pointsEarned = computed(() =>
  canReveal.value ? props.existingResponse?.pointsEarned : null,
)

async function handleSave() {
  if (!pin.value || isSubmitting.value) return

  await session.saveAnswer()
  lockedOutsideSession.value = true

  track(AnalyticsEvent.QuizAnswerSubmitted, {
    question_id: props.question.id,
    // A map pin is scored by distance, never graded right or wrong.
    is_correct: null,
    current_question: props.currentIndex + 1,
    total_questions: props.totalQuestions,
  })
}

const actionState = computed<QuizActionState>(() => {
  const common = {
    isBetSaved: isBetSaved.value,
    isEditing: isEditing.value,
    showPreviousButton: props.showPreviousButton ?? false,
    isLastQuestion: props.isLastQuestion ?? false,
  }

  // With no map to pin on there is nothing to submit, so the footer has to
  // offer a way forward instead of a permanently disabled button.
  if (!canAnswer.value) {
    return {
      ...common,
      mode: props.readonly ? 'review' : 'normal',
      canSubmit: false,
      isSubmitting: false,
      isAnswerLocked: true,
      isBetSaved: false,
      canChangeBet: false,
      isEditing: false,
    }
  }

  return {
    ...common,
    mode: actionMode.value,
    canSubmit: pin.value !== undefined,
    isSubmitting: isSubmitting.value,
    isAnswerLocked: isAnswerConfirmed.value,
    canChangeBet: true,
  }
})

const handlers: QuizActionHandlers = {
  submit: handleSave,
  continue: () =>
    emit('answerSubmitted', { questionId: props.question.id, isCorrect: null }),
  changeBet: session.changeAnswer,
  previous: () => emit('previous'),
  next: () => emit('next'),
}

defineExpose({ actionState, handlers })
</script>

<template>
  <div class="grow p-default flex flex-col gap-small">
    <div
      v-if="!canAnswer"
      class="grow flex flex-col items-center justify-center gap-medium text-center"
    >
      <p class="opacity-70">
        {{
          imageFailed
            ? $t('quiz.mapPin.imageUnavailable')
            : $t('quiz.mapPin.unavailable')
        }}
      </p>
      <DesignButton
        v-if="imageFailed"
        variant="secondary"
        size="small"
        @click="
          () => {
            imageFailed = false
            reloadKey++
          }
        "
      >
        {{ $t('quiz.mapPin.retry') }}
      </DesignButton>
    </div>

    <template v-else>
      <div
        ref="frameEl"
        data-map-frame
        class="relative w-full grow overflow-hidden rounded-list touch-none select-none"
        :class="isZoomed ? 'ring-1 ring-inset ring-white/20' : 'ring-0'"
        v-bind="bindings"
      >
        <img
          :key="reloadKey"
          :src="imageUrl"
          :alt="$t('quiz.mapPin.mapLabel')"
          draggable="false"
          class="pointer-events-none absolute top-0 left-0 max-w-none origin-top-left"
          :style="{
            width: `${map.width}px`,
            height: `${map.height}px`,
            transform: `translate(${viewport.x}px, ${viewport.y}px) scale(${viewport.scale})`,
          }"
          @error="imageFailed = true"
        />

        <svg class="pointer-events-none absolute inset-0 size-full">
          <defs v-if="target || areaPoints">
            <pattern
              :id="hatchId"
              patternUnits="userSpaceOnUse"
              :width="hatchSize"
              :height="hatchSize"
              patternTransform="rotate(45)"
            >
              <rect
                :width="hatchSize"
                :height="hatchSize"
                fill="#fff"
                fill-opacity="0.12"
              />
              <rect
                :width="hatchSize / 2"
                :height="hatchSize"
                fill="#fff"
                fill-opacity="0.4"
              />
            </pattern>
          </defs>

          <!-- Map space: a radius is a map distance, so these scale with it. -->
          <g
            :transform="`translate(${viewport.x} ${viewport.y}) scale(${viewport.scale})`"
          >
            <g v-if="target" data-reveal>
              <circle
                v-if="question.zeroPointsRadius"
                class="halo"
                :cx="target.x"
                :cy="target.y"
                :r="question.zeroPointsRadius"
                stroke-dasharray="6 4"
                vector-effect="non-scaling-stroke"
              />
              <circle
                v-if="question.zeroPointsRadius"
                class="ink"
                :cx="target.x"
                :cy="target.y"
                :r="question.zeroPointsRadius"
                fill="none"
                stroke-dasharray="6 4"
                vector-effect="non-scaling-stroke"
              />
              <circle
                v-if="question.fullPointsRadius"
                class="halo"
                :cx="target.x"
                :cy="target.y"
                :r="question.fullPointsRadius"
                vector-effect="non-scaling-stroke"
              />
              <circle
                v-if="question.fullPointsRadius"
                class="ink ants"
                :cx="target.x"
                :cy="target.y"
                :r="question.fullPointsRadius"
                :fill="`url(#${hatchId})`"
                vector-effect="non-scaling-stroke"
              />
            </g>

            <!-- Hatched and marching, because a plain outline traces the
                 artwork underneath and reads as part of the picture. -->
            <g v-if="areaPoints" data-reveal>
              <polygon
                class="halo"
                :points="areaPoints"
                vector-effect="non-scaling-stroke"
              />
              <polygon
                :points="areaPoints"
                :fill="`url(#${hatchId})`"
                class="ink ants"
                vector-effect="non-scaling-stroke"
              />
            </g>
          </g>

          <!-- Screen space: these stay the same size however far you zoom. -->
          <line
            v-if="pinScreen && targetScreen"
            class="ink-link"
            :x1="pinScreen.x"
            :y1="pinScreen.y"
            :x2="targetScreen.x"
            :y2="targetScreen.y"
          />

          <g v-if="targetScreen" data-reveal>
            <circle
              class="halo"
              :cx="targetScreen.x"
              :cy="targetScreen.y"
              r="10"
            />
            <circle
              class="target-dot"
              :cx="targetScreen.x"
              :cy="targetScreen.y"
              r="10"
            />
          </g>

          <g
            v-if="pinScreen"
            :transform="`translate(${pinScreen.x} ${pinScreen.y})`"
          >
            <path class="halo" :d="PIN_PATH" />
            <path class="pin" :d="PIN_PATH" />
            <circle class="pin-eye" cx="0" cy="-25" r="5.2" />
          </g>
        </svg>

        <!-- Its own element, not a DesignButton: the button's base styles
             fight an `absolute` class, and on a map it has to carry its own
             contrast like the rest of the overlay. -->
        <!-- The pointer events are stopped, not just the click: they would
             otherwise bubble to the map and read as a tap placing a pin. -->
        <button
          v-if="isZoomed"
          type="button"
          class="absolute right-3 bottom-3 rounded-full bg-black/60 px-3 py-1.5 text-tiny font-medium text-white backdrop-blur-sm"
          @pointerdown.stop
          @pointerup.stop
          @pointercancel.stop
          @click="resetView"
        >
          {{ $t('quiz.mapPin.resetView') }}
        </button>
      </div>

      <p v-if="pointsEarned != null" class="text-caption text-accent-contrast">
        {{ $t('quiz.mapPin.pointsEarned', { points: pointsEarned }) }}
      </p>
      <p v-else-if="!isAnswerLocked" class="text-caption text-text-muted">
        {{ $t('quiz.mapPin.instructions') }}
      </p>
    </template>
  </div>
</template>

<style scoped>
/* The overlay sits on an arbitrary photo, so it carries its own contrast:
   a dark halo under every white stroke. */
.halo {
  fill: none;
  stroke: #000;
  stroke-opacity: 0.55;
  stroke-width: 6;
}

.ink {
  stroke: #fff;
  stroke-width: 2;
  fill: none;
}

.ink-link {
  stroke: #fff;
  stroke-opacity: 0.7;
  stroke-width: 2;
  stroke-dasharray: 4 4;
}

/* Marching ants: the one cue that cannot be mistaken for part of a drawing. */
.ants {
  stroke-dasharray: 10 7;
  animation: map-pin-ants 1.4s linear infinite;
}

@keyframes map-pin-ants {
  to {
    stroke-dashoffset: -17;
  }
}

@media (prefers-reduced-motion: reduce) {
  .ants {
    animation: none;
  }
}

/* The participant's own pin wears the project's accent, the way its buttons
   do; the answer below stays neutral so the two are never confused. */
.pin {
  fill: var(--color-accent);
  stroke: var(--color-on-accent);
  stroke-width: 2;
}

.pin-eye {
  fill: var(--color-on-accent);
}

.target-dot {
  fill: #fff;
  stroke: #0f172a;
  stroke-width: 2;
}
</style>
