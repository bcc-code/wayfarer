// @vitest-environment nuxt
import { describe, it, expect, vi } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import { MapPinScoringMode } from '../../app/api/generated'
import AdminQuizMapEditor from '../../layers/admin/app/components/admin/quiz/AdminQuizMapEditor.vue'
import type { MapPinFormData } from '../../layers/admin/app/utils/mapPinGeometry'

const IMAGE = 'https://example.test/tempelet.png'

const pointRadius = (
  overrides: Partial<MapPinFormData> = {},
): MapPinFormData => ({
  scoringMode: MapPinScoringMode.PointRadius,
  mapWidth: 1200,
  mapHeight: 600,
  target: { x: 600, y: 300 },
  fullPointsRadius: 40,
  zeroPointsRadius: 200,
  ...overrides,
})

const mount = (
  config?: MapPinFormData,
  imageUrl: string | undefined = IMAGE,
  points?: number,
) =>
  mountSuspended(AdminQuizMapEditor, {
    props: { modelValue: config, imageUrl, points },
    attachTo: document.body,
  })

type Wrapper = Awaited<ReturnType<typeof mount>>

/**
 * jsdom never decodes an image, so `naturalWidth` is stubbed and `load` fired
 * by hand — the same two things the component reads in its ready branch.
 */
async function loadImage(wrapper: Wrapper, width: number, height: number) {
  const img = wrapper.find('img').element as HTMLImageElement
  Object.defineProperty(img, 'naturalWidth', {
    value: width,
    configurable: true,
  })
  Object.defineProperty(img, 'naturalHeight', {
    value: height,
    configurable: true,
  })
  await wrapper.find('img').trigger('load')
  await nextTick()
}

/** Puts the SVG at a known place and size, so the inverse transform is known. */
function stubSvgBox(wrapper: Wrapper, width: number, height: number) {
  const svg = wrapper.find('svg').element
  vi.spyOn(svg, 'getBoundingClientRect').mockReturnValue({
    left: 0,
    top: 0,
    width,
    height,
    right: width,
    bottom: height,
    x: 0,
    y: 0,
    toJSON: () => ({}),
  } as DOMRect)
}

const lastModel = (wrapper: Wrapper) => {
  const events = wrapper.emitted('update:modelValue')
  return events?.[events.length - 1]?.[0] as MapPinFormData | undefined
}

