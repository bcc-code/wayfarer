<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import type {
  QuizAnswerFormData,
  QuizQuestionFormData,
} from './AdminQuizForm.vue'
import {
  DEFAULT_MULTIPLIER_CORRECT,
  DEFAULT_MULTIPLIER_WRONG,
  MAX_MULTIPLIER,
  validateQuizQuestion,
} from '../../../utils/quizQuestionValidation'
import { cleanMapPinForm } from '../../../utils/mapPinGeometry'

const props = defineProps<{
  question: QuizQuestionFormData
  /** Passed to the preview frame; without it the preview is unbranded. */
  colors?: Colors
  questionTypeOptions: {
    value: QuizQuestionType
    label: string
    description?: string
  }[]
}>()

const emit = defineEmits<{
  save: [question: QuizQuestionFormData]
  cancel: []
}>()

let keySeq = 0
const nextKey = () => `a${++keySeq}`

const localQuestion = reactive<QuizQuestionFormData>({
  ...props.question,
  predefinedAnswers: props.question.predefinedAnswers?.map((a) => ({
    ...a,
    localKey: nextKey(),
  })),
  orderingItems: props.question.orderingItems?.map((item) => ({ ...item })),
  // Copied as deeply as the two above, and for the same reason: otherwise
  // dragging a vertex and pressing Avbryt still mutates the saved question.
  mapPin: props.question.mapPin && {
    ...props.question.mapPin,
    target: props.question.mapPin.target && {
      ...props.question.mapPin.target,
    },
    polygon: props.question.mapPin.polygon?.map((vertex) => ({ ...vertex })),
  },
})

// Initialize ordering items when switching to ORDERING type
watch(
  () => localQuestion.questionType,
  (newType) => {
    if (
      newType === QuizQuestionType.Ordering &&
      !localQuestion.orderingItems?.length
    ) {
      localQuestion.orderingItems = [
        { itemText: '', correctOrder: 1 },
        { itemText: '', correctOrder: 2 },
      ]
    }

    if (newType === QuizQuestionType.MapPin) {
      // The radii are seeded by the map editor when the target is first
      // placed; the database forbids betting on MAP_PIN outright.
      localQuestion.mapPin ??= { scoringMode: MapPinScoringMode.PointRadius }
      localQuestion.bettingEnabled = false
    }
  },
  { immediate: true },
)

function addAnswer() {
  if (!localQuestion.predefinedAnswers) {
    localQuestion.predefinedAnswers = []
  }
  localQuestion.predefinedAnswers.push({
    localKey: nextKey(),
    answerText: '',
    isCorrect: false,
    answerOrder: localQuestion.predefinedAnswers.length + 1,
  })
}

/** The answer whose description was just opened, so that field takes focus. */
const focusedDescriptionKey = ref<string>()

/**
 * Most answers have no description, so the field stays closed until asked
 * for. An answer that already has one loads with it open.
 */
function openDescription(answer: QuizAnswerFormData) {
  answer.description = ''
  focusedDescriptionKey.value = answer.localKey
}

function removeAnswer(index: number) {
  localQuestion.predefinedAnswers?.splice(index, 1)
  renumberAnswers()
}

function renumberAnswers() {
  localQuestion.predefinedAnswers?.forEach((answer, index) => {
    answer.answerOrder = index + 1
  })
}

/**
 * Safe to drag freely: `updateQuizQuestion` deletes every answer for the
 * question and re-inserts the set in one transaction, so the
 * UNIQUE (question_id, answer_order) index is never asked to hold two rows on
 * one position. Questions themselves need a two-pass reorder for that reason.
 */
const canRemoveAnswer = computed(
  () => (localQuestion.predefinedAnswers?.length ?? 0) > 2,
)

/**
 * The label is derived from each alternative's position when it is rendered,
 * so dragging the list relabels it — nothing here needs to be retyped. The
 * preview beside the form shows the result.
 */
