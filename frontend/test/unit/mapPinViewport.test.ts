import { describe, it, expect } from 'vitest'
import {
  MAP_PIN_TAP_SLOP,
  mapPinClampViewport,
  mapPinExceedsSlop,
  mapPinFitScale,
  mapPinFitViewport,
  mapPinIsOnMap,
  mapPinNaturalToScreen,
  mapPinPanViewport,
  mapPinPinchViewport,
  mapPinRebase,
  mapPinScaleBounds,
  mapPinScreenToNatural,
  mapPinZoomAbout,
  type MapPinSize,
  type MapPinViewport,
} from '../../layers/user/app/utils/mapPinViewport'

const map: MapPinSize = { width: 1000, height: 500 }
const view: MapPinSize = { width: 400, height: 400 }

const p = (x: number, y: number) => ({ x, y })

describe('mapPinFitScale', () => {
  it('fits a wide map by its width', () => {
    expect(mapPinFitScale(map, view)).toBe(0.4)
  })

  it('fits a tall map by its height', () => {
    expect(mapPinFitScale({ width: 500, height: 1000 }, view)).toBe(0.4)
  })

  it('falls back to 1 when a dimension is unusable', () => {
    expect(mapPinFitScale({ width: 0, height: 500 }, view)).toBe(1)
    expect(mapPinFitScale(map, { width: 400, height: 0 })).toBe(1)
  })
})

describe('mapPinScaleBounds', () => {
  // Zooming out stops at the fitted map; that is what makes the clamp total.
  it('cannot zoom out past the fitted map', () => {
    expect(mapPinScaleBounds(map, view).min).toBe(mapPinFitScale(map, view))
  })

  // A map far bigger than the screen must still reach its own pixels.
  it('always reaches at least one screen pixel per map pixel', () => {
    const huge = { width: 4000, height: 4000 }
    const phone = { width: 360, height: 640 }
    expect(mapPinFitScale(huge, phone) * 6).toBeLessThan(1)
    expect(mapPinScaleBounds(huge, phone).max).toBe(1)
  })

  it('allows six times the fitted scale on a small map', () => {
    expect(mapPinScaleBounds(map, view).max).toBeCloseTo(2.4)
  })
})

describe('mapPinFitViewport', () => {
  it('letterboxes the map in the frame', () => {
    // 1000x500 at 0.4 is 400x200 in a 400x400 frame: centred vertically only.
    expect(mapPinFitViewport(map, view)).toEqual({ scale: 0.4, x: 0, y: 100 })
  })
})

// The invariant that keeps the map from ever being flung off screen.
describe('mapPinClampViewport', () => {
  it('re-centres an axis the map does not fill, whatever the offset', () => {
    const clamped = mapPinClampViewport(
      { scale: 0.4, x: 999, y: -999 },
      map,
      view,
    )
    expect(clamped).toEqual({ scale: 0.4, x: 0, y: 100 })
  })

  it('pins an overflowing axis to the frame edges', () => {
    // At scale 1 the map is 1000 wide in a 400 frame: x must stay in [-600, 0].
    expect(mapPinClampViewport({ scale: 1, x: 50, y: 0 }, map, view).x).toBe(0)
    expect(mapPinClampViewport({ scale: 1, x: -5000, y: 0 }, map, view).x).toBe(
      -600,
    )
    expect(mapPinClampViewport({ scale: 1, x: -200, y: 0 }, map, view).x).toBe(
      -200,
    )
  })

  it('clamps the scale in both directions', () => {
    expect(
      mapPinClampViewport({ scale: 0.01, x: 0, y: 0 }, map, view).scale,
    ).toBe(0.4)
    expect(
      mapPinClampViewport({ scale: 99, x: 0, y: 0 }, map, view).scale,
    ).toBeCloseTo(2.4)
  })
})

