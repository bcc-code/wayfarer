// @vitest-environment nuxt
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { nextTick } from 'vue'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import QuizReviewMode from '../../layers/user/app/components/challenges/quiz/QuizReviewMode.vue'
import QuizPredefinedQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizPredefinedQuestion.vue'
import QuizNumberQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizNumberQuestion.vue'
import QuizMapPinQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizMapPinQuestion.vue'
import type { QuizActionState } from '../../layers/user/app/components/challenges/quiz/types'

// Child question components need these; review mode itself has no data deps.
const { analyticsMock, submitMock, updateMock } = vi.hoisted(() => ({
  analyticsMock: vi.fn(),
  submitMock: vi.fn(),
  updateMock: vi.fn(),
}))
mockNuxtImport('useAnalytics', () => analyticsMock)
mockNuxtImport('useSubmitQuizAnswerMutation', () => submitMock)
mockNuxtImport('useUpdateQuizAnswerMutation', () => updateMock)

const QUESTIONS = [
  {
    __typename: 'PredefinedQuestion',
    id: 'q1',
    questionText: 'What is 2+2?',
    predefinedAnswers: [
      { id: 'a1', answerText: 'Four', isCorrect: true },
      { id: 'a2', answerText: 'Five', isCorrect: false },
    ],
  },
  {
    __typename: 'NumberQuestion',
    id: 'q2',
    questionText: 'Guess a number',
    minValue: 0,
    maxValue: 10,
    stepValue: 1,
  },
]

const RESPONSES = [
  {
    __typename: 'PredefinedResponse',
    question: { id: 'q1' },
    selectedAnswers: [{ id: 'a1' }],
    isCorrect: true,
  },
  {
    __typename: 'NumberResponse',
    question: { id: 'q2' },
    numberResponse: 7,
  },
]

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type AnyProps = any
function mountReview(props: Partial<AnyProps> = {}) {
  analyticsMock.mockReturnValue({ track: vi.fn() })
  submitMock.mockReturnValue({ executeMutation: vi.fn() })
  updateMock.mockReturnValue({ executeMutation: vi.fn() })
  return mountSuspended(QuizReviewMode, {
    props: {
      questions: QUESTIONS,
      responses: RESPONSES,
      revealCorrectAnswers: true,
      ...props,
    } as AnyProps,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountReview>>
type Exposed = {
  actionState: QuizActionState | undefined
  handlers: { next: () => void; previous: () => void }
}
const vm = (w: Wrapper) => w.vm as unknown as Exposed

describe('QuizReviewMode', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders the first question with its progress label', async () => {
    const wrapper = await mountReview()
    expect(wrapper.text()).toContain('What is 2+2?')
    expect(wrapper.text()).toContain('1 of 2')
    expect(wrapper.findComponent(QuizPredefinedQuestion).exists()).toBe(true)
    expect(wrapper.findComponent(QuizNumberQuestion).exists()).toBe(false)
  })

  it('passes the previously selected answer to the question', async () => {
    const wrapper = await mountReview()
    expect(
      wrapper
        .findComponent(QuizPredefinedQuestion)
        .props('preSelectedAnswerIds'),
    ).toEqual(['a1'])
  })

  // Review is where a participant reads why an answer was right, so the
  // descriptions must come along with the answers.
  it('shows answer descriptions on the reviewed question', async () => {
    const [predefined, ...rest] = QUESTIONS
    const wrapper = await mountReview({
      questions: [
        {
          ...predefined,
          predefinedAnswers: [
            {
              id: 'a1',
              answerText: 'Four',
              description: 'Two pairs make four.',
              isCorrect: true,
            },
            {
              id: 'a2',
              answerText: 'Five',
              description: null,
              isCorrect: false,
            },
          ],
        },
        ...rest,
      ],
    })

    const four = wrapper
      .findAll('button')
      .find((b) => b.text().includes('Four'))!
    expect(four.text()).toContain('Two pairs make four.')
  })

  it('navigates forward to the next question', async () => {
    const wrapper = await mountReview()

    vm(wrapper).handlers.next()
    await nextTick()

    expect(wrapper.text()).toContain('Guess a number')
    expect(wrapper.text()).toContain('2 of 2')
    expect(wrapper.findComponent(QuizNumberQuestion).exists()).toBe(true)
  })

  it('navigates back to the previous question', async () => {
    const wrapper = await mountReview()

    vm(wrapper).handlers.next()
    await nextTick()
    vm(wrapper).handlers.previous()
    await nextTick()

    expect(wrapper.text()).toContain('What is 2+2?')
  })

  it('emits finish when advancing past the last question', async () => {
    const wrapper = await mountReview()

    vm(wrapper).handlers.next() // -> q2 (last)
    await nextTick()
    vm(wrapper).handlers.next() // past last -> finish
    await nextTick()

    expect(wrapper.emitted('finish')).toBeTruthy()
  })

  it('forwards the current question action state (review mode)', async () => {
    const wrapper = await mountReview()
    expect(vm(wrapper).actionState?.mode).toBe('review')
  })

  // A map question used to be filtered out of review entirely, which left the
  // dot row one short and the question unreachable.
  describe('a map question', () => {
    const mapQuestion = {
      __typename: 'MapPinQuestion',
      id: 'q3',
      questionText: 'Where was this taken?',
      image: { url: 'https://cdn.test/photo.jpg' },
      mapImage: { url: 'https://cdn.test/map.png' },
      mapWidth: 1000,
      mapHeight: 500,
      scoringMode: 'POINT_RADIUS',
      fullPointsRadius: 40,
      zeroPointsRadius: 200,
      correctPosition: { x: 500, y: 250 },
      correctArea: null,
    }
    const mapResponse = {
      __typename: 'MapPinResponse',
      question: { id: 'q3' },
      id: 'r3',
      submittedPosition: { x: 120, y: 80 },
      pointsEarned: 60,
    }

    const mountMap = (props: Partial<AnyProps> = {}) =>
      mountReview({
        questions: [mapQuestion],
        responses: [mapResponse],
        ...props,
      })

    // The map fills the height it is given; a wrapper that does not grow
    // collapses the frame to nothing and the question renders blank.
    it('gives the question body room to fill', async () => {
      const wrapper = await mountMap()
      expect(wrapper.find('[data-review-body]').classes()).toContain('grow')
    })

    it('renders the map instead of dropping the question', async () => {
      const wrapper = await mountMap()
      expect(wrapper.findComponent(QuizMapPinQuestion).exists()).toBe(true)
      expect(wrapper.text()).toContain('Where was this taken?')
    })

    it('gives the footer its review navigation', async () => {
      const wrapper = await mountMap()
      expect(vm(wrapper).actionState?.mode).toBe('review')
    })

    it('shows the pin that was placed, and the answer', async () => {
      const wrapper = await mountMap()
      const question = wrapper.findComponent(QuizMapPinQuestion)

      expect(question.props('existingResponse')).toMatchObject({
        submittedPosition: { x: 120, y: 80 },
      })
      expect(question.props('showCorrectAnswers')).toBe(true)
    })

    // Two pictures, two places: the map belongs to the question body, and the
    // heading shows the picture the question asks about, as for every type.
    it('shows the question image in the heading, not the map', async () => {
      const wrapper = await mountMap()
      const heading = wrapper.findComponent({ name: 'QuizQuestionHeading' })
      expect(heading.props('image')).toEqual({
        url: 'https://cdn.test/photo.jpg',
      })
    })
  })
})