const answerLabelStyleOptions = [
  { value: QuizAnswerLabelStyle.None, label: 'Ingen' },
  { value: QuizAnswerLabelStyle.Numeric, label: '1. 2. 3.' },
  { value: QuizAnswerLabelStyle.Alpha, label: 'A. B. C.' },
]

const canRemoveOrderingItem = computed(
  () => (localQuestion.orderingItems?.length ?? 0) > 2,
)

function addOrderingItem() {
  if (!localQuestion.orderingItems) {
    localQuestion.orderingItems = []
  }
  localQuestion.orderingItems.push({
    itemText: '',
    correctOrder: localQuestion.orderingItems.length + 1,
  })
}

function removeOrderingItem(index: number) {
  localQuestion.orderingItems?.splice(index, 1)
  // Reorder
  localQuestion.orderingItems?.forEach((item, i) => {
    item.correctOrder = i + 1
  })
}

function handleOrderingReorder() {
  // Update correctOrder based on new positions
  localQuestion.orderingItems?.forEach((item, i) => {
    item.correctOrder = i + 1
  })
}

/**
 * Free text and number answers are stored ungraded — no grading path ever sets
 * `is_correct` on them — so their points can never pay out. The field is not
 * offered, and any value from an earlier type choice is dropped on save:
 * a stored number would still count towards the max score a participant is
 * shown while being unreachable.
 */
const canEarnPoints = computed(
  () =>
    localQuestion.questionType === QuizQuestionType.Predefined ||
    localQuestion.questionType === QuizQuestionType.Ordering ||
    localQuestion.questionType === QuizQuestionType.MapPin,
)

const isMapPin = computed(
  () => localQuestion.questionType === QuizQuestionType.MapPin,
)

/**
 * The map lives in the map config, next to the width and height that describe
 * it — `AdminFileUpload` clears to null, which the form reads as no map.
 */
const mapImage = computed({
  get: () => localQuestion.mapPin?.imageUrl,
  set: (url: string | undefined) => {
    localQuestion.mapPin = {
      scoringMode: MapPinScoringMode.PointRadius,
      ...localQuestion.mapPin,
      imageUrl: url ?? undefined,
    }
  },
})

/** Shown in the editor, so the reason a save is blocked is visible. */
const validationError = computed(() => validateQuizQuestion(localQuestion))

function handleSave() {
  if (validationError.value) return

  // Helper to convert empty/NaN/0 to undefined for optional number fields
  const toOptionalNumber = (value: number | undefined): number | undefined => {
    if (value === undefined || value === null) return undefined
    if (typeof value === 'number' && isNaN(value)) return undefined
    return value
  }

  // Clean up data based on question type - only include relevant fields
  const cleanedQuestion: QuizQuestionFormData = {
    id: localQuestion.id,
    // The list matches on `localKey`. Dropping it here meant an edited
    // question matched nothing and was discarded on close, so everything typed
    // in the dialog was lost without a word.
    localKey: localQuestion.localKey,
    questionType: localQuestion.questionType,
    questionText: localQuestion.questionText,
    description: localQuestion.description,
    // `AdminFileUpload` clears to null; the save input wants a blank string.
    image: localQuestion.image ?? '',
    questionOrder: localQuestion.questionOrder,
    timeoutSeconds: toOptionalNumber(localQuestion.timeoutSeconds),
    points: canEarnPoints.value ? localQuestion.points : undefined,
    bettingEnabled: localQuestion.bettingEnabled,
    bettingMinPercentage: toOptionalNumber(localQuestion.bettingMinPercentage),
    bettingMaxPercentage: toOptionalNumber(localQuestion.bettingMaxPercentage),
    bettingMinAbsolute: toOptionalNumber(localQuestion.bettingMinAbsolute),
    bettingMaxAbsolute: toOptionalNumber(localQuestion.bettingMaxAbsolute),
    bettingMultiplierCorrect: toOptionalNumber(
      localQuestion.bettingMultiplierCorrect,
    ),
    bettingMultiplierWrong: toOptionalNumber(
      localQuestion.bettingMultiplierWrong,
    ),
  }

  if (localQuestion.questionType === QuizQuestionType.Predefined) {
    cleanedQuestion.allowMultipleSelection =
      localQuestion.allowMultipleSelection
    cleanedQuestion.answerLabelStyle =
      localQuestion.answerLabelStyle ?? QuizAnswerLabelStyle.None
    cleanedQuestion.predefinedAnswers = localQuestion.predefinedAnswers
  } else if (localQuestion.questionType === QuizQuestionType.Number) {
    cleanedQuestion.minValue = localQuestion.minValue
    cleanedQuestion.maxValue = localQuestion.maxValue
    cleanedQuestion.stepValue = localQuestion.stepValue
  } else if (localQuestion.questionType === QuizQuestionType.Ordering) {
    cleanedQuestion.orderingItems = localQuestion.orderingItems
  } else if (localQuestion.questionType === QuizQuestionType.MapPin) {
    // Dropped here rather than on toggle, so switching modes to compare them
    // does not lose work.
    cleanedQuestion.mapPin = cleanMapPinForm(localQuestion.mapPin)
    cleanedQuestion.bettingEnabled = false
    cleanedQuestion.bettingMinPercentage = undefined
    cleanedQuestion.bettingMaxPercentage = undefined
    cleanedQuestion.bettingMinAbsolute = undefined
    cleanedQuestion.bettingMaxAbsolute = undefined
    cleanedQuestion.bettingMultiplierCorrect = undefined
    cleanedQuestion.bettingMultiplierWrong = undefined
  }

  emit('save', cleanedQuestion)
}
</script>

