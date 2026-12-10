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

const mount = (config?: MapPinFormData, imageUrl: string | undefined = IMAGE) =>
  mountSuspended(AdminQuizMapEditor, {
    props: { modelValue: config, imageUrl },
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

  // The one function that cannot be delegated to the viewBox, so it is the
  // one that has to be tested.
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

  // The stored size is the frame the stored coordinates belong to; rewriting
  // it would silently move the answer and break the "unchanged config" check
  // the backend uses on an answered question.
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
})
