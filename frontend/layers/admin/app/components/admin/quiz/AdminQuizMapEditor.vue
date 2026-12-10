<script setup lang="ts">
import {
  validateMapPinConfig,
  type MapPinFormData,
  type MapPoint,
} from '../../../utils/mapPinGeometry'

/**
 * The SVG's `viewBox` is the forward transform from
 * `notes/quiz-map-pin-coordinates.md` §2, so geometry is drawn at its literal
 * stored values and a resize needs no redraw. Only the inverse is computed
 * here, in `toNatural`.
 */

const config = defineModel<MapPinFormData | undefined>()

const props = defineProps<{
  imageUrl?: string
  disabled?: boolean
}>()

const { confirm } = useConfirm()

type LoadState = 'empty' | 'loading' | 'ready' | 'error'
const loadState = ref<LoadState>('empty')
const loaded = ref<{ width: number; height: number }>()
/** Bumped by "Prøv igjen" so a failed URL is fetched again. */
const reloadKey = ref(0)

const imgEl = useTemplateRef<HTMLImageElement>('imgEl')
const svgEl = useTemplateRef<SVGSVGElement>('svgEl')

const isPointRadius = computed(
  () => config.value?.scoringMode === MapPinScoringMode.PointRadius,
)

/** The image on screen, so a stale stored size visibly misplaces the answer. */
const frame = computed(() => ({
  width: loaded.value?.width ?? config.value?.mapWidth ?? 0,
  height: loaded.value?.height ?? config.value?.mapHeight ?? 0,
}))

const hasFrame = computed(() => frame.value.width > 0 && frame.value.height > 0)

const { width: renderedWidth } = useElementSize(svgEl)

/** Only for sizes that must *not* scale with the map: handles and labels. */
const scale = computed(() =>
  renderedWidth.value > 0 && frame.value.width > 0
    ? renderedWidth.value / frame.value.width
    : 1,
)
const handleRadius = computed(() => 7 / scale.value)
const labelSize = computed(() => 13 / scale.value)

const editable = computed(
  () =>
    !props.disabled &&
    !config.value?.geometryUnavailable &&
    loadState.value === 'ready',
)

function patch(changes: Partial<MapPinFormData>) {
  config.value = {
    scoringMode: MapPinScoringMode.PointRadius,
    ...config.value,
    ...changes,
  }
}

watch(
  () => props.imageUrl,
  (url) => {
    loadState.value = url ? 'loading' : 'empty'
    if (!url) loaded.value = undefined
  },
  { immediate: true },
)

function readNaturalSize() {
  const el = imgEl.value
  // Zero until the image has decoded, and a zero written into mapWidth would
  // destroy the question's frame.
  if (!el || !el.naturalWidth || !el.naturalHeight) return
  loadState.value = 'ready'
  loaded.value = { width: el.naturalWidth, height: el.naturalHeight }
  adoptSizeIfSafe()
}

function onImageError() {
  // Leaves `loaded` and the geometry alone: coordinates are data, the image is
  // only the backdrop they are read against.
  loadState.value = 'error'
}

onMounted(() => {
  // A cached image fires no `load` for a handler attached this late.
  if (imgEl.value?.complete) readNaturalSize()
})

const hasGeometry = computed(
  () => !!config.value?.target || !!config.value?.polygon?.length,
)

const sizeMismatch = computed(() => {
  const stored = config.value
  if (loadState.value !== 'ready' || !loaded.value || !stored?.mapWidth) {
    return undefined
  }
  if (
    stored.mapWidth === loaded.value.width &&
    stored.mapHeight === loaded.value.height
  ) {
    return undefined
  }
  return {
    stored: { width: stored.mapWidth, height: stored.mapHeight ?? 0 },
    loaded: loaded.value,
  }
})

/**
 * Writes the stored size only when there is no geometry to invalidate.
 * Leaving it alone otherwise is what lets an already-answered question be
 * reopened, have its text fixed and saved.
 */
