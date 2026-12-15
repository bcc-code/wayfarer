import type { Ref } from 'vue'
import {
  mapPinClampViewport,
  mapPinDistance,
  mapPinExceedsSlop,
  mapPinFitViewport,
  mapPinIsOnMap,
  mapPinMidpoint,
  mapPinPanViewport,
  mapPinPinchViewport,
  mapPinRebase,
  mapPinScaleBounds,
  mapPinScreenToNatural,
  mapPinZoomAbout,
  type MapPinPinchStart,
  type MapPinPoint,
  type MapPinSize,
  type MapPinViewport,
} from '../utils/mapPinViewport'

export interface MapPinViewportOptions {
  /** The frame the map is viewed through; also the coordinate origin. */
  element: Ref<HTMLElement | null>
  map: () => MapPinSize
  canPlace: () => boolean
  onPlace: (point: MapPinPoint) => void
}

type Gesture =
  | { kind: 'idle' }
  | {
      kind: 'press'
      id: number
      origin: MapPinPoint
      start: MapPinViewport
      moved: boolean
    }
  | { kind: 'pinch'; ids: [number, number]; start: MapPinPinchStart }

/**
 * Pan, pinch-zoom and tap-to-place over a map image, in the transform of
 * notes/quiz-map-pin-coordinates.md §2.
 */
export function useMapPinViewport(options: MapPinViewportOptions) {
  /** A scale of 0 means the frame has not been measured yet. */
  const viewport = ref<MapPinViewport>({ scale: 0, x: 0, y: 0 })
  const viewSize = ref<MapPinSize>({ width: 0, height: 0 })

  /** Read synchronously inside handlers; reactive would re-render per event. */
  const pointers = new Map<number, MapPinPoint>()
  let gesture: Gesture = { kind: 'idle' }

  const frameRect = () => options.element.value?.getBoundingClientRect()

  const toFrame = (event: PointerEvent): MapPinPoint => {
    const rect = frameRect()
    return {
      x: event.clientX - (rect?.left ?? 0),
      y: event.clientY - (rect?.top ?? 0),
    }
  }

  /**
   * A frame of no size means the question is hidden or mid-transition, and
   * measuring it would destroy the viewport — so leave it alone.
   */
  function measure() {
    const rect = frameRect()
    if (!rect || rect.width <= 0 || rect.height <= 0) return

    const next = { width: rect.width, height: rect.height }
    const map = options.map()
    if (map.width <= 0 || map.height <= 0) return

    if (viewport.value.scale <= 0) {
      viewport.value = mapPinFitViewport(map, next)
    } else if (
      next.width !== viewSize.value.width ||
      next.height !== viewSize.value.height
    ) {
      viewport.value = mapPinRebase(viewport.value, map, viewSize.value, next)
    }
    viewSize.value = next
  }

  function onPointerdown(event: PointerEvent) {
    // Measured here rather than only from an observer: the frame may have had
    // no size until now, and ResizeObserver is a no-op under test.
    measure()
    if (viewport.value.scale <= 0) return

    ;(event.target as Element).setPointerCapture?.(event.pointerId)
    pointers.set(event.pointerId, toFrame(event))

    const ids = [...pointers.keys()]
    if (ids.length === 1) {
      gesture = {
        kind: 'press',
        id: event.pointerId,
        origin: { x: event.clientX, y: event.clientY },
        start: viewport.value,
        moved: false,
      }
      return
    }

    if (ids.length >= 2) {
      const [a, b] = [pointers.get(ids[0]!)!, pointers.get(ids[1]!)!]
      gesture = {
        kind: 'pinch',
        ids: [ids[0]!, ids[1]!],
        start: {
          distance: mapPinDistance(a, b),
          focal: mapPinMidpoint(a, b),
          viewport: viewport.value,
        },
      }
    }
  }

  function onPointermove(event: PointerEvent) {
    if (!pointers.has(event.pointerId)) return
    pointers.set(event.pointerId, toFrame(event))

    const map = options.map()

    if (gesture.kind === 'pinch') {
      const a = pointers.get(gesture.ids[0])
      const b = pointers.get(gesture.ids[1])
      if (!a || !b) return
      viewport.value = mapPinPinchViewport(
        gesture.start,
        a,
        b,
        map,
        viewSize.value,
      )
      return
    }

    if (gesture.kind === 'press' && gesture.id === event.pointerId) {
      const now = { x: event.clientX, y: event.clientY }
      if (!gesture.moved && mapPinExceedsSlop(gesture.origin, now)) {
        gesture.moved = true
      }
      if (!gesture.moved) return
      // Deltas in client space, so a frame that moves under the finger — a
      // page transition, say — cannot feed its own motion back in.
      viewport.value = mapPinPanViewport(
        gesture.start,
        { x: now.x - gesture.origin.x, y: now.y - gesture.origin.y },
        map,
        viewSize.value,
      )
    }
  }

  function onPointerup(event: PointerEvent) {
    const tracked = pointers.delete(event.pointerId)
    ;(event.target as Element).releasePointerCapture?.(event.pointerId)
    if (!tracked) return

    if (
      gesture.kind === 'press' &&
      !gesture.moved &&
      pointers.size === 0 &&
      options.canPlace()
    ) {
      const frame = toFrame(event)
      const map = options.map()
      if (mapPinIsOnMap(frame, viewport.value, map)) {
        const point = mapPinScreenToNatural(frame, viewport.value, map)
        if (point) options.onPlace(point)
      }
    }

    if (gesture.kind === 'pinch') {
      const [remaining] = [...pointers.keys()]
      if (remaining !== undefined) {
        // Carry on as a pan from where the remaining finger is, or the map
        // jumps on lift. `moved` keeps the lift from reading as a tap.
        gesture = {
          kind: 'press',
          id: remaining,
          origin: {
            x: (frameRect()?.left ?? 0) + pointers.get(remaining)!.x,
            y: (frameRect()?.top ?? 0) + pointers.get(remaining)!.y,
          },
          start: viewport.value,
          moved: true,
        }
        return
      }
    }

    if (pointers.size === 0) gesture = { kind: 'idle' }
  }

  function onWheel(event: WheelEvent) {
    measure()
    if (viewport.value.scale <= 0) return
    event.preventDefault()

    const rect = frameRect()
    const focal = {
      x: event.clientX - (rect?.left ?? 0),
      y: event.clientY - (rect?.top ?? 0),
    }
    const map = options.map()
    const bounds = mapPinScaleBounds(map, viewSize.value)
    const next = Math.min(
      bounds.max,
      Math.max(
        bounds.min,
        viewport.value.scale * Math.exp(-event.deltaY * 0.0025),
      ),
    )

    viewport.value = mapPinClampViewport(
      mapPinZoomAbout(viewport.value, focal, next),
      map,
      viewSize.value,
    )
  }

  const isZoomed = computed(
    () =>
      viewport.value.scale >
      mapPinScaleBounds(options.map(), viewSize.value).min + 0.0001,
  )

  function resetView() {
    if (viewport.value.scale <= 0) return
    viewport.value = mapPinFitViewport(options.map(), viewSize.value)
  }

  onMounted(() => nextTick(measure))
  useResizeObserver(options.element, measure)
  useEventListener('resize', measure)
  useEventListener('orientationchange', measure)

  return {
    viewport,
    viewSize,
    isZoomed,
    resetView,
    measure,
    bindings: {
      onPointerdown,
      onPointermove,
      onPointerup,
      onPointercancel: onPointerup,
      onWheel,
    },
  }
}
