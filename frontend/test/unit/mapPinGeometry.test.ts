import { describe, it, expect } from 'vitest'
import { MapPinScoringMode } from '../../app/api/generated'
import {
  cleanMapPinForm,
  doubledArea,
  mapPinConfigInput,
  mapPinScore,
  normalizePolygon,
  pointInPolygon,
  validateMapPinConfig,
  type MapPinFormData,
  type MapPoint,
} from '../../layers/admin/app/utils/mapPinGeometry'

const WIDTH = 1000
const HEIGHT = 800

const p = (x: number, y: number): MapPoint => ({ x, y })

const MAP = 'https://cdn.test/temple.png'

const polygonConfig = (polygon: MapPoint[]): MapPinFormData => ({
  scoringMode: MapPinScoringMode.Polygon,
  imageUrl: MAP,
  mapWidth: WIDTH,
  mapHeight: HEIGHT,
  polygon,
})

const pointConfig = (
  overrides: Partial<MapPinFormData> = {},
): MapPinFormData => ({
  scoringMode: MapPinScoringMode.PointRadius,
  imageUrl: MAP,
  mapWidth: WIDTH,
  mapHeight: HEIGHT,
  target: p(400, 300),
  fullPointsRadius: 40,
  zeroPointsRadius: 200,
  ...overrides,
})

const square = [p(100, 100), p(300, 100), p(300, 300), p(100, 300)]

describe('normalizePolygon', () => {
  it('accepts a plain square', () => {
    // Without the i === 0 && j === n-1 skip this reads as self-intersecting:
    // the first and last edges share vertex 0.
    const { vertices, issue } = normalizePolygon(square, WIDTH, HEIGHT)
    expect(issue).toBeUndefined()
    expect(vertices).toHaveLength(4)
  })

  it('strips a closing vertex equal to the first', () => {
    const { vertices, issue } = normalizePolygon(
      [...square, p(100, 100)],
      WIDTH,
      HEIGHT,
    )
    expect(issue).toBeUndefined()
    expect(vertices).toHaveLength(4)
  })

  it('accepts a concave polygon', () => {
    const concave = [p(0, 0), p(400, 0), p(400, 400), p(200, 100), p(0, 400)]
    expect(normalizePolygon(concave, WIDTH, HEIGHT).issue).toBeUndefined()
  })

  it('accepts either winding', () => {
    const clockwise = [...square].reverse()
    expect(normalizePolygon(clockwise, WIDTH, HEIGHT).issue).toBeUndefined()
  })

  it('accepts a collinear vertex in the middle of an edge', () => {
    const withMidpoint = [
      p(100, 100),
      p(200, 100),
      p(300, 100),
      p(300, 300),
      p(100, 300),
    ]
    expect(normalizePolygon(withMidpoint, WIDTH, HEIGHT).issue).toBeUndefined()
  })

  it('rejects fewer than three vertices', () => {
    const { issue } = normalizePolygon([p(0, 0), p(10, 10)], WIDTH, HEIGHT)
    expect(issue?.message).toContain('minst 3 hjørner')
  })

  it('rejects more than 100 vertices', () => {
    // A convex fan on a circle, so only the count can be at fault.
    const many = Array.from({ length: 101 }, (_, i) => {
      const angle = (2 * Math.PI * i) / 101
      return p(
        Math.round(400 + 300 * Math.cos(angle)),
        Math.round(400 + 300 * Math.sin(angle)),
      )
    })
    expect(normalizePolygon(many, WIDTH, HEIGHT).issue?.message).toContain(
      'høyst 100 hjørner',
    )
  })

  it('rejects a vertex outside the map and names it', () => {
    const { issue } = normalizePolygon(
      [p(100, 100), p(WIDTH + 1, 100), p(100, 300)],
      WIDTH,
      HEIGHT,
    )
    expect(issue?.message).toBe('Hjørne 2 ligger utenfor kartet.')
    expect(issue?.vertices).toEqual([1])
  })

  it('rejects adjacent duplicate vertices', () => {
    const { issue } = normalizePolygon(
      [p(100, 100), p(100, 100), p(300, 100), p(300, 300)],
      WIDTH,
      HEIGHT,
    )
    expect(issue?.message).toBe('Hjørne 1 og 2 er samme punkt.')
  })

  it('rejects non-adjacent duplicate vertices', () => {
    const { issue } = normalizePolygon(
      [p(100, 100), p(300, 100), p(100, 100), p(300, 300)],
      WIDTH,
      HEIGHT,
    )
    expect(issue?.message).toBe('Hjørne 1 og 3 er samme punkt.')
    expect(issue?.vertices).toEqual([0, 2])
  })

  it('rejects a collinear triangle (zero area)', () => {
    const { issue } = normalizePolygon(
      [p(100, 100), p(200, 100), p(300, 100)],
      WIDTH,
      HEIGHT,
    )
    expect(issue?.message).toContain('ingen flate')
  })

  it('rejects a bow-tie', () => {
    // Asymmetric on purpose: a symmetric bow-tie has zero area, which the
    // earlier check catches instead.
    const { issue } = normalizePolygon(
      [p(100, 100), p(300, 300), p(300, 100), p(100, 400)],
      WIDTH,
      HEIGHT,
    )
    expect(issue?.message).toContain('krysser hverandre')
    expect(issue?.edges).toHaveLength(2)
  })

  it('rejects a backtracking spike', () => {
    const spike = [
      p(100, 100),
      p(300, 100),
      p(200, 100),
      p(200, 300),
      p(100, 300),
    ]
    expect(normalizePolygon(spike, WIDTH, HEIGHT).issue).toBeDefined()
  })

  it('requires a polygon at all', () => {
    expect(normalizePolygon(undefined, WIDTH, HEIGHT).issue?.field).toBe(
      'polygon',
    )
  })
})

