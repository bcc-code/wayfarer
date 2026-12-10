<script setup lang="ts">
import {
  mapPinScore,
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
  /** The question's maximum points, for the score preview under the cursor. */
  points?: number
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
type Drag =
  | { kind: 'target' }
  | { kind: 'vertex'; index: number }
  | { kind: 'fullRadius' }
  | { kind: 'zeroRadius' }
  /** The whole area, moved as one; `from` and `vertices` are its start state. */
  | { kind: 'area'; from: MapPoint; vertices: MapPoint[] }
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
  const point = toNatural(event)
  if (!point) return

  const handle = drag.value
  if (!handle) {
    hoverPoint.value = point
    return
  }
  if (!editable.value) return

  switch (handle.kind) {
    case 'target':
      return patch({ target: point })
    case 'vertex':
      return moveVertex(handle.index, point)
    case 'fullRadius':
    case 'zeroRadius':
      return dragRadius(handle.kind, point)
    case 'area':
      return moveArea(handle, point)
  }
}

/** The radius is the distance from the target, kept on the right side of the other. */
function dragRadius(kind: 'fullRadius' | 'zeroRadius', point: MapPoint) {
  const target = config.value?.target
  if (!target) return
  const radius = Math.round(Math.hypot(point.x - target.x, point.y - target.y))

  if (kind === 'fullRadius') {
    const limit = (config.value?.zeroPointsRadius ?? Infinity) - 1
    patch({ fullPointsRadius: Math.max(0, Math.min(radius, limit)) })
  } else {
    const limit = (config.value?.fullPointsRadius ?? 0) + 1
    patch({ zeroPointsRadius: Math.max(radius, limit) })
  }
}

/** Shifts every vertex, clamped so the whole area stays on the map. */
function moveArea(handle: Extract<Drag, { kind: 'area' }>, point: MapPoint) {
  const xs = handle.vertices.map((v) => v.x)
  const ys = handle.vertices.map((v) => v.y)
  const shift = (delta: number, values: number[], extent: number) =>
    Math.max(
      -Math.min(...values),
      Math.min(delta, extent - Math.max(...values)),
    )

  const dx = shift(point.x - handle.from.x, xs, frame.value.width)
  const dy = shift(point.y - handle.from.y, ys, frame.value.height)

  patch({
    polygon: handle.vertices.map((v) => ({
      x: Math.round(v.x + dx),
      y: Math.round(v.y + dy),
    })),
  })
}

function onAreaPointerDown(event: PointerEvent) {
  const from = toNatural(event)
  if (!from) return
  onHandlePointerDown(event, {
    kind: 'area',
    from,
    vertices: polygon.value.map((v) => ({ ...v })),
  })
}

function onPointerUp(event: PointerEvent) {
  const origin = pressOrigin.value
  const moved = origin
    ? Math.hypot(event.clientX - origin.x, event.clientY - origin.y)
    : 0

  if (!drag.value && pressedBackdrop.value && moved < CLICK_SLOP) {
    const point = toNatural(event)
    if (point) {
      if (isPointRadius.value) setTarget(point)
      else appendVertex(point)
    }
  }

  drag.value = undefined
  pressedBackdrop.value = false
  pressOrigin.value = undefined
}

/**
 * Placing the target also seeds the radii, proportional to the map: they are
 * only adjustable by dragging their rings, and a ring of no size has nothing
 * to take hold of.
 */
