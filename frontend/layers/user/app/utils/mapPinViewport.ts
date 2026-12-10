/**
 * The transform between a MAP_PIN question's map pixels and the screen:
 * `screen = natural × scale + offset`, per notes/quiz-map-pin-coordinates.md §2.
 * Offsets are in pixels relative to the viewing frame's top-left.
 *
 * Every name is prefixed `mapPin` because Nuxt merges each layer's `utils/`
 * into one auto-import registry, and the admin layer already exports a
 * `MapPoint` from its own map-pin helpers.
 */

export interface MapPinPoint {
  x: number
  y: number
}

export interface MapPinSize {
  width: number
  height: number
}

export interface MapPinViewport {
  scale: number
  /** Offset of the map's top-left corner within the frame. */
  x: number
  y: number
}

/** Movement below this still counts as a tap rather than a drag. */
export const MAP_PIN_TAP_SLOP = 4

const ZOOM_FACTOR = 6

const isUsable = (size: MapPinSize) => size.width > 0 && size.height > 0

/** The scale at which the whole map just fits inside the frame. */
export function mapPinFitScale(map: MapPinSize, view: MapPinSize): number {
  if (!isUsable(map) || !isUsable(view)) return 1
  return Math.min(view.width / map.width, view.height / map.height)
}

/**
 * Zooming out stops at the fitted map, which is what makes the clamp total.
 * The upper bound is at least 1 so a map far larger than the screen can still
 * be inspected pixel by pixel.
 */
export function mapPinScaleBounds(map: MapPinSize, view: MapPinSize) {
  const fit = mapPinFitScale(map, view)
  return { min: fit, max: Math.max(fit * ZOOM_FACTOR, 1) }
}

/** The offset that letterboxes the map in the frame. */
export function mapPinCenterOffset(
  map: MapPinSize,
  view: MapPinSize,
  scale: number,
): MapPinViewport {
  return {
    scale,
    x: (view.width - map.width * scale) / 2,
    y: (view.height - map.height * scale) / 2,
  }
}

export function mapPinFitViewport(
  map: MapPinSize,
  view: MapPinSize,
): MapPinViewport {
  return mapPinCenterOffset(map, view, mapPinFitScale(map, view))
}

/**
 * Keeps the map in the frame: centred along any axis it does not fill, and
 * edge-locked along any axis it overflows. No rubber-banding, so the result is
 * the same whatever route the gesture took to get there.
 */
export function mapPinClampViewport(
  viewport: MapPinViewport,
  map: MapPinSize,
  view: MapPinSize,
): MapPinViewport {
  const bounds = mapPinScaleBounds(map, view)
  const scale = Math.min(bounds.max, Math.max(bounds.min, viewport.scale))

  const axis = (offset: number, extent: number, rendered: number) =>
    rendered <= extent
      ? (extent - rendered) / 2
      : Math.max(extent - rendered, Math.min(0, offset))

  return {
    scale,
    x: axis(viewport.x, view.width, map.width * scale),
    y: axis(viewport.y, view.height, map.height * scale),
  }
}

/** Scales about a point on screen, leaving the map pixel under it in place. */
export function mapPinZoomAbout(
  viewport: MapPinViewport,
  focal: MapPinPoint,
  nextScale: number,
): MapPinViewport {
  if (viewport.scale <= 0) return viewport
  const ratio = nextScale / viewport.scale
  return {
    scale: nextScale,
    x: focal.x - (focal.x - viewport.x) * ratio,
    y: focal.y - (focal.y - viewport.y) * ratio,
  }
}

/**
 * A point in the frame as a whole map pixel, or undefined when the viewport
 * cannot describe one — so a pin that means nothing is never sent.
 */
export function mapPinScreenToNatural(
  point: MapPinPoint,
  viewport: MapPinViewport,
  map: MapPinSize,
): MapPinPoint | undefined {
  if (viewport.scale <= 0 || !isUsable(map)) return undefined

  const x = Math.round((point.x - viewport.x) / viewport.scale)
  const y = Math.round((point.y - viewport.y) / viewport.scale)
  if (!Number.isFinite(x) || !Number.isFinite(y)) return undefined

  return {
    x: Math.max(0, Math.min(map.width, x)),
    y: Math.max(0, Math.min(map.height, y)),
  }
}