describe('doubledArea', () => {
  it('is twice the area, regardless of winding', () => {
    expect(doubledArea(square)).toBe(2 * 200 * 200)
    expect(doubledArea([...square].reverse())).toBe(2 * 200 * 200)
  })
})

describe('pointInPolygon', () => {
  const concave = [p(0, 0), p(400, 0), p(400, 400), p(200, 100), p(0, 400)]

  it('finds a point inside', () => {
    expect(pointInPolygon(p(200, 200), square)).toBe(true)
  })

  it('finds a point outside', () => {
    expect(pointInPolygon(p(50, 50), square)).toBe(false)
  })

  it('counts a point exactly on an edge as inside', () => {
    expect(pointInPolygon(p(200, 100), square)).toBe(true)
  })

  it('counts a point exactly on a vertex as inside', () => {
    expect(pointInPolygon(p(100, 100), square)).toBe(true)
  })

  it('excludes the re-entrant notch of a concave polygon', () => {
    // At y = 300 the shape is solid from 0 to ~67 and from ~333 to 400.
    expect(pointInPolygon(p(200, 300), concave)).toBe(false)
    expect(pointInPolygon(p(30, 300), concave)).toBe(true)
    expect(pointInPolygon(p(380, 300), concave)).toBe(true)
  })

  it('handles a ray grazing a vertex', () => {
    // y = 0 passes exactly through two peak vertices of the square's top edge.
    expect(pointInPolygon(p(0, 0), square)).toBe(false)
  })
})

describe('validateMapPinConfig — POINT_RADIUS', () => {
  it('accepts a complete config', () => {
    expect(validateMapPinConfig(pointConfig())).toBeUndefined()
  })

  it('accepts fullPointsRadius of 0', () => {
    expect(
      validateMapPinConfig(pointConfig({ fullPointsRadius: 0 })),
    ).toBeUndefined()
  })

  it('requires a target', () => {
    expect(
      validateMapPinConfig(pointConfig({ target: undefined }))?.message,
    ).toBe('Plasser det riktige svaret på kartet.')
  })

  it('rejects a target outside the map', () => {
    expect(
      validateMapPinConfig(pointConfig({ target: p(WIDTH + 1, 10) }))?.field,
    ).toBe('target')
  })

  it('rejects a negative fullPointsRadius', () => {
    expect(
      validateMapPinConfig(pointConfig({ fullPointsRadius: -1 }))?.field,
    ).toBe('fullPointsRadius')
  })

  it('rejects zeroPointsRadius at or below fullPointsRadius', () => {
    expect(
      validateMapPinConfig(pointConfig({ zeroPointsRadius: 40 }))?.message,
    ).toContain('mindre enn radius for null poeng')
  })

  it('ignores a leftover polygon draft from the other mode', () => {
    // The editor keeps both drafts; the send path strips the inactive one.
    expect(
      validateMapPinConfig(pointConfig({ polygon: square })),
    ).toBeUndefined()
  })
})

describe('validateMapPinConfig — POLYGON', () => {
  it('accepts a valid area', () => {
    expect(validateMapPinConfig(polygonConfig(square))).toBeUndefined()
  })

  it('reports the polygon issue', () => {
    expect(
      validateMapPinConfig(polygonConfig([p(0, 0), p(10, 10)]))?.message,
    ).toContain('minst 3 hjørner')
  })

  it('ignores a leftover target draft from the other mode', () => {
    expect(
      validateMapPinConfig({ ...polygonConfig(square), target: p(1, 1) }),
    ).toBeUndefined()
  })
})

describe('validateMapPinConfig — map size', () => {
  // The map URL itself is checked by validateQuizQuestion: this mirrors the
  // Go, which only ever sees the geometry.
  it('rejects a missing size as a missing map image', () => {
    expect(
      validateMapPinConfig({ ...pointConfig(), mapWidth: undefined })?.message,
    ).toBe('Kartspørsmålet mangler et kartbilde.')
  })

  it('rejects a zero size', () => {
    expect(
      validateMapPinConfig({ ...pointConfig(), mapHeight: 0 })?.field,
    ).toBe('mapHeight')
  })

  it('rejects a size beyond the cap', () => {
    expect(
      validateMapPinConfig({ ...pointConfig(), mapWidth: 100_001 })?.field,
    ).toBe('mapWidth')
  })
})

