// @vitest-environment nuxt
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import QuizMapPinQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizMapPinQuestion.vue'
import type {
  QuizActionState,
  QuizActionHandlers,
} from '../../layers/user/app/components/challenges/quiz/types'

const { analyticsMock, submitMock, updateMock } = vi.hoisted(() => ({
  analyticsMock: vi.fn(),
  submitMock: vi.fn(),
  updateMock: vi.fn(),
}))
mockNuxtImport('useAnalytics', () => analyticsMock)
mockNuxtImport('useSubmitQuizAnswerMutation', () => submitMock)
mockNuxtImport('useUpdateQuizAnswerMutation', () => updateMock)

const track = vi.fn()
const submitAnswer = vi.fn()
const updateAnswer = vi.fn()

type Props = InstanceType<typeof QuizMapPinQuestion>['$props']

const QUESTION = {
  id: 'Q1',
  __typename: 'MapPinQuestion',
  questionText: 'Where was this taken?',
  mapImage: { url: 'https://cdn.test/temple.png' },
  mapWidth: 1000,
  mapHeight: 500,
  scoringMode: 'POINT_RADIUS',
  fullPointsRadius: 40,
  zeroPointsRadius: 200,
  correctPosition: null,
  correctArea: null,
}

function mountQ(
  props: Partial<Props> = {},
  question: Record<string, unknown> = {},
) {
  analyticsMock.mockReturnValue({ track })
  submitMock.mockReturnValue({ executeMutation: submitAnswer })
  updateMock.mockReturnValue({ executeMutation: updateAnswer })
  return mountSuspended(QuizMapPinQuestion, {
    props: {
      question: { ...QUESTION, ...question },
      totalQuestions: 3,
      currentIndex: 0,
      submissionId: 'SUB1',
      ...props,
    } as Props,
    attachTo: document.body,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountQ>>
type Exposed = { actionState: QuizActionState; handlers: QuizActionHandlers }
const state = (w: Wrapper) => (w.vm as unknown as Exposed).actionState
const handlers = (w: Wrapper) => (w.vm as unknown as Exposed).handlers

/**
 * The frame has no size in a test DOM, and happy-dom's ResizeObserver is a
 * no-op. The component measures at gesture start, so stubbing the rect after
 * mount is enough.
 */
function stubFrame(w: Wrapper, width = 400, height = 400) {
  const el = w.find('[data-map-frame]').element
  vi.spyOn(el, 'getBoundingClientRect').mockReturnValue({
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

const point = (w: Wrapper, type: string, id: number, x: number, y: number) =>
  w.find('[data-map-frame]').trigger(type, {
    pointerId: id,
    clientX: x,
    clientY: y,
  })

async function tap(w: Wrapper, x: number, y: number) {
  await point(w, 'pointerdown', 1, x, y)
  await point(w, 'pointerup', 1, x, y)
}

async function ready(props: Partial<Props> = {}, question = {}) {
  const wrapper = await mountQ(props, question)
  stubFrame(wrapper)
  return wrapper
}

/** The map transform the component applies to the image. */
const transform = (w: Wrapper) => w.find('img').attributes('style') ?? ''

beforeEach(() => {
  vi.clearAllMocks()
  updateAnswer.mockResolvedValue({
    data: { updateQuizAnswer: { __typename: 'MapPinResponse', id: 'R1' } },
  })
  submitAnswer.mockResolvedValue({
    data: {
      submitQuizAnswer: {
        __typename: 'MapPinResponse',
        id: 'R1',
        submittedPosition: { __typename: 'MapPoint', x: 500, y: 250 },
      },
    },
  })
})

describe('QuizMapPinQuestion placing a pin', () => {
  // 1000x500 fitted in 400x400 renders at scale 0.4, letterboxed vertically.
  it('turns a tap into the map pixel under it', async () => {
    const wrapper = await ready()
    await tap(wrapper, 200, 200)

    expect(state(wrapper).canSubmit).toBe(true)
    await handlers(wrapper).submit()
    await flushPromises()

    expect(submitAnswer).toHaveBeenCalledWith({
      submissionId: 'SUB1',
      input: {
        questionId: 'Q1',
        mapPosition: { x: 500, y: 250 },
        betAmount: undefined,
      },
    })
  })

  // The frame is taller than the map, so taps land beside it; pinning the
  // nearest edge would be a pin the participant did not choose.
  it('ignores a tap beside the map', async () => {
    const wrapper = await ready()
    await tap(wrapper, 200, 10)

    expect(state(wrapper).canSubmit).toBe(false)
  })

  it('has nothing to submit before a pin is placed', async () => {
    const wrapper = await ready()
    expect(state(wrapper).canSubmit).toBe(false)
  })

  it('places nothing when the press was a drag', async () => {
    const wrapper = await ready()
    await point(wrapper, 'pointerdown', 1, 200, 200)
    await point(wrapper, 'pointermove', 1, 240, 200)
    await point(wrapper, 'pointerup', 1, 240, 200)

    expect(state(wrapper).canSubmit).toBe(false)
  })

  it('still places when the finger barely moved', async () => {
    const wrapper = await ready()
    await point(wrapper, 'pointerdown', 1, 200, 200)
    await point(wrapper, 'pointermove', 1, 202, 201)
    await point(wrapper, 'pointerup', 1, 202, 201)

    expect(state(wrapper).canSubmit).toBe(true)
  })
})

describe('QuizMapPinQuestion panning and zooming', () => {
  it('pans the map on a drag', async () => {
    const wrapper = await ready()
    // Zoom in first, or a fitted map has nowhere to pan.
    await point(wrapper, 'pointerdown', 1, 100, 200)
    await point(wrapper, 'pointerdown', 2, 300, 200)
    await point(wrapper, 'pointermove', 1, 0, 200)
    await point(wrapper, 'pointermove', 2, 400, 200)
    await point(wrapper, 'pointerup', 1, 0, 200)
    await point(wrapper, 'pointerup', 2, 400, 200)

    const zoomed = transform(wrapper)
    await point(wrapper, 'pointerdown', 3, 300, 200)
    await point(wrapper, 'pointermove', 3, 200, 200)

    expect(transform(wrapper)).not.toBe(zoomed)
  })

  it('zooms about the fingers on a pinch', async () => {
    const wrapper = await ready()
    const fitted = transform(wrapper)

    await point(wrapper, 'pointerdown', 1, 150, 200)
    await point(wrapper, 'pointerdown', 2, 250, 200)
    await point(wrapper, 'pointermove', 1, 50, 200)
    await point(wrapper, 'pointermove', 2, 350, 200)

    expect(transform(wrapper)).not.toBe(fitted)
    expect(transform(wrapper)).toContain('scale(1.2)')
  })

  // Lifting one finger must not jolt the map, nor read as a tap.
  it('places nothing and does not jump when one finger leaves a pinch', async () => {
    const wrapper = await ready()
    await point(wrapper, 'pointerdown', 1, 150, 200)
    await point(wrapper, 'pointerdown', 2, 250, 200)
    await point(wrapper, 'pointermove', 1, 50, 200)
    await point(wrapper, 'pointermove', 2, 350, 200)

    const zoomed = transform(wrapper)
    await point(wrapper, 'pointerup', 2, 350, 200)

    expect(transform(wrapper)).toBe(zoomed)
    expect(state(wrapper).canSubmit).toBe(false)
  })

  const zoomIn = async (w: Wrapper) => {
    await point(w, 'pointerdown', 1, 150, 200)
    await point(w, 'pointerdown', 2, 250, 200)
    await point(w, 'pointermove', 1, 50, 200)
    await point(w, 'pointermove', 2, 350, 200)
    await point(w, 'pointerup', 1, 50, 200)
    await point(w, 'pointerup', 2, 350, 200)
  }

  it('returns to the fitted map when reset', async () => {
    const wrapper = await ready()
    // The frame is only measured once a gesture starts, so read the fitted
    // transform after one rather than before.
    await tap(wrapper, 200, 200)
    const fitted = transform(wrapper)

    await zoomIn(wrapper)
    expect(transform(wrapper)).not.toBe(fitted)

    await wrapper.find('button').trigger('click')

    expect(transform(wrapper)).toBe(fitted)
  })

  // The control sits on the map, so its events would otherwise read as a tap.
  it('places no pin when the reset control is pressed', async () => {
    const wrapper = await ready()
    await zoomIn(wrapper)

    const reset = wrapper.find('button')
    await reset.trigger('pointerdown', {
      pointerId: 9,
      clientX: 370,
      clientY: 370,
    })
    await reset.trigger('pointerup', {
      pointerId: 9,
      clientX: 370,
      clientY: 370,
    })

    expect(state(wrapper).canSubmit).toBe(false)
  })

  it('resolves the same tap to a different map pixel once zoomed', async () => {
    const submitted = async (zoom: boolean) => {
      submitAnswer.mockClear()
      const wrapper = await ready()
      if (zoom) {
        await point(wrapper, 'pointerdown', 1, 150, 200)
        await point(wrapper, 'pointerdown', 2, 250, 200)
        await point(wrapper, 'pointermove', 1, 50, 200)
        await point(wrapper, 'pointermove', 2, 350, 200)
        await point(wrapper, 'pointerup', 1, 50, 200)
        await point(wrapper, 'pointerup', 2, 350, 200)
      }
      await tap(wrapper, 100, 200)
      await handlers(wrapper).submit()
      await flushPromises()
      return submitAnswer.mock.calls[0]![0].input.mapPosition
    }

    // Fitted at 0.4, then zoomed to 1.2 about the frame's centre.
    expect(await submitted(false)).toEqual({ x: 250, y: 250 })
    expect(await submitted(true)).toEqual({ x: 417, y: 250 })
  })
})

describe('QuizMapPinQuestion answering', () => {
  it('sends a plain point, free of the __typename urql adds', async () => {
    const wrapper = await ready({
      existingResponse: {
        __typename: 'MapPinResponse',
        id: 'R1',
        submittedPosition: { __typename: 'MapPoint', x: 120, y: 80 },
      },
    } as Partial<Props>)

    await handlers(wrapper).submit()
    await flushPromises()

    expect(updateAnswer).toHaveBeenCalledWith({
      responseId: 'R1',
      input: { mapPosition: { x: 120, y: 80 }, betAmount: undefined },
    })
  })

  it('resumes from an existing response', async () => {
    const wrapper = await ready({
      existingResponse: {
        __typename: 'MapPinResponse',
        id: 'R1',
        submittedPosition: { x: 120, y: 80 },
      },
    } as Partial<Props>)

    expect(state(wrapper).canSubmit).toBe(true)
    expect(state(wrapper).isAnswerLocked).toBe(true)
  })

  // A pin is scored by distance; it is never right or wrong.
  it('reports no verdict when continuing', async () => {
    const wrapper = await ready()
    handlers(wrapper).continue()

    expect(wrapper.emitted('answerSubmitted')![0]![0]).toEqual({
      questionId: 'Q1',
      isCorrect: null,
    })
  })

  it('records the answer without a verdict', async () => {
    const wrapper = await ready()
    await tap(wrapper, 200, 200)
    await handlers(wrapper).submit()
    await flushPromises()

    expect(track).toHaveBeenCalledWith(
      'quiz_answer_submitted',
      expect.objectContaining({ question_id: 'Q1', is_correct: null }),
    )
  })
})

describe('QuizMapPinQuestion revealing the answer', () => {
  const answered = {
    revealCorrectAnswers: true,
    existingResponse: {
      __typename: 'MapPinResponse',
      id: 'R1',
      submittedPosition: { x: 120, y: 80 },
      pointsEarned: 60,
    },
  } as Partial<Props>

  it('draws the target once the server sends it', async () => {
    const wrapper = await ready(answered, {
      correctPosition: { x: 500, y: 250 },
    })

    expect(wrapper.find('[data-reveal]').exists()).toBe(true)
    expect(wrapper.text()).toContain('60')
  })

  it('draws nothing before the server sends it', async () => {
    const wrapper = await ready(answered)
    expect(wrapper.find('[data-reveal]').exists()).toBe(false)
  })

  // A flat tint traced the artwork underneath and read as part of it, so the
  // scoring zone is hatched and marching in both modes.
  it('marks the full-points zone as an overlay, not a flat tint', async () => {
    const wrapper = await ready(answered, {
      correctPosition: { x: 500, y: 250 },
    })

    const zone = wrapper
      .findAll('circle')
      .find((circle) => circle.attributes('fill')?.startsWith('url(#'))

    expect(zone).toBeDefined()
    expect(zone!.classes()).toContain('ants')
    expect(wrapper.find('pattern').exists()).toBe(true)
  })

  it('draws a correct area as a polygon', async () => {
    const wrapper = await ready(answered, {
      scoringMode: 'POLYGON',
      correctArea: [
        { x: 10, y: 10 },
        { x: 100, y: 10 },
        { x: 100, y: 100 },
      ],
      fullPointsRadius: null,
      zeroPointsRadius: null,
    })

    expect(wrapper.find('polygon').attributes('points')).toBe(
      '10,10 100,10 100,100',
    )

    const area = wrapper.findAll('polygon').at(-1)!
    expect(area.attributes('fill')).toMatch(/^url\(#/)
    expect(area.classes()).toContain('ants')
  })

  it('honours a quiz that does not reveal answers', async () => {
    const wrapper = await ready(
      { ...answered, revealCorrectAnswers: false },
      { correctPosition: { x: 500, y: 250 } },
    )

    expect(wrapper.find('[data-reveal]').exists()).toBe(false)
  })

  it('honours review mode hiding the answer', async () => {
    const wrapper = await ready(
      { ...answered, readonly: true, showCorrectAnswers: false },
      { correctPosition: { x: 500, y: 250 } },
    )

    expect(wrapper.find('[data-reveal]').exists()).toBe(false)
  })
})

describe('QuizMapPinQuestion in review', () => {
  const reviewing = {
    readonly: true,
    showCorrectAnswers: true,
    existingResponse: {
      __typename: 'MapPinResponse',
      id: 'R1',
      submittedPosition: { x: 120, y: 80 },
    },
  } as Partial<Props>

  it('offers the review footer', async () => {
    const wrapper = await ready(reviewing)
    expect(state(wrapper).mode).toBe('review')
  })

  it('places no pin, but still zooms', async () => {
    const wrapper = await ready(reviewing)
    const fitted = transform(wrapper)

    await tap(wrapper, 300, 200)
    await point(wrapper, 'pointerdown', 1, 150, 200)
    await point(wrapper, 'pointerdown', 2, 250, 200)
    await point(wrapper, 'pointermove', 1, 50, 200)
    await point(wrapper, 'pointermove', 2, 350, 200)

    expect(transform(wrapper)).not.toBe(fitted)
    // The resumed pin, not one the tap placed.
    expect(submitAnswer).not.toHaveBeenCalled()
  })
})

// Without a way forward the participant is stuck on a disabled button.
describe('QuizMapPinQuestion with no usable map', () => {
  it('offers a footer button when the question has no map size', async () => {
    const wrapper = await mountQ({}, { mapWidth: 0, mapHeight: 0 })

    expect(state(wrapper).isAnswerLocked).toBe(true)
    expect(wrapper.text()).toContain('has no map')
  })

  // The map is `mapImage`; `image` is the picture above the question text and
  // says nothing about whether there is a map to pin on.
  it('offers a footer button when the question has no map', async () => {
    const wrapper = await mountQ(
      {},
      { mapImage: null, image: { url: 'https://cdn.test/photo.jpg' } },
    )

    expect(state(wrapper).isAnswerLocked).toBe(true)
    expect(wrapper.text()).toContain('has no map')
  })

  it('offers a footer button when the map image fails to load', async () => {
    const wrapper = await ready()
    await wrapper.find('img').trigger('error')

    expect(state(wrapper).isAnswerLocked).toBe(true)
    expect(wrapper.text()).toContain('could not be loaded')
  })
})