/**
 * Whether a point in the frame lands on the map itself. The frame is larger
 * than the map whenever the map does not fill it, and a tap on that surround
 * should do nothing rather than pin the nearest edge.
 */
export function mapPinIsOnMap(
  point: MapPinPoint,
  viewport: MapPinViewport,
  map: MapPinSize,
): boolean {
  if (viewport.scale <= 0) return false
  const x = (point.x - viewport.x) / viewport.scale
  const y = (point.y - viewport.y) / viewport.scale
  return x >= 0 && y >= 0 && x <= map.width && y <= map.height
}

export function mapPinNaturalToScreen(
  point: MapPinPoint,
  viewport: MapPinViewport,
): MapPinPoint {
  return {
    x: point.x * viewport.scale + viewport.x,
    y: point.y * viewport.scale + viewport.y,
  }
}

/**
 * Panning is the gesture's start offset plus its total delta, never a sum of
 * steps: a dropped pointermove then costs nothing and error cannot accumulate.
 */
export function mapPinPanViewport(
  start: MapPinViewport,
  delta: MapPinPoint,
  map: MapPinSize,
  view: MapPinSize,
): MapPinViewport {
  return mapPinClampViewport(
    { scale: start.scale, x: start.x + delta.x, y: start.y + delta.y },
    map,
    view,
  )
}

export interface MapPinPinchStart {
  distance: number
  focal: MapPinPoint
  viewport: MapPinViewport
}

/**
 * One formula for both halves of a pinch: the fingers' spread sets the scale
 * about the point they started around, and the midpoint's own movement pans.
 * Anchored to the gesture's start, so a long pinch cannot drift.
 */
export function mapPinPinchViewport(
  start: MapPinPinchStart,
  a: MapPinPoint,
  b: MapPinPoint,
  map: MapPinSize,
  view: MapPinSize,
): MapPinViewport {
  if (start.distance <= 0 || start.viewport.scale <= 0) return start.viewport

  const bounds = mapPinScaleBounds(map, view)
  const distance = mapPinDistance(a, b)
  const scale = Math.min(
    bounds.max,
    Math.max(bounds.min, (start.viewport.scale * distance) / start.distance),
  )

  const ratio = scale / start.viewport.scale
  const focal = mapPinMidpoint(a, b)

  return mapPinClampViewport(
    {
      scale,
      x: focal.x - (start.focal.x - start.viewport.x) * ratio,
      y: focal.y - (start.focal.y - start.viewport.y) * ratio,
    },
    map,
    view,
  )
}

/**
 * Carries a viewport across a resize or rotation. Zoom is preserved relative
 * to the fitted scale rather than absolutely: rotating a phone changes what
 * fits by about half, and holding the absolute scale reads as a random jump.
 */
export function mapPinRebase(
  viewport: MapPinViewport,
  map: MapPinSize,
  previous: MapPinSize,
  next: MapPinSize,
): MapPinViewport {
  if (!isUsable(next) || !isUsable(map)) return viewport
  if (!isUsable(previous) || viewport.scale <= 0) {
    return mapPinFitViewport(map, next)
  }

  const zoom = viewport.scale / mapPinFitScale(map, previous)
  const bounds = mapPinScaleBounds(map, next)
  const scale = Math.min(
    bounds.max,
    Math.max(bounds.min, mapPinFitScale(map, next) * zoom),
  )

  const centre = {
    x: (previous.width / 2 - viewport.x) / viewport.scale,
    y: (previous.height / 2 - viewport.y) / viewport.scale,
  }

  return mapPinClampViewport(
    {
      scale,
      x: next.width / 2 - centre.x * scale,
      y: next.height / 2 - centre.y * scale,
    },
    map,
    next,
  )
}

export function mapPinDistance(a: MapPinPoint, b: MapPinPoint): number {
  return Math.hypot(b.x - a.x, b.y - a.y)
}

export function mapPinMidpoint(a: MapPinPoint, b: MapPinPoint): MapPinPoint {
  return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 }
}

export function mapPinExceedsSlop(
  a: MapPinPoint,
  b: MapPinPoint,
  slop = MAP_PIN_TAP_SLOP,
): boolean {
  return mapPinDistance(a, b) >= slop
}