describe('cleanMapPinForm', () => {
  it('drops the inactive mode fields and rounds coordinates', () => {
    const cleaned = cleanMapPinForm(
      pointConfig({
        target: p(400.4, 299.6),
        fullPointsRadius: 39.7,
        polygon: square,
      }),
    )
    expect(cleaned?.target).toEqual({ x: 400, y: 300 })
    expect(cleaned?.fullPointsRadius).toBe(40)
    expect(cleaned?.polygon).toBeUndefined()
  })

  it('strips a polygon closing vertex', () => {
    const cleaned = cleanMapPinForm(polygonConfig([...square, p(100, 100)]))
    expect(cleaned?.polygon).toHaveLength(4)
    expect(cleaned?.target).toBeUndefined()
  })

  it('keeps an unavailable config untouched', () => {
    const config: MapPinFormData = {
      scoringMode: MapPinScoringMode.Polygon,
      geometryUnavailable: true,
    }
    expect(cleanMapPinForm(config)).toEqual(config)
  })
})

describe('mapPinConfigInput', () => {
  it('emits only the POINT_RADIUS fields', () => {
    const input = mapPinConfigInput(pointConfig({ polygon: square }))
    expect(input).toEqual({
      scoringMode: MapPinScoringMode.PointRadius,
      imageUrl: MAP,
      mapWidth: WIDTH,
      mapHeight: HEIGHT,
      target: { x: 400, y: 300 },
      fullPointsRadius: 40,
      zeroPointsRadius: 200,
    })
    expect(input).not.toHaveProperty('polygon')
  })

  it('emits only the POLYGON fields', () => {
    const input = mapPinConfigInput({
      ...polygonConfig(square),
      target: p(1, 1),
      fullPointsRadius: 10,
    })
    expect(input?.imageUrl).toBe(MAP)
    expect(input?.polygon).toHaveLength(4)
    expect(input).not.toHaveProperty('target')
    expect(input).not.toHaveProperty('fullPointsRadius')
    expect(input).not.toHaveProperty('zeroPointsRadius')
  })

  it('preserves vertex order and starting vertex', () => {
    // The backend compares the config to decide whether an answered question
    // was changed, so a reordered polygon would read as a change.
    expect(mapPinConfigInput(polygonConfig(square))?.polygon).toEqual(
      square.map((v) => ({ x: v.x, y: v.y })),
    )
  })

  it('strips __typename from a point read back through codegen', () => {
    const fromServer = {
      ...pointConfig(),
      target: { __typename: 'MapPoint', x: 400, y: 300 } as unknown as MapPoint,
    }
    expect(mapPinConfigInput(fromServer)?.target).toEqual({ x: 400, y: 300 })
  })

  // Omitted, the update input would read as "leave the map alone".
  it('emits a removed map as a blank url', () => {
    expect(
      mapPinConfigInput({ ...pointConfig(), imageUrl: undefined }),
    ).toEqual(expect.objectContaining({ imageUrl: '' }))
  })

  it('omits the config when the geometry was withheld', () => {
    expect(
      mapPinConfigInput({ ...pointConfig(), geometryUnavailable: true }),
    ).toBeUndefined()
  })

  it('omits the config when the map size is unknown', () => {
    expect(
      mapPinConfigInput({ ...pointConfig(), mapWidth: undefined }),
    ).toBeUndefined()
  })
})

describe('mapPinScore', () => {
  const config = pointConfig({ target: p(500, 400) })

  it('gives everything inside the full-points radius', () => {
    expect(mapPinScore(config, 100, p(520, 400))).toBe(100)
    expect(mapPinScore(config, 100, p(540, 400))).toBe(100)
  })

  it('gives nothing at or beyond the zero-points radius', () => {
    expect(mapPinScore(config, 100, p(700, 400))).toBe(0)
    expect(mapPinScore(config, 100, p(800, 400))).toBe(0)
  })

  it('falls linearly in between', () => {
    // Halfway between the radii (d = 120) is half the points.
    expect(mapPinScore(config, 100, p(620, 400))).toBe(50)
  })

  // The rounding example worked through in notes/quiz-map-pin-question.md.
  it('rounds a pin just outside the full radius up to the maximum', () => {
    expect(mapPinScore(config, 100, p(540, 406))).toBe(100)
  })

  it('scores a polygon as all or nothing', () => {
    const area = polygonConfig(square)
    expect(mapPinScore(area, 100, p(200, 200))).toBe(100)
    expect(mapPinScore(area, 100, p(100, 100))).toBe(100)
    expect(mapPinScore(area, 100, p(50, 50))).toBe(0)
  })

  it('declines to score a config it cannot use', () => {
    expect(mapPinScore(config, undefined, p(500, 400))).toBeUndefined()
    expect(mapPinScore(undefined, 100, p(500, 400))).toBeUndefined()
    expect(
      mapPinScore(pointConfig({ target: undefined }), 100, p(1, 1)),
    ).toBeUndefined()
    expect(mapPinScore(polygonConfig([]), 100, p(1, 1))).toBeUndefined()
  })

  it('declines to score a pin off the map', () => {
    expect(mapPinScore(config, 100, p(WIDTH + 1, 400))).toBeUndefined()
  })
})