describe('mapPinZoomAbout', () => {
  // The whole point of a focal zoom: what is under the fingers stays there.
  it('leaves the map pixel under the focal point in place', () => {
    const start: MapPinViewport = { scale: 0.4, x: 0, y: 100 }
    const focal = p(250, 180)
    const before = mapPinScreenToNatural(focal, start, map)

    const zoomed = mapPinZoomAbout(start, focal, 1.6)

    expect(mapPinScreenToNatural(focal, zoomed, map)).toEqual(before)
  })

  it('is a no-op on an unmeasured viewport', () => {
    const zero = { scale: 0, x: 0, y: 0 }
    expect(mapPinZoomAbout(zero, p(10, 10), 2)).toBe(zero)
  })
})

describe('mapPinScreenToNatural', () => {
  it('converts a point in the frame to a whole map pixel', () => {
    // Half across a map rendered at half size.
    const viewport = { scale: 0.5, x: 0, y: 0 }
    expect(mapPinScreenToNatural(p(250, 100), viewport, map)).toEqual({
      x: 500,
      y: 200,
    })
  })

  it('rounds to whole pixels', () => {
    const viewport = { scale: 0.3, x: 0, y: 0 }
    const point = mapPinScreenToNatural(p(100, 50), viewport, map)!
    expect(Number.isInteger(point.x)).toBe(true)
    expect(Number.isInteger(point.y)).toBe(true)
  })

  it('clamps a point outside the map to its edge, inclusively', () => {
    const viewport = { scale: 0.4, x: 0, y: 100 }
    expect(mapPinScreenToNatural(p(-50, -50), viewport, map)).toEqual({
      x: 0,
      y: 0,
    })
    expect(mapPinScreenToNatural(p(9999, 9999), viewport, map)).toEqual({
      x: 1000,
      y: 500,
    })
  })

  it('declines to answer on an unmeasured viewport', () => {
    expect(
      mapPinScreenToNatural(p(10, 10), { scale: 0, x: 0, y: 0 }, map),
    ).toBeUndefined()
  })
})

describe('mapPinIsOnMap', () => {
  // 1000x500 at 0.4 fills the width and is centred vertically in 400x400.
  const fitted = { scale: 0.4, x: 0, y: 100 }

  it('accepts a point on the map, edges included', () => {
    expect(mapPinIsOnMap(p(200, 200), fitted, map)).toBe(true)
    expect(mapPinIsOnMap(p(0, 100), fitted, map)).toBe(true)
    expect(mapPinIsOnMap(p(400, 300), fitted, map)).toBe(true)
  })

  it('rejects a point in the surround', () => {
    expect(mapPinIsOnMap(p(200, 10), fitted, map)).toBe(false)
    expect(mapPinIsOnMap(p(200, 390), fitted, map)).toBe(false)
  })

  it('rejects anything before the frame is measured', () => {
    expect(mapPinIsOnMap(p(10, 10), { scale: 0, x: 0, y: 0 }, map)).toBe(false)
  })
})

describe('screen and natural round trip', () => {
  it('returns the same map pixel across a range of viewports', () => {
    for (const scale of [0.25, 0.4, 1, 2.4]) {
      for (const offset of [0, -120, 37]) {
        const viewport = { scale, x: offset, y: offset / 2 }
        for (const point of [p(0, 0), p(137, 61), p(1000, 500)]) {
          const screen = mapPinNaturalToScreen(point, viewport)
          expect(mapPinScreenToNatural(screen, viewport, map)).toEqual(point)
        }
      }
    }
  })
})

describe('mapPinPanViewport', () => {
  // Start offset plus total delta, so a dropped pointermove costs nothing.
  it('applies the total delta to the gesture start', () => {
    const start = { scale: 1, x: -300, y: -100 }
    expect(mapPinPanViewport(start, p(50, 20), map, view)).toEqual({
      scale: 1,
      x: -250,
      y: -80,
    })
  })

  it('clamps the result', () => {
    const start = { scale: 1, x: -300, y: -100 }
    expect(mapPinPanViewport(start, p(5000, 0), map, view).x).toBe(0)
  })
})