<template>
  <!-- `@container`, not a fixed split: the preview only earns a column of its
       own once the dialog is wide enough for both. -->
  <div class="@container">
    <div
      class="grid gap-6"
      :class="isMapPin ? '' : '@4xl:grid-cols-[minmax(0,1fr)_26rem]'"
    >
      <div class="space-y-5">
        <UFormField
          name="questionType"
          label="Spørsmålstype"
          :help="question.id ? 'Typen kan ikke endres etterpå' : undefined"
        >
          <USelect
            v-model="localQuestion.questionType"
            :items="questionTypeOptions"
            :disabled="!!question.id"
            :ui="{ itemDescription: 'text-clip whitespace-normal' }"
            class="w-full"
          />
        </UFormField>

        <AdminTranslatableFormField
          name="questionText"
          label="Spørsmålstekst"
          :translation-status="question.translationStatus"
        >
          <UTextarea
            v-model="localQuestion.questionText"
            class="w-full"
            autoresize
            required
          />
        </AdminTranslatableFormField>

        <AdminTranslatableFormField
          name="description"
          label="Beskrivelse"
          hint="(valgfritt)"
          help="Forklaring eller regler for spørsmålet. Vises under spørsmålsteksten."
          :translation-status="question.translationStatus"
        >
          <UTextarea
            v-model="localQuestion.description"
            class="w-full"
            autoresize
            :rows="2"
          />
        </AdminTranslatableFormField>

        <UFormField
          name="image"
          label="Bilde"
          hint="(valgfritt)"
          :help="
            isMapPin
              ? 'Vises over spørsmålsteksten, over kartet.'
              : 'Vises over spørsmålsteksten.'
          "
        >
          <AdminFileUpload v-model="localQuestion.image" />
        </UFormField>

        <!-- The answers are the question, so they come before the scoring and
         betting settings rather than after them. -->
        <template
          v-if="localQuestion.questionType === QuizQuestionType.Predefined"
        >
          <div class="space-y-3">
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm font-medium">Svaralternativer</p>
                <p class="text-muted text-xs">
                  Kryss av for riktig(e) svar. Dra for å endre rekkefølgen.
                </p>
              </div>
            </div>

            <!-- Sits with the answers: it changes what checking them means. -->
            <UCheckbox
              v-model="localQuestion.allowMultipleSelection"
              label="Tillat flere svar"
              description="Brukeren kan velge mer enn ett alternativ."
            />

            <UFormField
              name="answerLabelStyle"
              label="Merking av alternativer"
              help="Merkingen følger rekkefølgen, så den oppdaterer seg når du drar om på alternativene."
            >
              <USelect
                v-model="localQuestion.answerLabelStyle"
                :items="answerLabelStyleOptions"
                class="w-full"
              />
            </UFormField>

            <VueDraggable
              v-model="localQuestion.predefinedAnswers!"
              handle=".answer-handle"
              ghost-class="opacity-50"
              :animation="200"
              class="space-y-2"
              @end="renumberAnswers"
            >
              <div
                v-for="(answer, index) in localQuestion.predefinedAnswers"
                :key="answer.localKey"
                class="flex items-start gap-2"
              >
                <div
                  class="answer-handle text-muted mt-2 cursor-grab active:cursor-grabbing"
                  :aria-label="`Flytt svar ${index + 1}`"
                >
                  <UIcon name="lucide:grip-vertical" class="size-5" />
                </div>
                <!-- `mt-2.5` lines the checkbox up with the first line of a wrapped
                 answer rather than the middle of the box. -->
                <UCheckbox
                  v-model="answer.isCorrect"
                  class="mt-2.5"
                  :aria-label="`Marker svar ${index + 1} som riktig`"
                />
                <div class="flex min-w-0 flex-1 flex-col gap-1">
                  <!-- Answers are whole sentences; a single-line input hid the end
                   of most of them. -->
                  <UTextarea
                    v-model="answer.answerText"
                    placeholder="Svartekst"
                    class="w-full"
                    autoresize
                    :rows="1"
                  />
                  <!-- Read off the answer, not `props…[index]`: after a drag the
                   local index no longer matches the prop array. -->
                  <AdminTranslationIndicator
                    v-if="answer.translationStatus?.length"
                    :translation-status="answer.translationStatus"
                    field-name="answerText"
                  />
                  <template v-if="answer.description !== undefined">
                    <UTextarea
                      v-model="answer.description"
                      placeholder="Beskrivelse – vises under svaret"
                      :aria-label="`Beskrivelse for svar ${index + 1}`"
                      class="w-full"
                      size="sm"
                      autoresize
                      :rows="1"
                      :autofocus="answer.localKey === focusedDescriptionKey"
                    />
                    <AdminTranslationIndicator
                      v-if="answer.translationStatus?.length"
                      :translation-status="answer.translationStatus"
                      field-name="description"
                    />
                  </template>
                  <UButton
                    v-else
                    size="xs"
                    variant="link"
                    color="neutral"
                    icon="lucide:plus"
                    class="self-start px-0"
                    :aria-label="`Legg til beskrivelse for svar ${index + 1}`"
                    @click="openDescription(answer)"
                  >
                    Beskrivelse
                  </UButton>
                </div>
                <UTooltip
                  :text="
                    canRemoveAnswer
                      ? `Fjern svar ${index + 1}`
                      : 'Et flervalgsspørsmål trenger minst to svar'
                  "
                  :delay-duration="200"
                >
                  <UButton
                    class="mt-1.5"
                    size="xs"
                    variant="ghost"
                    color="error"
                    icon="lucide:x"
                    :aria-label="`Fjern svar ${index + 1}`"
                    :disabled="!canRemoveAnswer"
                    @click="removeAnswer(index)"
                  />
                </UTooltip>
              </div>
            </VueDraggable>

            <UButton
              size="xs"
              variant="ghost"
              icon="lucide:plus"
              @click="addAnswer"
            >
              Legg til svaralternativ
            </UButton>
          </div>
        </template>

        <!-- Number Question Options -->
        <template v-if="localQuestion.questionType === QuizQuestionType.Number">
          <div class="grid grid-cols-3 gap-4">
            <UFormField name="minValue" label="Minimumsverdi">
              <UInputNumber
                v-model="localQuestion.minValue"
                size="xl"
                class="w-full"
              />
            </UFormField>

            <UFormField name="maxValue" label="Maksimumsverdi">
              <UInputNumber
                v-model="localQuestion.maxValue"
                size="xl"
                class="w-full"
              />
            </UFormField>

            <UFormField name="stepValue" label="Steg">
              <UInputNumber
                v-model="localQuestion.stepValue"
                size="xl"
                class="w-full"
              />
            </UFormField>
          </div>
        </template>

        <!-- Ordering Question Options -->
        <template
          v-if="localQuestion.questionType === QuizQuestionType.Ordering"
        >
          <div class="space-y-3">
            <label class="text-sm font-medium">
              Elementer (i riktig rekkefølge)
            </label>

            <p class="text-xs text-muted">
              Dra for å endre rekkefølge. Rekkefølgen i listen er den korrekte
              rekkefølgen.
            </p>

            <VueDraggable
              v-model="localQuestion.orderingItems!"
              handle=".drag-handle"
              ghost-class="opacity-50"
              :animation="200"
              @end="handleOrderingReorder"
            >
              <div
                v-for="(item, index) in localQuestion.orderingItems"
                :key="index"
                class="flex items-center gap-3 mb-2"
              >
                <div
                  class="drag-handle text-muted cursor-grab active:cursor-grabbing"
                >
                  <UIcon name="lucide:grip-vertical" class="size-5" />
                </div>
                <span class="text-sm text-muted w-6">{{ index + 1 }}.</span>
                <UInput
                  v-model="item.itemText"
                  placeholder="Elementtekst"
                  size="xl"
                  class="flex-1"
                />
                <UTooltip
                  :text="
                    canRemoveOrderingItem
                      ? `Fjern element ${index + 1}`
                      : 'Et rekkefølgespørsmål trenger minst to elementer'
                  "
                  :delay-duration="200"
                >
                  <UButton
                    icon="lucide:x"
                    size="xs"
                    variant="ghost"
                    color="error"
                    :disabled="!canRemoveOrderingItem"
                    @click="removeOrderingItem(index)"
                  >
                    Fjern
                  </UButton>
                </UTooltip>
              </div>
            </VueDraggable>

            <UButton
              size="xs"
              variant="ghost"
              icon="lucide:plus"
              @click="addOrderingItem"
            >
              Legg til element
            </UButton>
          </div>
        </template>

        <template v-if="isMapPin">
          <UFormField
            name="mapImage"
            label="Kartbilde"
            help="Kartet deltakeren setter nålen på. Markeringen under lagres i pikslene til akkurat dette bildet."
          >
            <!-- No thumbnail: the map editor below renders the map full size. -->
            <AdminFileUpload v-model="mapImage" hide-preview />
          </UFormField>

          <AdminQuizMapEditor
            v-model="localQuestion.mapPin"
            :image-url="mapImage"
            :points="localQuestion.points"
          />
        </template>

        <div class="grid grid-cols-2 gap-4">
          <UFormField
            v-if="canEarnPoints"
            name="points"
            label="Poeng"
            :help="
              isMapPin
                ? 'Mest mulig for en nål på riktig sted. Nærme treff gir en del av poengene.'
                : 'Gis når deltakeren treffer helt riktig.'
            "
          >
            <UInputNumber
              v-model="localQuestion.points"
              size="xl"
              class="w-full"
            />
          </UFormField>

          <UFormField
            name="timeoutSeconds"
            label="Tidsbegrensning (sekunder)"
            hint="(valgfritt)"
            help="Den strengeste av denne og quizens egen grense gjelder."
          >
            <UInputNumber
              v-model="localQuestion.timeoutSeconds"
              size="xl"
              class="w-full"
            />
          </UFormField>
        </div>

        <!-- Last, and boxed as one block: betting is a subsystem of its own, and
         it was previously the only boxed field in the dialog. -->
        <!-- MAP_PIN always has points, and points and betting are exclusive. -->
        <div
          v-if="!isMapPin"
          class="border-default space-y-4 rounded-lg border p-4"
        >
          <UCheckbox
            v-model="localQuestion.bettingEnabled"
            label="Aktiver betting"
            description="Brukeren kan satse poeng på svaret sitt."
          />

          <template v-if="localQuestion.bettingEnabled">
            <div class="space-y-4 pl-6">
              <div>
                <label class="text-sm font-medium">
                  Prosent-grenser (valgfritt)
                </label>
                <div class="grid grid-cols-2 gap-4 mt-2">
                  <UFormField name="bettingMinPercentage" label="Min %">
                    <UInputNumber
                      v-model="localQuestion.bettingMinPercentage"
                      :min="0"
                      :max="100"
                      size="xl"
                      class="w-full"
                    />
                  </UFormField>

                  <UFormField name="bettingMaxPercentage" label="Maks %">
                    <UInputNumber
                      v-model="localQuestion.bettingMaxPercentage"
                      :min="0"
                      :max="100"
                      size="xl"
                      class="w-full"
                    />
                  </UFormField>
                </div>
              </div>

              <div>
                <label class="text-sm font-medium">
                  Absolutte grenser (valgfritt)
                </label>
                <div class="grid grid-cols-2 gap-4 mt-2">
                  <UFormField name="bettingMinAbsolute" label="Min poeng">
                    <UInputNumber
                      v-model="localQuestion.bettingMinAbsolute"
                      :min="0"
                      size="xl"
                      class="w-full"
                    />
                  </UFormField>

                  <UFormField name="bettingMaxAbsolute" label="Maks poeng">
                    <UInputNumber
                      v-model="localQuestion.bettingMaxAbsolute"
                      :min="0"
                      size="xl"
                      class="w-full"
                    />
                  </UFormField>
                </div>
              </div>
              <div>
                <label class="text-sm font-medium">
                  Multiplikator (valgfritt)
                </label>
                <p class="text-muted mt-1 text-sm">
                  Hvor mye innsatsen er verdt. Tomt felt betyr standard:
                  {{ DEFAULT_MULTIPLIER_CORRECT }}x ved riktig svar og
                  {{ DEFAULT_MULTIPLIER_WRONG }}x ved feil.
                </p>
                <div class="grid grid-cols-2 gap-4 mt-2">
                  <UFormField
                    name="bettingMultiplierCorrect"
                    label="Ved riktig svar"
                    help="2 = innsatsen dobles"
                  >
                    <UInputNumber
                      v-model="localQuestion.bettingMultiplierCorrect"
                      :min="0"
                      :max="MAX_MULTIPLIER"
                      :step="0.25"
                      :format-options="{ maximumFractionDigits: 2 }"
                      size="xl"
                      class="w-full"
                    />
                  </UFormField>
                  <UFormField
                    name="bettingMultiplierWrong"
                    label="Ved feil svar"
                    help="0 = hele innsatsen tapes"
                  >
                    <UInputNumber
                      v-model="localQuestion.bettingMultiplierWrong"
                      :min="0"
                      :max="MAX_MULTIPLIER"
                      :step="0.25"
                      :format-options="{ maximumFractionDigits: 2 }"
                      size="xl"
                      class="w-full"
                    />
                  </UFormField>
                </div>
              </div>
            </div>
          </template>
        </div>

        <div class="flex items-center justify-end gap-3 pt-2">
          <p v-if="validationError" class="text-error mr-auto text-sm">
            {{ validationError }}
          </p>
          <UButton variant="ghost" @click="emit('cancel')">Avbryt</UButton>
          <UButton :disabled="!!validationError" @click="handleSave">
            {{ question.id ? 'Oppdater' : 'Legg til' }} spørsmål
          </UButton>
        </div>
      </div>

      <!-- Sticky: the answers are the part you are shaping, and by the time you
           reach the betting settings the preview would have scrolled away. -->
      <aside class="top-0 h-fit @4xl:sticky">
        <p class="text-muted mb-2 text-xs">Slik ser deltakeren spørsmålet</p>
        <AdminThemedPreview :colors>
          <AdminQuizQuestionPreview :question="localQuestion" />
        </AdminThemedPreview>
      </aside>
    </div>
  </div>
</template>
