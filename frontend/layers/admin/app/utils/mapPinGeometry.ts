import { MapPinScoringMode } from '~/api/generated'
import type { MapPinConfigInput } from '~/api/generated'

/**
 * Ported from `backend/internal/services/quizgrading/mappin.go`; function
 * names and the order of the checks match it so the two can be diffed by eye.
 * Coordinates are whole natural pixels of the map image — see
 * `notes/quiz-map-pin-coordinates.md`.
 */

export const MAP_PIN_MAX_SIZE = 100_000
export const MAP_PIN_MAX_VERTICES = 100

export interface MapPoint {
  x: number
  y: number
}

export interface MapPinFormData {
  scoringMode: MapPinScoringMode
  /**
   * The map the pin is placed on, which the question's own `image` is not:
   * that is the picture above the question text, as on every other type.
   */
  imageUrl?: string
  /**
   * The frame the coordinates below live in. Only the editor writes it, and
   * only on first placement or a confirmed image swap: the backend compares
   * the whole config to decide whether an answered question was changed.
   */
  mapWidth?: number
  mapHeight?: number
  target?: MapPoint
  fullPointsRadius?: number
  zeroPointsRadius?: number
  polygon?: MapPoint[]
  /**
   * The server withheld the geometry — it is manager-gated, but the quiz page
   * only requires `projects:view`. The save then omits `mapPin` entirely, so
   * such a viewer can still edit the rest of the quiz.
   */
  geometryUnavailable?: boolean
}

/** `vertices` and `edges` are 0-based; the message numbers them from 1. */
export interface MapPinIssue {
  field: string
  message: string
  vertices?: number[]
  edges?: number[]
}

const issue = (
  field: string,
  message: string,
  extra?: Pick<MapPinIssue, 'vertices' | 'edges'>,
): MapPinIssue => ({ field, message, ...extra })

const samePoint = (a: MapPoint, b: MapPoint) => a.x === b.x && a.y === b.y

/**
 * The z component of (a−o) × (b−o). Exact in a double: MAP_PIN_MAX_SIZE caps
 * the products at 1e10 and the sums in `doubledArea` at 2e12, well inside
 * 2^53 — so no BigInt and no epsilon anywhere in this file.
 */
export function cross(o: MapPoint, a: MapPoint, b: MapPoint): number {
  return (a.x - o.x) * (b.y - o.y) - (a.y - o.y) * (b.x - o.x)
}

export function onSegment(p: MapPoint, a: MapPoint, b: MapPoint): boolean {
  return (
    cross(a, b, p) === 0 &&
    Math.min(a.x, b.x) <= p.x &&
    p.x <= Math.max(a.x, b.x) &&
    Math.min(a.y, b.y) <= p.y &&
    p.y <= Math.max(a.y, b.y)
  )
}

export function segmentsTouch(
  a: MapPoint,
  b: MapPoint,
  c: MapPoint,
  d: MapPoint,
): boolean {
  const d1 = cross(c, d, a)
  const d2 = cross(c, d, b)
  const d3 = cross(a, b, c)
  const d4 = cross(a, b, d)

  if (
    ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
    ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
  ) {
    return true
  }

  return (
    (d1 === 0 && onSegment(a, c, d)) ||
    (d2 === 0 && onSegment(b, c, d)) ||
    (d3 === 0 && onSegment(c, a, b)) ||
    (d4 === 0 && onSegment(d, a, b))
  )
}

/** Shoelace, doubled so it stays an integer. */
export function doubledArea(vertices: MapPoint[]): number {
  let sum = 0
  for (let i = 0; i < vertices.length; i++) {
    const a = vertices[i]!
    const b = vertices[(i + 1) % vertices.length]!
    sum += a.x * b.y - b.x * a.y
  }
  return Math.abs(sum)
}

/** Either winding, concave included. */
export function pointInPolygon(p: MapPoint, polygon: MapPoint[]): boolean {
  const n = polygon.length
  for (let i = 0; i < n; i++) {
    if (onSegment(p, polygon[i]!, polygon[(i + 1) % n]!)) return true
  }

  // Crossing number. Each edge spans the half-open y range above its lower
  // end, so a ray through a vertex is counted consistently.
  let inside = false
  for (let i = 0, j = n - 1; i < n; j = i, i++) {
    const a = polygon[i]!
    const b = polygon[j]!
    if (a.y > p.y !== b.y > p.y) {
      const dy = b.y - a.y
      const lhs = (p.x - a.x) * dy
      const rhs = (p.y - a.y) * (b.x - a.x)
      if ((dy > 0 && lhs < rhs) || (dy < 0 && lhs > rhs)) inside = !inside
    }
  }
  return inside
}