function adoptSizeIfSafe() {
  if (!loaded.value || !editable.value) return
  const stored = config.value
  const unset = !stored?.mapWidth || !stored?.mapHeight
  const matches =
    stored?.mapWidth === loaded.value.width &&
    stored?.mapHeight === loaded.value.height
  if (matches) return
  if (unset || !hasGeometry.value) {
    patch({ mapWidth: loaded.value.width, mapHeight: loaded.value.height })
  }
}

function keepPlacement() {
  if (!loaded.value) return
  patch({ mapWidth: loaded.value.width, mapHeight: loaded.value.height })
}

async function replacePlacement() {
  if (!loaded.value) return
  const confirmed = await confirm({
    title: 'Plassere svaret på nytt?',
    description: 'Markeringen som ligger på kartet i dag blir fjernet.',
  })
  if (!confirmed) return
  selectedVertex.value = undefined
  patch({
    mapWidth: loaded.value.width,
    mapHeight: loaded.value.height,
    target: undefined,
    polygon: undefined,
  })
}

const clamp = (value: number, max: number) =>
  Math.max(0, Math.min(max, Math.round(value)))

/**
 * Reads the box at event time, so resize and scroll need no listener. The SVG
 * is measured rather than the image: its box is by construction the viewBox's,
 * with no `object-fit` or padding caveat.
 */
function toNatural(event: PointerEvent): MapPoint | undefined {
  const el = svgEl.value
  if (!el || !hasFrame.value) return undefined
  const rect = el.getBoundingClientRect()
  if (!rect.width || !rect.height) return undefined
  return {
    x: clamp(
      ((event.clientX - rect.left) / rect.width) * frame.value.width,
      frame.value.width,
    ),
    y: clamp(
      ((event.clientY - rect.top) / rect.height) * frame.value.height,
      frame.value.height,
    ),
  }
}

const selectedVertex = ref<number>()
type Drag = { kind: 'target' } | { kind: 'vertex'; index: number }
const drag = ref<Drag>()
const pressedBackdrop = ref(false)
const pressOrigin = ref<{ x: number; y: number }>()

const CLICK_SLOP = 4

function onBackdropPointerDown(event: PointerEvent) {
  if (!editable.value) return
  pressedBackdrop.value = true
  pressOrigin.value = { x: event.clientX, y: event.clientY }
}

function onHandlePointerDown(event: PointerEvent, handle: Drag) {
  if (!editable.value) return
  event.stopPropagation()
  pressedBackdrop.value = false
  pressOrigin.value = { x: event.clientX, y: event.clientY }
  drag.value = handle
  selectedVertex.value = handle.kind === 'vertex' ? handle.index : undefined
  ;(event.target as Element).setPointerCapture?.(event.pointerId)
}

function onPointerMove(event: PointerEvent) {
  if (!drag.value || !editable.value) return
  const point = toNatural(event)
  if (!point) return
  if (drag.value.kind === 'target') patch({ target: point })
  else moveVertex(drag.value.index, point)
}

function onPointerUp(event: PointerEvent) {
  const origin = pressOrigin.value
  const moved = origin
    ? Math.hypot(event.clientX - origin.x, event.clientY - origin.y)
    : 0

  if (!drag.value && pressedBackdrop.value && moved < CLICK_SLOP) {
    const point = toNatural(event)
    if (point) {
      if (isPointRadius.value) patch({ target: point })
      else appendVertex(point)
    }
  }

  drag.value = undefined
  pressedBackdrop.value = false
  pressOrigin.value = undefined
}

const polygon = computed(() => config.value?.polygon ?? [])

function appendVertex(point: MapPoint) {
  const next = [...polygon.value, point]
  patch({ polygon: next })
  selectedVertex.value = next.length - 1
}

function moveVertex(index: number, point: MapPoint) {
  const next = [...polygon.value]
  if (!next[index]) return
  next[index] = point
  patch({ polygon: next })
}

function undoVertex() {
  const next = polygon.value.slice(0, -1)
  patch({ polygon: next })
  selectedVertex.value = next.length ? next.length - 1 : undefined
}