describe('mapPinPinchViewport', () => {
  // Zoomed in, so the clamp leaves room to see the gesture's own effect.
  const start = {
    distance: 100,
    focal: p(200, 200),
    viewport: { scale: 1, x: -300, y: -100 } as MapPinViewport,
  }

  it('doubles the scale when the fingers double their distance', () => {
    const result = mapPinPinchViewport(
      start,
      p(100, 200),
      p(300, 200),
      map,
      view,
    )
    expect(result.scale).toBeCloseTo(2)
  })

  it('saturates at the maximum scale', () => {
    const result = mapPinPinchViewport(
      start,
      p(0, 200),
      p(5000, 200),
      map,
      view,
    )
    expect(result.scale).toBeCloseTo(mapPinScaleBounds(map, view).max)
  })

  it('pans when both fingers move together', () => {
    // Same spread, midpoint 40px to the left: the map follows it.
    const result = mapPinPinchViewport(
      start,
      p(110, 200),
      p(210, 200),
      map,
      view,
    )
    expect(result.scale).toBeCloseTo(start.viewport.scale)
    expect(result.x).toBeCloseTo(start.viewport.x - 40)
  })

  it('keeps the map pixel from the start focal under the current midpoint', () => {
    const under = mapPinScreenToNatural(start.focal, start.viewport, map)
    const result = mapPinPinchViewport(
      start,
      p(140, 260),
      p(340, 260),
      map,
      view,
    )

    expect(mapPinScreenToNatural(p(240, 260), result, map)).toEqual(under)
  })

  // Keeping a point fixed and keeping the map in frame can conflict; the
  // frame wins, so a fitted map stays centred however the fingers move.
  it('cannot pan a map that already fits', () => {
    const fitted = {
      distance: 100,
      focal: p(200, 200),
      viewport: mapPinFitViewport(map, view),
    }
    const result = mapPinPinchViewport(
      fitted,
      p(110, 200),
      p(210, 200),
      map,
      view,
    )

    expect(result).toEqual(mapPinFitViewport(map, view))
  })

  it('is a no-op when the gesture started with no spread', () => {
    const degenerate = { ...start, distance: 0 }
    expect(mapPinPinchViewport(degenerate, p(0, 0), p(10, 0), map, view)).toBe(
      degenerate.viewport,
    )
  })
})

describe('mapPinRebase', () => {
  const portrait = { width: 360, height: 640 }
  const landscape = { width: 640, height: 360 }

  it('keeps zoom relative to what fits, not the absolute scale', () => {
    const zoomedIn = {
      scale: mapPinFitScale(map, portrait) * 2,
      x: -100,
      y: 0,
    }
    const rebased = mapPinRebase(zoomedIn, map, portrait, landscape)

    expect(rebased.scale / mapPinFitScale(map, landscape)).toBeCloseTo(2)
  })

  it('keeps the centred map pixel centred', () => {
    const viewport = mapPinFitViewport(map, portrait)
    const centre = mapPinScreenToNatural(p(180, 320), viewport, map)

    const rebased = mapPinRebase(viewport, map, portrait, landscape)

    expect(mapPinScreenToNatural(p(320, 180), rebased, map)).toEqual(centre)
  })

  it('falls back to fit when there is no previous frame to compare', () => {
    const viewport = { scale: 2, x: -50, y: -50 }
    expect(
      mapPinRebase(viewport, map, { width: 0, height: 0 }, portrait),
    ).toEqual(mapPinFitViewport(map, portrait))
  })

  it('leaves the viewport alone when the new frame is unusable', () => {
    const viewport = { scale: 2, x: -50, y: -50 }
    expect(mapPinRebase(viewport, map, portrait, { width: 0, height: 0 })).toBe(
      viewport,
    )
  })
})

describe('mapPinExceedsSlop', () => {
  it('treats a small movement as a tap', () => {
    expect(mapPinExceedsSlop(p(0, 0), p(2, 2))).toBe(false)
  })

  it('treats a larger movement as a drag', () => {
    expect(mapPinExceedsSlop(p(0, 0), p(0, MAP_PIN_TAP_SLOP))).toBe(true)
  })
})