describe('AdminQuizMapEditor', () => {
  it('asks for a map before anything can be placed', async () => {
    // Blank, as `AdminFileUpload` leaves it once the image is removed.
    const wrapper = await mount(pointRadius(), '')
    expect(wrapper.text()).toContain('Last opp et kartbilde')
    expect(wrapper.find('svg').exists()).toBe(false)
  })

  it('takes the map size from the loaded image when none is stored', async () => {
    const wrapper = await mount({
      scoringMode: MapPinScoringMode.PointRadius,
      fullPointsRadius: 0,
    })
    await loadImage(wrapper, 1600, 900)

    expect(lastModel(wrapper)?.mapWidth).toBe(1600)
    expect(lastModel(wrapper)?.mapHeight).toBe(900)
  })

  // The one direction the viewBox cannot do for us.
  it('converts a click to natural pixels', async () => {
    const wrapper = await mount(pointRadius({ target: undefined }))
    await loadImage(wrapper, 1200, 600)
    stubSvgBox(wrapper, 600, 300)

    // Half across a map rendered at half size: 600 natural pixels.
    await wrapper
      .find('rect')
      .trigger('pointerdown', { clientX: 300, clientY: 150 })
    await wrapper.find('svg').trigger('pointerup', {
      clientX: 300,
      clientY: 150,
    })

    expect(lastModel(wrapper)?.target).toEqual({ x: 600, y: 300 })
  })

  it('clamps a click outside the map to its edge', async () => {
    const wrapper = await mount(pointRadius({ target: undefined }))
    await loadImage(wrapper, 1200, 600)
    stubSvgBox(wrapper, 600, 300)

    await wrapper
      .find('rect')
      .trigger('pointerdown', { clientX: 900, clientY: -20 })
    await wrapper
      .find('svg')
      .trigger('pointerup', { clientX: 900, clientY: -20 })

    expect(lastModel(wrapper)?.target).toEqual({ x: 1200, y: 0 })
  })

  it('draws both radii at their stored sizes', async () => {
    const wrapper = await mount(pointRadius())
    await loadImage(wrapper, 1200, 600)

    const radii = wrapper
      .findAll('circle')
      .map((circle) => circle.attributes('r'))
    expect(radii).toContain('200')
    expect(radii).toContain('40')
  })

  it('appends a vertex per click and closes the area from three', async () => {
    const wrapper = await mount({
      scoringMode: MapPinScoringMode.Polygon,
      mapWidth: 1200,
      mapHeight: 600,
      polygon: [],
    })
    await loadImage(wrapper, 1200, 600)
    stubSvgBox(wrapper, 1200, 600)

    for (const [x, y] of [
      [100, 100],
      [300, 100],
      [300, 300],
    ]) {
      await wrapper
        .find('rect')
        .trigger('pointerdown', { clientX: x, clientY: y })
      await wrapper.find('svg').trigger('pointerup', { clientX: x, clientY: y })
      await wrapper.setProps({ modelValue: lastModel(wrapper) })
    }

    expect(lastModel(wrapper)?.polygon).toHaveLength(3)
    expect(wrapper.find('polygon').attributes('points')).toBe(
      '100,100 300,100 300,300',
    )
  })

  it('undoes the last vertex', async () => {
    const wrapper = await mount({
      scoringMode: MapPinScoringMode.Polygon,
      mapWidth: 1200,
      mapHeight: 600,
      polygon: [
        { x: 100, y: 100 },
        { x: 300, y: 100 },
        { x: 300, y: 300 },
      ],
    })
    await loadImage(wrapper, 1200, 600)

    const undo = wrapper
      .findAllComponents({ name: 'UButton' })
      .find((button) => button.text().includes('Angre'))!
    await undo.trigger('click')

    expect(lastModel(wrapper)?.polygon).toHaveLength(2)
  })

  it('flags a self-intersecting area while it is being drawn', async () => {
    const wrapper = await mount({
      scoringMode: MapPinScoringMode.Polygon,
      mapWidth: 1200,
      mapHeight: 600,
      polygon: [
        { x: 100, y: 100 },
        { x: 300, y: 300 },
        { x: 300, y: 100 },
        { x: 100, y: 400 },
      ],
    })
    await loadImage(wrapper, 1200, 600)

    expect(wrapper.text()).toContain('krysser hverandre')
  })

  // Rewriting the stored size would silently move the answer, and break the
  // unchanged-config check the backend uses on an answered question.
  it('warns about a resized map without rewriting the stored size', async () => {
    const wrapper = await mount(pointRadius())
    await loadImage(wrapper, 1600, 900)

    expect(wrapper.text()).toContain('Kartbildet har endret størrelse')
    expect(lastModel(wrapper)?.mapWidth).not.toBe(1600)
  })

  it('adopts a new size when there is no geometry to invalidate', async () => {
    const wrapper = await mount(pointRadius({ target: undefined }))
    await loadImage(wrapper, 1600, 900)

    expect(lastModel(wrapper)?.mapWidth).toBe(1600)
  })

  it('keeps the geometry when the map fails to load', async () => {
    const wrapper = await mount(pointRadius())
    await wrapper.find('img').trigger('error')
    await nextTick()

    expect(wrapper.text()).toContain('kunne ikke lastes')
    expect(lastModel(wrapper)).toBeUndefined()
  })

  it('is read-only when the geometry was withheld', async () => {
    const wrapper = await mount(
      pointRadius({ target: undefined, geometryUnavailable: true }),
    )
    await loadImage(wrapper, 1200, 600)
    stubSvgBox(wrapper, 1200, 600)

    await wrapper
      .find('rect')
      .trigger('pointerdown', { clientX: 10, clientY: 10 })
    await wrapper.find('svg').trigger('pointerup', { clientX: 10, clientY: 10 })

    expect(wrapper.text()).toContain('Fasiten er skjult')
    expect(lastModel(wrapper)).toBeUndefined()
  })

  describe('dragging', () => {
    /** Mounts at 1:1, so client coordinates are natural pixels. */
    async function ready(config: MapPinFormData) {
      const wrapper = await mount(config)
      await loadImage(wrapper, 1200, 600)
      stubSvgBox(wrapper, 1200, 600)
      return wrapper
    }

    const drag = async (
      wrapper: Wrapper,
      handle: string,
      to: [number, number],
    ) => {
      await wrapper.find(handle).trigger('pointerdown', {
        clientX: 0,
        clientY: 0,
      })
      await wrapper
        .find('svg')
        .trigger('pointermove', { clientX: to[0], clientY: to[1] })
    }

    it('resizes the full-points radius by dragging its ring', async () => {
      const wrapper = await ready(pointRadius())
      await drag(wrapper, '[aria-label="Radius for full poengsum"]', [720, 300])

      expect(lastModel(wrapper)?.fullPointsRadius).toBe(120)
    })

    it('resizes the zero-points radius by dragging its ring', async () => {
      const wrapper = await ready(pointRadius())
      await drag(wrapper, '[aria-label="Radius for null poeng"]', [900, 300])

      expect(lastModel(wrapper)?.zeroPointsRadius).toBe(300)
    })

    // The two radii would otherwise cross and leave the question unsaveable.
    it('keeps the full radius below the zero radius', async () => {
      const wrapper = await ready(pointRadius())
      await drag(
        wrapper,
        '[aria-label="Radius for full poengsum"]',
        [1100, 300],
      )

      expect(lastModel(wrapper)?.fullPointsRadius).toBe(199)
    })

    it('keeps the zero radius above the full radius', async () => {
      const wrapper = await ready(pointRadius())
      await drag(wrapper, '[aria-label="Radius for null poeng"]', [610, 300])

      expect(lastModel(wrapper)?.zeroPointsRadius).toBe(41)
    })

    const triangle = {
      scoringMode: MapPinScoringMode.Polygon,
      mapWidth: 1200,
      mapHeight: 600,
      polygon: [
        { x: 100, y: 100 },
        { x: 300, y: 100 },
        { x: 300, y: 300 },
      ],
    }

    // The tinted full-points disc sits over the map; it must not swallow a
    // click meant for the backdrop under it.
    it('moves the target when clicked inside the full-points circle', async () => {
      const wrapper = await ready(pointRadius())
      await wrapper
        .find('rect')
        .trigger('pointerdown', { clientX: 620, clientY: 310 })
      await wrapper
        .find('svg')
        .trigger('pointerup', { clientX: 620, clientY: 310 })

      expect(lastModel(wrapper)?.target).toEqual({ x: 620, y: 310 })
    })

    it('moves the whole area by dragging its middle', async () => {
      const wrapper = await ready(triangle)
      await wrapper
        .find('polygon.ink')
        .trigger('pointerdown', { clientX: 200, clientY: 150 })
      await wrapper
        .find('svg')
        .trigger('pointermove', { clientX: 250, clientY: 200 })

      expect(lastModel(wrapper)?.polygon).toEqual([
        { x: 150, y: 150 },
        { x: 350, y: 150 },
        { x: 350, y: 350 },
      ])
    })

    it('stops the area at the edge of the map', async () => {
      const wrapper = await ready(triangle)
      await wrapper
        .find('polygon.ink')
        .trigger('pointerdown', { clientX: 200, clientY: 150 })
      await wrapper
        .find('svg')
        .trigger('pointermove', { clientX: 5000, clientY: 5000 })

      // The rightmost vertex lands on the edge and the shape keeps its form.
      expect(lastModel(wrapper)?.polygon).toEqual([
        { x: 1000, y: 400 },
        { x: 1200, y: 400 },
        { x: 1200, y: 600 },
      ])
    })

    // Dragging the area must not also drop a vertex where the press landed.
    it('adds no vertex when the area is dragged', async () => {
      const wrapper = await ready(triangle)
      await wrapper
        .find('polygon.ink')
        .trigger('pointerdown', { clientX: 200, clientY: 150 })
      await wrapper
        .find('svg')
        .trigger('pointerup', { clientX: 200, clientY: 150 })

      expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    })
  })

  describe('score preview', () => {
    const hover = async (wrapper: Wrapper, at: [number, number]) => {
      await wrapper
        .find('svg')
        .trigger('pointermove', { clientX: at[0], clientY: at[1] })
    }

    async function ready(config: MapPinFormData, points?: number) {
      const wrapper = await mount(config, IMAGE, points)
      await loadImage(wrapper, 1200, 600)
      stubSvgBox(wrapper, 1200, 600)
      return wrapper
    }

    it('shows what a pin under the cursor would earn', async () => {
      const wrapper = await ready(pointRadius(), 100)
      // Halfway between the two radii.
      await hover(wrapper, [720, 300])

      expect(wrapper.find('[data-score-preview]').text()).toBe('50 poeng')
    })

    it('shows the maximum inside the full-points radius', async () => {
      const wrapper = await ready(pointRadius(), 100)
      await hover(wrapper, [620, 300])

      expect(wrapper.find('[data-score-preview]').text()).toBe('100 poeng')
    })

    it('shows nothing when the question has no points yet', async () => {
      const wrapper = await ready(pointRadius())
      await hover(wrapper, [720, 300])

      expect(wrapper.find('[data-score-preview]').exists()).toBe(false)
    })

    // The number would be meaningless while the area is still unusable.
    it('shows nothing while the config is invalid', async () => {
      const wrapper = await ready(
        {
          scoringMode: MapPinScoringMode.Polygon,
          mapWidth: 1200,
          mapHeight: 600,
          polygon: [
            { x: 10, y: 10 },
            { x: 100, y: 10 },
          ],
        },
        100,
      )
      await hover(wrapper, [50, 50])

      expect(wrapper.find('[data-score-preview]').exists()).toBe(false)
    })

    it('clears the readout when the cursor leaves the map', async () => {
      const wrapper = await ready(pointRadius(), 100)
      await hover(wrapper, [720, 300])
      await wrapper.find('svg').trigger('pointerleave')

      expect(wrapper.find('[data-score-preview]').exists()).toBe(false)
    })
  })

  // The radii have no number fields; they are only adjustable by dragging
  // their rings, so placing the target has to leave rings to drag.
  describe('radius seeding', () => {
    const empty = { scoringMode: MapPinScoringMode.PointRadius }

    it('seeds both radii with the first target', async () => {
      const wrapper = await mount(empty)
      await loadImage(wrapper, 1200, 600)
      stubSvgBox(wrapper, 1200, 600)

      await wrapper
        .find('rect')
        .trigger('pointerdown', { clientX: 600, clientY: 300 })
      await wrapper
        .find('svg')
        .trigger('pointerup', { clientX: 600, clientY: 300 })

      const model = lastModel(wrapper)
      expect(model?.target).toEqual({ x: 600, y: 300 })
      // Proportional to the shorter side, and in the order the backend needs.
      expect(model?.fullPointsRadius).toBe(24)
      expect(model?.zeroPointsRadius).toBe(120)
    })

    it('leaves the radii of an existing question alone', async () => {
      const wrapper = await mount(pointRadius())
      await loadImage(wrapper, 1200, 600)
      stubSvgBox(wrapper, 1200, 600)

      await wrapper
        .find('rect')
        .trigger('pointerdown', { clientX: 100, clientY: 100 })
      await wrapper
        .find('svg')
        .trigger('pointerup', { clientX: 100, clientY: 100 })

      expect(lastModel(wrapper)?.fullPointsRadius).toBe(40)
      expect(lastModel(wrapper)?.zeroPointsRadius).toBe(200)
    })

    // A ring of no size would otherwise be impossible to take hold of again.
    it('keeps a zero full-points radius draggable', async () => {
      const wrapper = await mount(pointRadius({ fullPointsRadius: 0 }))
      await loadImage(wrapper, 1200, 600)
      stubSvgBox(wrapper, 1200, 600)

      const knob = wrapper.find('[aria-label="Radius for full poengsum"]')
      expect(knob.exists()).toBe(true)
      // Offset from the target rather than buried under its handle.
      expect(Number(knob.attributes('cy'))).toBeLessThan(300)

      await knob.trigger('pointerdown', { clientX: 0, clientY: 0 })
      await wrapper
        .find('svg')
        .trigger('pointermove', { clientX: 600, clientY: 230 })

      expect(lastModel(wrapper)?.fullPointsRadius).toBe(70)
    })

    // The gradient ramps linearly with radius, and the score falls linearly
    // with distance, so the stop has to sit exactly at the inner radius.
    it('ramps the shading from the inner radius out to the outer one', async () => {
      const wrapper = await mount(pointRadius())
      await loadImage(wrapper, 1200, 600)

      const gradient = wrapper.find('radialGradient')
      expect(gradient.attributes('r')).toBe('200')
      expect(
        gradient.findAll('stop').map((stop) => stop.attributes('offset')),
      ).toEqual(['0', '0.2', '1'])
      expect(
        gradient.findAll('stop').map((stop) => stop.attributes('stop-opacity')),
      ).toEqual(['0.45', '0.45', '0'])
    })
  })
})