function removeSelectedVertex() {
  const index = selectedVertex.value
  if (index === undefined) return
  const next = polygon.value.filter((_, i) => i !== index)
  patch({ polygon: next })
  selectedVertex.value = undefined
}

async function clearPolygon() {
  const confirmed = await confirm({
    title: 'Tømme området?',
    description: 'Alle hjørnene du har satt blir fjernet.',
  })
  if (!confirmed) return
  selectedVertex.value = undefined
  patch({ polygon: [] })
}

/** What the numeric fields edit. */
const activePoint = computed<MapPoint | undefined>(() =>
  isPointRadius.value
    ? config.value?.target
    : selectedVertex.value !== undefined
      ? polygon.value[selectedVertex.value]
      : undefined,
)

function setActivePoint(axis: 'x' | 'y', value: number | undefined) {
  const current = activePoint.value
  if (!current || value === undefined || Number.isNaN(value)) return
  const max = axis === 'x' ? frame.value.width : frame.value.height
  const point = { ...current, [axis]: clamp(value, max) }
  if (isPointRadius.value) patch({ target: point })
  else if (selectedVertex.value !== undefined) {
    moveVertex(selectedVertex.value, point)
  }
}

function onNudge(event: KeyboardEvent) {
  if (!editable.value || !activePoint.value) return
  const step = event.shiftKey ? 10 : 1
  const delta: Record<string, [number, number]> = {
    ArrowLeft: [-step, 0],
    ArrowRight: [step, 0],
    ArrowUp: [0, -step],
    ArrowDown: [0, step],
  }
  const move = delta[event.key]
  if (!move) return
  event.preventDefault()
  setActivePoint('x', activePoint.value.x + move[0])
  setActivePoint('y', activePoint.value.y + move[1])
}

const scoringModeOptions = [
  {
    value: MapPinScoringMode.PointRadius,
    label: 'Avstand til et punkt',
    description:
      'Full poengsum nær det riktige punktet, fallende til null lenger unna.',
  },
  {
    value: MapPinScoringMode.Polygon,
    label: 'Innenfor et område',
    description: 'Full poengsum innenfor området du tegner, null utenfor.',
  },
]

const issue = computed(() =>
  config.value?.geometryUnavailable
    ? undefined
    : validateMapPinConfig(config.value),
)

const badVertices = computed(() => new Set(issue.value?.vertices ?? []))
const badEdges = computed(() => new Set(issue.value?.edges ?? []))

const polygonPoints = computed(() =>
  polygon.value.map((v) => `${v.x},${v.y}`).join(' '),
)
</script>