function setTarget(target: MapPoint) {
  if (config.value?.zeroPointsRadius !== undefined) return patch({ target })

  const base = Math.min(frame.value.width, frame.value.height)
  patch({
    target,
    fullPointsRadius: Math.round(base * 0.04),
    zeroPointsRadius: Math.round(base * 0.2),
  })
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

const hoverPoint = ref<MapPoint>()

/**
 * What a pin dropped under the cursor would earn. Hidden while the config is
 * still unusable, when the number would be meaningless.
 */
const hoverScore = computed(() =>
  hoverPoint.value && !issue.value
    ? mapPinScore(config.value, props.points, hoverPoint.value)
    : undefined,
)

/** Flips the readout to the left of the cursor before it runs off the map. */
const hoverAnchor = computed(() =>
  hoverPoint.value && hoverPoint.value.x > frame.value.width * 0.75
    ? 'end'
    : 'start',
)

const badVertices = computed(() => new Set(issue.value?.vertices ?? []))
const badEdges = computed(() => new Set(issue.value?.edges ?? []))

const polygonPoints = computed(() =>
  polygon.value.map((v) => `${v.x},${v.y}`).join(' '),
)

/** Unique per instance, so two editors on a page don't share a gradient. */
const gradientId = useId()

/**
 * Where full points stop, as a fraction of the outer radius. The score falls
 * linearly with distance between the two rings, and a radial gradient ramps
 * linearly with radius, so one stop here matches the scoring exactly.
 */
const fullStop = computed(() => {
  const { fullPointsRadius: full, zeroPointsRadius: zero } = config.value ?? {}
  if (!zero || full === undefined) return 0
  return Math.min(1, Math.max(0, full / zero))
})

const hasFullRadius = computed(
  () => config.value?.fullPointsRadius !== undefined,
)
const hasZeroRadius = computed(
  () => config.value?.zeroPointsRadius !== undefined,
)

/**
 * The inner ring's knob sits on top and the outer ring's to the right, so
 * their labels never stack. The inner one keeps a minimum offset from the
 * target, or a radius of 0 would leave nothing to take hold of.
 */
const fullKnob = computed(() => {
  const target = config.value?.target
  if (!target || !hasFullRadius.value) return undefined
  const offset = Math.max(
    config.value!.fullPointsRadius!,
    handleRadius.value * 2.4,
  )
  return { x: target.x, y: target.y - offset }
})

const zeroKnob = computed(() => {
  const target = config.value?.target
  if (!target || !hasZeroRadius.value) return undefined
  return { x: target.x + config.value!.zeroPointsRadius!, y: target.y }
})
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
          @pointerleave="hoverPoint = undefined"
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
              v-if="hasZeroRadius"
              class="halo"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.zeroPointsRadius"
              stroke-dasharray="6 4"
              vector-effect="non-scaling-stroke"
            />
            <circle
              v-if="hasFullRadius"
              class="halo"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.fullPointsRadius"
              vector-effect="non-scaling-stroke"
            />

            <defs v-if="config.zeroPointsRadius">
              <radialGradient
                :id="gradientId"
                gradientUnits="userSpaceOnUse"
                :cx="config.target.x"
                :cy="config.target.y"
                :r="config.zeroPointsRadius"
              >
                <stop offset="0" stop-color="#38bdf8" stop-opacity="0.45" />
                <stop
                  :offset="fullStop"
                  stop-color="#38bdf8"
                  stop-opacity="0.45"
                />
                <stop offset="1" stop-color="#38bdf8" stop-opacity="0" />
              </radialGradient>
            </defs>
            <circle
              v-if="config.zeroPointsRadius"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.zeroPointsRadius"
              :fill="`url(#${gradientId})`"
              pointer-events="none"
            />
            <circle
              v-if="hasZeroRadius"
              class="ink"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.zeroPointsRadius"
              fill="none"
              stroke-dasharray="6 4"
              pointer-events="none"
              vector-effect="non-scaling-stroke"
            />
            <circle
              v-if="hasFullRadius"
              class="ink"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.fullPointsRadius"
              fill="none"
              pointer-events="none"
              vector-effect="non-scaling-stroke"
            />

            <!-- A fat transparent copy of each ring, so the ring itself can be
                 grabbed anywhere along it and not only at its knob. -->
            <circle
              v-if="editable && hasZeroRadius"
              class="grab-ring"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.zeroPointsRadius"
              vector-effect="non-scaling-stroke"
              @pointerdown="onHandlePointerDown($event, { kind: 'zeroRadius' })"
            />
            <circle
              v-if="editable && hasFullRadius"
              class="grab-ring"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="config.fullPointsRadius"
              vector-effect="non-scaling-stroke"
              @pointerdown="onHandlePointerDown($event, { kind: 'fullRadius' })"
            />

            <circle
              v-if="zeroKnob"
              class="knob"
              :class="editable ? 'cursor-ew-resize' : ''"
              :cx="zeroKnob.x"
              :cy="zeroKnob.y"
              :r="handleRadius * 0.8"
              vector-effect="non-scaling-stroke"
              aria-label="Radius for null poeng"
              @pointerdown="onHandlePointerDown($event, { kind: 'zeroRadius' })"
            />

            <circle
              v-if="fullKnob"
              class="knob"
              :class="editable ? 'cursor-ns-resize' : ''"
              :cx="fullKnob.x"
              :cy="fullKnob.y"
              :r="handleRadius * 0.8"
              vector-effect="non-scaling-stroke"
              aria-label="Radius for full poengsum"
              @pointerdown="onHandlePointerDown($event, { kind: 'fullRadius' })"
            />

            <circle
              class="knob"
              :class="editable ? 'cursor-move' : ''"
              :cx="config.target.x"
              :cy="config.target.y"
              :r="handleRadius"
              vector-effect="non-scaling-stroke"
              aria-label="Riktig svar"
              @pointerdown="onHandlePointerDown($event, { kind: 'target' })"
            />
          </template>

          <template v-else-if="!isPointRadius">
            <polygon
              v-if="polygon.length >= 3"
              class="halo"
              :points="polygonPoints"
              vector-effect="non-scaling-stroke"
            />
            <polyline
              v-else-if="polygon.length === 2"
              class="halo"
              :points="polygonPoints"
              vector-effect="non-scaling-stroke"
            />

            <polygon
              v-if="polygon.length >= 3"
              class="ink tint"
              :class="editable ? 'cursor-move' : ''"
              :points="polygonPoints"
              vector-effect="non-scaling-stroke"
              @pointerdown="editable && onAreaPointerDown($event)"
            />
            <polyline
              v-else-if="polygon.length === 2"
              class="ink"
              :points="polygonPoints"
              fill="none"
              pointer-events="none"
              vector-effect="non-scaling-stroke"
            />

            <!-- Drawn over the shape so a flagged edge is visible on it. -->
            <line
              v-for="(vertex, index) in polygon"
              v-show="badEdges.has(index)"
              :key="`edge-${index}`"
              class="ink-error"
              :x1="vertex.x"
              :y1="vertex.y"
              :x2="polygon[(index + 1) % polygon.length]?.x"
              :y2="polygon[(index + 1) % polygon.length]?.y"
              vector-effect="non-scaling-stroke"
            />

            <g v-for="(vertex, index) in polygon" :key="`vertex-${index}`">
              <circle
                class="knob"
                :class="[
                  badVertices.has(index) ? 'knob-error' : '',
                  selectedVertex === index ? 'knob-selected' : '',
                  editable ? 'cursor-move' : '',
                ]"
                :cx="vertex.x"
                :cy="vertex.y"
                :r="handleRadius"
                vector-effect="non-scaling-stroke"
                :aria-label="`Hjørne ${index + 1}`"
                @pointerdown="
                  onHandlePointerDown($event, { kind: 'vertex', index })
                "
              />
              <text
                class="label"
                :x="vertex.x + handleRadius * 1.4"
                :y="vertex.y - handleRadius * 0.6"
                :font-size="labelSize"
                stroke-width="3"
                paint-order="stroke"
                vector-effect="non-scaling-stroke"
              >
                {{ index + 1 }}
              </text>
            </g>
          </template>

          <text
            v-if="hoverScore !== undefined && hoverPoint"
            data-score-preview
            class="label"
            :x="
              hoverPoint.x +
              (hoverAnchor === 'end' ? -1 : 1) * handleRadius * 1.6
            "
            :y="hoverPoint.y - handleRadius * 1.2"
            :text-anchor="hoverAnchor"
            :font-size="labelSize"
            stroke-width="3"
            paint-order="stroke"
            vector-effect="non-scaling-stroke"
          >
            {{ hoverScore }} poeng
          </text>
        </svg>
      </div>

      <p v-if="issue" class="text-error text-sm">{{ issue.message }}</p>
      <p v-else-if="editable" class="text-muted text-xs">
        {{
          isPointRadius
            ? 'Klikk på kartet for å flytte det riktige svaret, og dra i ringene for å endre dem. Full poengsum innenfor den hele ringen, null utenfor den stiplede. Piltaster flytter svaret ett piksel, med Shift ti.'
            : 'Klikk utenfor området for å legge til hjørner. Dra et hjørne for å flytte det, eller dra området for å flytte alt.'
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

      <p v-if="loaded" class="text-dimmed text-xs">
        Kartet er {{ loaded.width }} × {{ loaded.height }} piksler.
      </p>
    </template>
  </div>
</template>

<style scoped>
/* The overlay sits on an arbitrary photo, so it carries its own contrast
   instead of a theme colour: a dark halo under every white stroke. */
.halo {
  fill: none;
  stroke: #000;
  stroke-opacity: 0.55;
  stroke-width: 6;
  pointer-events: none;
}

.ink {
  stroke: #fff;
  stroke-width: 2;
}

.ink-error {
  stroke: #f87171;
  stroke-width: 3;
  pointer-events: none;
}

.tint {
  fill: #38bdf8;
  fill-opacity: 0.25;
}

.knob {
  fill: #fff;
  stroke: #0f172a;
  stroke-width: 2;
}

.knob-selected {
  fill: #38bdf8;
}

.knob-error {
  fill: #f87171;
}

/* Invisible, wide, and on top of the ring it mirrors: lets the ring be grabbed
   anywhere along its circumference. */
.grab-ring {
  fill: none;
  stroke: transparent;
  stroke-width: 16;
  cursor: ew-resize;
}

.label {
  fill: #fff;
  stroke: #0f172a;
  pointer-events: none;
}
</style>