function checkInBounds(
  field: string,
  label: string,
  p: MapPoint,
  width: number,
  height: number,
  extra?: Pick<MapPinIssue, 'vertices'>,
): MapPinIssue | undefined {
  if (p.x < 0 || p.y < 0 || p.x > width || p.y > height) {
    return issue(field, `${label} ligger utenfor kartet.`, extra)
  }
  return undefined
}

/** Strips a closing vertex, then checks the rest is a simple polygon on the map. */
export function normalizePolygon(
  polygon: MapPoint[] | undefined,
  width: number,
  height: number,
): { vertices?: MapPoint[]; issue?: MapPinIssue } {
  if (!polygon) {
    return { issue: issue('polygon', 'Tegn området på kartet.') }
  }

  let vertices = polygon
  if (
    vertices.length > 1 &&
    samePoint(vertices[0]!, vertices[vertices.length - 1]!)
  ) {
    vertices = vertices.slice(0, -1)
  }
  const n = vertices.length

  if (n < 3) {
    return { issue: issue('polygon', 'Området trenger minst 3 hjørner.') }
  }
  if (n > MAP_PIN_MAX_VERTICES) {
    return {
      issue: issue(
        'polygon',
        `Området kan ha høyst ${MAP_PIN_MAX_VERTICES} hjørner.`,
      ),
    }
  }

  for (let i = 0; i < n; i++) {
    const out = checkInBounds(
      `polygon[${i}]`,
      `Hjørne ${i + 1}`,
      vertices[i]!,
      width,
      height,
      { vertices: [i] },
    )
    if (out) return { issue: out }
  }

  for (let i = 0; i < n; i++) {
    for (let j = i + 1; j < n; j++) {
      if (samePoint(vertices[i]!, vertices[j]!)) {
        return {
          issue: issue(
            'polygon',
            `Hjørne ${i + 1} og ${j + 1} er samme punkt.`,
            { vertices: [i, j] },
          ),
        }
      }
    }
  }

  if (doubledArea(vertices) === 0) {
    return {
      issue: issue(
        'polygon',
        'Området har ingen flate – hjørnene ligger på én linje.',
      ),
    }
  }

  // Adjacent edges are skipped: a spike doubling back over its neighbour
  // leaves one edge's far end on the other, which a non-adjacent pair catches.
  for (let i = 0; i < n; i++) {
    const a = vertices[i]!
    const b = vertices[(i + 1) % n]!
    for (let j = i + 2; j < n; j++) {
      // The first and last edges share vertex 0, so they are adjacent too.
      if (i === 0 && j === n - 1) continue
      const c = vertices[j]!
      const d = vertices[(j + 1) % n]!
      if (segmentsTouch(a, b, c, d)) {
        return {
          issue: issue(
            'polygon',
            `Kant ${i + 1} og kant ${j + 1} krysser hverandre. Området kan ikke krysse seg selv.`,
            { edges: [i, j] },
          ),
        }
      }
    }
  }

  return { vertices: vertices.map((v) => ({ x: v.x, y: v.y })) }
}

/**
 * The points a pin at `point` would earn, mirroring `MapPinScore` in the Go,
 * or undefined when the config cannot score yet. (The Go also returns the
 * distance, which only its results page needs.)
 */
export function mapPinScore(
  config: MapPinFormData | undefined,
  maxPoints: number | undefined,
  point: MapPoint,
): number | undefined {
  if (!config || !isSet(maxPoints) || maxPoints < 0) return undefined

  const { mapWidth: width, mapHeight: height } = config
  if (!isSet(width) || !isSet(height)) return undefined
  if (point.x < 0 || point.y < 0 || point.x > width || point.y > height) {
    return undefined
  }

  if (config.scoringMode === MapPinScoringMode.PointRadius) {
    const { target, fullPointsRadius: full, zeroPointsRadius: zero } = config
    if (!target || !isSet(full) || !isSet(zero) || zero <= full)
      return undefined

    const distance = Math.hypot(point.x - target.x, point.y - target.y)
    if (distance <= full) return maxPoints
    if (distance >= zero) return 0
    return Math.round((maxPoints * (zero - distance)) / (zero - full))
  }

  const polygon = config.polygon
  if (!polygon || polygon.length < 3) return undefined
  return pointInPolygon(point, polygon) ? maxPoints : 0
}

const isSet = (value: number | undefined): value is number =>
  value !== undefined && value !== null && !Number.isNaN(value)

/**
 * Unlike the Go, the *inactive* mode's fields are ignored rather than
 * rejected: the editor keeps both drafts alive while the dialog is open, and
 * `mapPinConfigInput` strips them before anything is sent.
 */