<template>
  <div class="space-y-3">
    <UFormField name="scoringMode" label="Hvordan svaret vurderes">
      <USelect
        :model-value="config?.scoringMode"
        :items="scoringModeOptions"
        :disabled="disabled || config?.geometryUnavailable"
        :ui="{ itemDescription: 'text-clip whitespace-normal' }"
        class="w-full"
        @update:model-value="(mode) => patch({ scoringMode: mode })"
      />
    </UFormField>

    <UAlert
      v-if="config?.geometryUnavailable"
      color="neutral"
      variant="subtle"
      icon="lucide:eye-off"
      title="Fasiten er skjult"
      description="Du har ikke tilgang til å se eller endre hvor det riktige svaret er. Resten av spørsmålet kan du fortsatt redigere."
    />

    <UAlert
      v-else-if="sizeMismatch"
      color="warning"
      variant="subtle"
      icon="lucide:triangle-alert"
      title="Kartbildet har endret størrelse"
      :description="`Svaret ble plassert på et ${sizeMismatch.stored.width} × ${sizeMismatch.stored.height}-kart, men bildet er nå ${sizeMismatch.loaded.width} × ${sizeMismatch.loaded.height}. Markeringen peker nå feil sted på kartet.`"
    >
      <template #actions>
        <UButton size="xs" variant="soft" @click="keepPlacement">
          Behold plasseringen
        </UButton>
        <UButton size="xs" variant="soft" @click="replacePlacement">
          Plasser på nytt
        </UButton>
      </template>
    </UAlert>

    <div
      v-if="!imageUrl"
      class="border-accented text-dimmed flex min-h-40 items-center justify-center rounded-lg border-2 border-dashed p-6 text-center text-sm"
    >
      Last opp et kartbilde først. Markeringen settes på det bildet.
    </div>

    <div
      v-else-if="loadState === 'error'"
      class="border-default space-y-3 rounded-lg border p-6 text-center"
    >
      <p class="text-muted text-sm">Kartbildet kunne ikke lastes.</p>
      <UButton size="xs" variant="soft" @click="reloadKey++">
        Prøv igjen
      </UButton>
    </div>

    <template v-else>
      <USkeleton v-if="loadState !== 'ready'" class="h-64 w-full rounded-lg" />

      <div
        class="border-default relative overflow-hidden rounded-lg border"
        :class="{ 'opacity-0': loadState !== 'ready' }"
      >
        <img
          :key="reloadKey"
          ref="imgEl"
          :src="imageUrl"
          alt="Kart"
          class="block h-auto w-full select-none"
          draggable="false"
          @load="readNaturalSize"
          @error="onImageError"
        />

        <svg
          v-if="hasFrame"
          ref="svgEl"
          class="absolute inset-0 size-full"
          :class="[
            editable ? 'cursor-crosshair' : 'cursor-default',
            sizeMismatch ? 'opacity-60' : '',
          ]"
          :viewBox="`0 0 ${frame.width} ${frame.height}`"
          preserveAspectRatio="none"
          style="touch-action: none"
          tabindex="0"
          @pointermove="onPointerMove"
          @pointerup="onPointerUp"
          @pointercancel="onPointerUp"
          @keydown="onNudge"
        >
          <rect
            :width="frame.width"
            :height="frame.height"
            fill="transparent"
            @pointerdown="onBackdropPointerDown"
          />

          <template v-if="isPointRadius && config?.target">
            <circle
              v-if="config.zeroPointsRadius"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.zeroPointsRadius"
              class="text-primary"
              fill="none"
              stroke="currentColor"
              stroke-dasharray="6 4"
              stroke-width="2"
              vector-effect="non-scaling-stroke"
            />
            <circle
              v-if="config.fullPointsRadius"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.fullPointsRadius"
              class="text-primary"
              fill="currentColor"
              fill-opacity="0.2"
              stroke="currentColor"
              stroke-width="2"
              vector-effect="non-scaling-stroke"
            />
            <circle
              :cx="config.target.x"
              :cy="config.target.y"
              :r="handleRadius"
              class="text-primary"
              :class="editable ? 'cursor-move' : ''"
              fill="currentColor"
              stroke="white"
              stroke-width="2"
              vector-effect="non-scaling-stroke"
              @pointerdown="onHandlePointerDown($event, { kind: 'target' })"
            />
          </template>

          <template v-else-if="!isPointRadius">
            <polygon
              v-if="polygon.length >= 3"
              :points="polygonPoints"
              class="text-primary"
              fill="currentColor"
              fill-opacity="0.2"
              stroke="currentColor"
              stroke-width="2"
              vector-effect="non-scaling-stroke"
            />
            <polyline
              v-else-if="polygon.length === 2"
              :points="polygonPoints"
              class="text-primary"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              vector-effect="non-scaling-stroke"
            />

            <!-- Drawn over the shape so a flagged edge is visible on it. -->
            <line
              v-for="(vertex, index) in polygon"
              v-show="badEdges.has(index)"
              :key="`edge-${index}`"
              :x1="vertex.x"
              :y1="vertex.y"
              :x2="polygon[(index + 1) % polygon.length]?.x"
              :y2="polygon[(index + 1) % polygon.length]?.y"
              class="text-error"
              stroke="currentColor"
              stroke-width="3"
              vector-effect="non-scaling-stroke"
            />

            <g v-for="(vertex, index) in polygon" :key="`vertex-${index}`">
              <circle
                :cx="vertex.x"
                :cy="vertex.y"
                :r="handleRadius"
                :class="[
                  badVertices.has(index) ? 'text-error' : 'text-primary',
                  editable ? 'cursor-move' : '',
                ]"
                fill="currentColor"
                :stroke="selectedVertex === index ? 'black' : 'white'"
                stroke-width="2"
                vector-effect="non-scaling-stroke"
                :aria-label="`Hjørne ${index + 1}`"
                @pointerdown="
                  onHandlePointerDown($event, { kind: 'vertex', index })
                "
              />
              <text
                :x="vertex.x + handleRadius * 1.4"
                :y="vertex.y - handleRadius * 0.6"
                :font-size="labelSize"
                class="fill-current text-white"
                stroke="black"
                stroke-width="3"
                paint-order="stroke"
                vector-effect="non-scaling-stroke"
              >
                {{ index + 1 }}
              </text>
            </g>
          </template>
        </svg>
      </div>

      <p v-if="issue" class="text-error text-sm">{{ issue.message }}</p>
      <p v-else-if="editable" class="text-muted text-xs">
        {{
          isPointRadius
            ? 'Klikk på kartet for å flytte det riktige svaret. Piltaster flytter ett piksel, med Shift ti.'
            : 'Klikk på kartet for å legge til hjørner. Dra et hjørne for å flytte det.'
        }}
      </p>

      <div v-if="!isPointRadius && editable" class="flex flex-wrap gap-2">
        <UButton
          size="xs"
          variant="ghost"
          icon="lucide:undo-2"
          :disabled="!polygon.length"
          @click="undoVertex"
        >
          Angre siste punkt
        </UButton>
        <UButton
          size="xs"
          variant="ghost"
          icon="lucide:x"
          :disabled="selectedVertex === undefined"
          @click="removeSelectedVertex"
        >
          Fjern valgt hjørne
        </UButton>
        <UButton
          size="xs"
          variant="ghost"
          color="error"
          icon="lucide:trash-2"
          :disabled="!polygon.length"
          @click="clearPolygon"
        >
          Tøm området
        </UButton>
      </div>

      <div v-if="isPointRadius" class="grid grid-cols-2 gap-4">
        <UFormField
          name="fullPointsRadius"
          label="Radius for full poengsum"
          help="Piksler. 0 gir full poengsum bare helt på punktet."
        >
          <UInputNumber
            :model-value="config?.fullPointsRadius"
            :min="0"
            :disabled="!editable"
            size="xl"
            class="w-full"
            @update:model-value="(v) => patch({ fullPointsRadius: v })"
          />
        </UFormField>
        <UFormField
          name="zeroPointsRadius"
          label="Radius for null poeng"
          help="Piksler. Poengsummen faller jevnt fra den indre til den ytre radiusen."
        >
          <UInputNumber
            :model-value="config?.zeroPointsRadius"
            :min="0"
            :disabled="!editable"
            size="xl"
            class="w-full"
            @update:model-value="(v) => patch({ zeroPointsRadius: v })"
          />
        </UFormField>
      </div>

      <!-- In place of zoom: the map is fitted to the dialog, so a single
           pixel is not always clickable. -->
      <div v-if="activePoint" class="grid grid-cols-2 gap-4">
        <UFormField
          name="pointX"
          :label="
            isPointRadius ? 'X' : `Hjørne ${(selectedVertex ?? 0) + 1} – X`
          "
        >
          <UInputNumber
            :model-value="activePoint.x"
            :min="0"
            :max="frame.width"
            :disabled="!editable"
            class="w-full"
            @update:model-value="(v) => setActivePoint('x', v)"
          />
        </UFormField>
        <UFormField
          name="pointY"
          :label="
            isPointRadius ? 'Y' : `Hjørne ${(selectedVertex ?? 0) + 1} – Y`
          "
        >
          <UInputNumber
            :model-value="activePoint.y"
            :min="0"
            :max="frame.height"
            :disabled="!editable"
            class="w-full"
            @update:model-value="(v) => setActivePoint('y', v)"
          />
        </UFormField>
      </div>

      <p v-if="loaded" class="text-dimmed text-xs">
        Kartet er {{ loaded.width }} × {{ loaded.height }} piksler.
      </p>
    </template>
  </div>
</template>