export function validateMapPinConfig(
  config?: MapPinFormData,
): MapPinIssue | undefined {
  if (!config) {
    return issue('mapPin', 'Kartspørsmålet mangler oppsett.')
  }

  const { mapWidth: width, mapHeight: height } = config
  if (!isSet(width) || width <= 0 || width > MAP_PIN_MAX_SIZE) {
    return issue('mapWidth', 'Kartspørsmålet mangler et kartbilde.')
  }
  if (!isSet(height) || height <= 0 || height > MAP_PIN_MAX_SIZE) {
    return issue('mapHeight', 'Kartspørsmålet mangler et kartbilde.')
  }

  if (config.scoringMode === MapPinScoringMode.PointRadius) {
    if (!config.target) {
      return issue('target', 'Plasser det riktige svaret på kartet.')
    }
    const out = checkInBounds(
      'target',
      'Det riktige svaret',
      config.target,
      width,
      height,
    )
    if (out) return out

    if (!isSet(config.fullPointsRadius) || config.fullPointsRadius < 0) {
      return issue(
        'fullPointsRadius',
        'Radius for full poengsum må være minst 0.',
      )
    }
    if (!isSet(config.zeroPointsRadius)) {
      return issue('zeroPointsRadius', 'Sett en radius for null poeng.')
    }
    if (config.zeroPointsRadius <= config.fullPointsRadius) {
      return issue(
        'zeroPointsRadius',
        'Radius for full poengsum må være mindre enn radius for null poeng.',
      )
    }
    return undefined
  }

  if (config.scoringMode === MapPinScoringMode.Polygon) {
    return normalizePolygon(config.polygon, width, height).issue
  }

  return issue('scoringMode', 'Velg hvordan svaret skal vurderes.')
}

export function mapPinErrorMessage(
  config?: MapPinFormData,
): string | undefined {
  return validateMapPinConfig(config)?.message
}

const round = (value: number | undefined) =>
  isSet(value) ? Math.round(value) : undefined

/** Only the active mode's fields, whole pixels, no closing vertex. */
export function cleanMapPinForm(
  config?: MapPinFormData,
): MapPinFormData | undefined {
  if (!config) return undefined
  if (config.geometryUnavailable) return { ...config }

  const base: MapPinFormData = {
    scoringMode: config.scoringMode,
    imageUrl: config.imageUrl,
    mapWidth: round(config.mapWidth),
    mapHeight: round(config.mapHeight),
  }

  if (config.scoringMode === MapPinScoringMode.PointRadius) {
    return {
      ...base,
      target: config.target
        ? { x: Math.round(config.target.x), y: Math.round(config.target.y) }
        : undefined,
      fullPointsRadius: round(config.fullPointsRadius),
      zeroPointsRadius: round(config.zeroPointsRadius),
    }
  }

  const normalized =
    isSet(base.mapWidth) && isSet(base.mapHeight)
      ? normalizePolygon(config.polygon, base.mapWidth, base.mapHeight).vertices
      : undefined

  return {
    ...base,
    polygon:
      normalized ??
      config.polygon?.map((v) => ({ x: Math.round(v.x), y: Math.round(v.y) })),
  }
}

/**
 * The `mapPin` argument of addQuizQuestion / updateQuizQuestion.
 *
 * The other mode's fields are rejected by the backend rather than ignored, so
 * only the active mode's are sent. Points are rebuilt as plain `{ x, y }`:
 * one read back through codegen carries a `__typename`, which `MapPointInput`
 * rejects. Vertex order and winding are left exactly as stored — the backend
 * compares them to decide whether an answered question was changed.
 */
export function mapPinConfigInput(
  config?: MapPinFormData,
): MapPinConfigInput | undefined {
  if (!config || config.geometryUnavailable) return undefined

  const cleaned = cleanMapPinForm(config)
  if (!cleaned || !isSet(cleaned.mapWidth) || !isSet(cleaned.mapHeight)) {
    return undefined
  }

  const base = {
    scoringMode: cleaned.scoringMode,
    // Blank, not omitted: the update replaces the whole map config, so an
    // omitted URL would be stored as no map rather than left alone.
    imageUrl: cleaned.imageUrl ?? '',
    mapWidth: cleaned.mapWidth,
    mapHeight: cleaned.mapHeight,
  }

  if (cleaned.scoringMode === MapPinScoringMode.PointRadius) {
    if (
      !cleaned.target ||
      !isSet(cleaned.fullPointsRadius) ||
      !isSet(cleaned.zeroPointsRadius)
    ) {
      return undefined
    }
    return {
      ...base,
      target: { x: cleaned.target.x, y: cleaned.target.y },
      fullPointsRadius: cleaned.fullPointsRadius,
      zeroPointsRadius: cleaned.zeroPointsRadius,
    }
  }

  if (!cleaned.polygon?.length) return undefined
  return {
    ...base,
    polygon: cleaned.polygon.map((v) => ({ x: v.x, y: v.y })),
  }
}
