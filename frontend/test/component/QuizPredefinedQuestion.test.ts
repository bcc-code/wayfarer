// @vitest-environment nuxt
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import QuizPredefinedQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizPredefinedQuestion.vue'
import type {
  QuizActionState,
  QuizActionHandlers,
} from '../../layers/user/app/components/challenges/quiz/types'
import { QuizSessionState } from '~/api/generated'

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

type Props = InstanceType<typeof QuizPredefinedQuestion>['$props']

const QUESTION = {
  id: 'Q1',
  predefinedAnswers: [
    { id: 'a1', answerText: 'Yes', isCorrect: true },
    { id: 'a2', answerText: 'No', isCorrect: false },
  ],
}

// Make the submit mutation resolve as the given answer correctness.
function resolveSubmitAs(isCorrect: boolean | null) {
  submitAnswer.mockResolvedValue({
    data: {
      submitQuizAnswer: { __typename: 'PredefinedResponse', isCorrect },
    },
  })
}

function mountQ(props: Partial<Props> = {}) {
  analyticsMock.mockReturnValue({ track })
  submitMock.mockReturnValue({ executeMutation: submitAnswer })
  updateMock.mockReturnValue({ executeMutation: updateAnswer })
  return mountSuspended(QuizPredefinedQuestion, {
    props: {
      question: QUESTION,
      totalQuestions: 3,
      currentIndex: 0,
      submissionId: 'SUB1',
      ...props,
    } as Props,
  })
}

type Wrapper = Awaited<ReturnType<typeof mountQ>>
const alt = (w: Wrapper, text: string) =>
  w.findAll('button').find((b) => b.text().includes(text))!
// Exposed via defineExpose({ actionState, handlers }).
type Exposed = { actionState: QuizActionState; handlers: QuizActionHandlers }
const state = (w: Wrapper) => (w.vm as unknown as Exposed).actionState
const handlers = (w: Wrapper) => (w.vm as unknown as Exposed).handlers

describe('QuizPredefinedQuestion', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resolveSubmitAs(true)
    updateAnswer.mockResolvedValue({
      data: {
        updateQuizAnswer: { __typename: 'PredefinedResponse', id: 'R1' },
      },
    })
  })

  it('renders every alternative', async () => {
    const wrapper = await mountQ()
    expect(wrapper.text()).toContain('Yes')
    expect(wrapper.text()).toContain('No')
  })

  it('shows a description under its answer, and nothing for one without', async () => {
    const wrapper = await mountQ({
      question: {
        id: 'Q1',
        predefinedAnswers: [
          {
            id: 'a1',
            answerText: 'Melkekrukken',
            description: 'En krukke til oppbevaring av melk.',
            isCorrect: true,
          },
          {
            id: 'a2',
            answerText: 'Melkisedeks kappe',
            description: null,
            isCorrect: false,
          },
        ],
      } as Props['question'],
    })

    const described = alt(wrapper, 'Melkekrukken')
    expect(described.text()).toContain('En krukke til oppbevaring av melk.')
    // The description sits below the answer text, not before or beside it.
    expect(described.text().indexOf('Melkekrukken')).toBeLessThan(
      described.text().indexOf('En krukke'),
    )

    // Without one, the card is exactly the answer text, as before.
    expect(alt(wrapper, 'Melkisedeks kappe').text()).toBe('Melkisedeks kappe')
  })

  it('cannot submit until an answer is selected', async () => {
    const wrapper = await mountQ()
    expect(state(wrapper).canSubmit).toBe(false)

    await alt(wrapper, 'Yes').trigger('click')
    expect(state(wrapper).canSubmit).toBe(true)
  })

  it('submits the selected answer and records analytics', async () => {
    const wrapper = await mountQ()
    await alt(wrapper, 'Yes').trigger('click')

    await handlers(wrapper).submit()
    await flushPromises()

    expect(submitAnswer).toHaveBeenCalledWith({
      submissionId: 'SUB1',
      input: {
        questionId: 'Q1',
        selectedAnswerIds: ['a1'],
        betAmount: undefined,
      },
    })
    expect(track).toHaveBeenCalledWith(
      'quiz_answer_submitted',
      expect.objectContaining({ question_id: 'Q1', is_correct: true }),
    )
    expect(state(wrapper).isAnswerLocked).toBe(true)
  })

  it('reveals correct/incorrect answers when revealCorrectAnswers is set', async () => {
    // NB: revealCorrectAnswers is a Boolean prop, so an *absent* value coerces
    // to false (Vue prop casting) — the parent must pass it explicitly to reveal.
    resolveSubmitAs(false)
    const wrapper = await mountQ({ revealCorrectAnswers: true })
    await alt(wrapper, 'No').trigger('click') // pick the wrong one
    await handlers(wrapper).submit()
    await flushPromises()

    // The correct answer ('Yes') is flagged, and the selected wrong answer
    // ('No') gets the negative "your answer" treatment.
    expect(wrapper.text()).toContain('Correct answer')
    expect(wrapper.find('.bg-accent-positive').exists()).toBe(true)
    expect(wrapper.find('.bg-accent-negative').exists()).toBe(true)
  })

  it('hides correctness when revealCorrectAnswers is false', async () => {
    resolveSubmitAs(false)
    const wrapper = await mountQ({ revealCorrectAnswers: false })
    await alt(wrapper, 'No').trigger('click')
    await handlers(wrapper).submit()
    await flushPromises()

    expect(wrapper.text()).not.toContain('Correct answer')
    expect(wrapper.text()).not.toContain('Incorrect answer')
    // The selected answer is still shown as locked ("Your answer").
    expect(wrapper.text()).toContain('Your answer')
  })

  it('emits answerSubmitted with the result on continue', async () => {
    const wrapper = await mountQ()
    await alt(wrapper, 'Yes').trigger('click')
    await handlers(wrapper).submit()
    await flushPromises()

    handlers(wrapper).continue()

    const emitted = wrapper.emitted('answerSubmitted')
    expect(emitted).toBeTruthy()
    expect(emitted![0]![0]).toEqual({ questionId: 'Q1', isCorrect: true })
  })

  it('does not submit when nothing is selected', async () => {
    const wrapper = await mountQ()
    await handlers(wrapper).submit()
    await flushPromises()
    expect(submitAnswer).not.toHaveBeenCalled()
  })

  /**
   * The backend has always validated and graded a set of answers
   * (`quizgrading.CheckSelection` / `SelectionCorrect`); only this component
   * was single-answer, so `allowMultipleSelection` had no effect at all.
   */
  describe('a question that takes several answers', () => {
    const MULTI = {
      id: 'Q1',
      allowMultipleSelection: true,
      predefinedAnswers: [
        { id: 'a1', answerText: 'Yes', isCorrect: true },
        { id: 'a2', answerText: 'No', isCorrect: true },
        { id: 'a3', answerText: 'Maybe', isCorrect: false },
      ],
    }

    it('keeps each selection instead of replacing the last', async () => {
      const wrapper = await mountQ({ question: MULTI })

      await alt(wrapper, 'Yes').trigger('click')
      await alt(wrapper, 'No').trigger('click')
      await handlers(wrapper).submit()
      await flushPromises()

      expect(submitAnswer).toHaveBeenCalledWith(
        expect.objectContaining({
          input: expect.objectContaining({ selectedAnswerIds: ['a1', 'a2'] }),
        }),
      )
    })

    it('takes a selection back when it is tapped again', async () => {
      const wrapper = await mountQ({ question: MULTI })

      await alt(wrapper, 'Yes').trigger('click')
      await alt(wrapper, 'No').trigger('click')
      await alt(wrapper, 'Yes').trigger('click')
      await handlers(wrapper).submit()
      await flushPromises()

      expect(submitAnswer).toHaveBeenCalledWith(
        expect.objectContaining({
          input: expect.objectContaining({ selectedAnswerIds: ['a2'] }),
        }),
      )
    })

    it('cannot submit once the last selection is taken back', async () => {
      const wrapper = await mountQ({ question: MULTI })

      await alt(wrapper, 'Yes').trigger('click')
      expect(state(wrapper).canSubmit).toBe(true)

      await alt(wrapper, 'Yes').trigger('click')
      expect(state(wrapper).canSubmit).toBe(false)
    })

    it('tells the user that more than one answer is wanted', async () => {
      const wrapper = await mountQ({ question: MULTI })
      expect(wrapper.text()).toContain('Select every answer that is correct')
    })

    it('restores every answer of a resumed response', async () => {
      const wrapper = await mountQ({
        question: MULTI,
        existingResponse: {
          id: 'R1',
          isCorrect: true,
          selectedAnswers: [{ id: 'a1' }, { id: 'a2' }],
        },
      })

      expect(
        wrapper
          .findAllComponents({ name: 'QuizAlternative' })
          .filter((c) => c.props('selected'))
          .map((c) => c.props('text')),
      ).toEqual(['Yes', 'No'])
    })
  })

  describe('a question that takes one answer', () => {
    it('replaces the selection rather than adding to it', async () => {
      const wrapper = await mountQ()

      await alt(wrapper, 'Yes').trigger('click')
      await alt(wrapper, 'No').trigger('click')
      await handlers(wrapper).submit()
      await flushPromises()

      expect(submitAnswer).toHaveBeenCalledWith(
        expect.objectContaining({
          input: expect.objectContaining({ selectedAnswerIds: ['a2'] }),
        }),
      )
    })

    it('does not take a selection back when it is tapped again', async () => {
      const wrapper = await mountQ()

      await alt(wrapper, 'Yes').trigger('click')
      await alt(wrapper, 'Yes').trigger('click')

      expect(state(wrapper).canSubmit).toBe(true)
    })

    it('shows no multiple-answer hint', async () => {
      const wrapper = await mountQ()
      expect(wrapper.text()).not.toContain('Select every answer')
    })
  })

  describe('actionMode reflects the session state', () => {
    it.each([
      { props: {}, mode: 'normal' },
      {
        props: { sessionState: QuizSessionState.Open },
        mode: 'session-betting',
      },
      {
        props: { sessionState: QuizSessionState.Locked },
        mode: 'session-locked',
      },
      {
        props: { sessionState: QuizSessionState.Finished },
        mode: 'session-results',
      },
      { props: { readonly: true }, mode: 'review' },
    ])('is $mode', async ({ props, mode }) => {
      const wrapper = await mountQ(props)
      expect(state(wrapper).mode).toBe(mode)
    })
  })

  it('resumes as locked when an existing response is provided', async () => {
    const wrapper = await mountQ({
      existingResponse: {
        selectedAnswers: [{ id: 'a1' }],
        isCorrect: true,
      } as never,
    })

    expect(state(wrapper).isAnswerLocked).toBe(true)
    // Alternatives are disabled once locked.
    expect(alt(wrapper, 'Yes').attributes('disabled')).toBeDefined()
  })

  describe('inside an OPEN session', () => {
    const openProps = {
      sessionState: QuizSessionState.Open,
      betAmount: 25,
    } as Partial<Props>

    it('does not treat a resumed answer as locked, so it can still be changed', async () => {
      const wrapper = await mountQ({
        ...openProps,
        existingResponse: {
          id: 'R1',
          selectedAnswers: [{ id: 'a1' }],
        } as never,
      })

      expect(state(wrapper).mode).toBe('session-betting')
      // Saved, but revisable — the whole point of an OPEN session.
      expect(state(wrapper).isBetSaved).toBe(true)
      expect(state(wrapper).canChangeBet).toBe(true)
      expect(state(wrapper).isAnswerLocked).toBe(false)
    })

    it('updates the existing response instead of submitting a second one', async () => {
      const wrapper = await mountQ({
        ...openProps,
        existingResponse: {
          id: 'R1',
          selectedAnswers: [{ id: 'a1' }],
        } as never,
      })

      handlers(wrapper).changeBet()
      await flushPromises()
      await alt(wrapper, 'No').trigger('click')
      await handlers(wrapper).submit()
      await flushPromises()

      expect(submitAnswer).not.toHaveBeenCalled()
      expect(updateAnswer).toHaveBeenCalledWith({
        responseId: 'R1',
        input: { selectedAnswerIds: ['a2'], betAmount: 25 },
      })
    })

    it('submits the first time, then updates on every later change', async () => {
      submitAnswer.mockResolvedValue({
        data: {
          submitQuizAnswer: { __typename: 'PredefinedResponse', id: 'R9' },
        },
      })
      const wrapper = await mountQ(openProps)

      await alt(wrapper, 'Yes').trigger('click')
      await handlers(wrapper).submit()
      await flushPromises()
      expect(submitAnswer).toHaveBeenCalledTimes(1)

      handlers(wrapper).changeBet()
      await flushPromises()
      await alt(wrapper, 'No').trigger('click')
      await handlers(wrapper).submit()
      await flushPromises()

      expect(submitAnswer).toHaveBeenCalledTimes(1)
      expect(updateAnswer).toHaveBeenCalledWith({
        responseId: 'R9',
        input: { selectedAnswerIds: ['a2'], betAmount: 25 },
      })
    })

    it('re-locks the alternatives after saving until the user asks to change', async () => {
      const wrapper = await mountQ({
        ...openProps,
        existingResponse: {
          id: 'R1',
          selectedAnswers: [{ id: 'a1' }],
        } as never,
      })

      expect(alt(wrapper, 'Yes').attributes('disabled')).toBeDefined()
      handlers(wrapper).changeBet()
      await flushPromises()
      expect(alt(wrapper, 'Yes').attributes('disabled')).toBeUndefined()
    })

    it('never reveals correctness while the session is still open', async () => {
      const wrapper = await mountQ({
        ...openProps,
        existingResponse: {
          id: 'R1',
          selectedAnswers: [{ id: 'a1' }],
          isCorrect: true,
        } as never,
      })

      expect(wrapper.html()).not.toContain('correct')
      expect(state(wrapper).isAnswerLocked).toBe(false)
    })
  })

  describe('once the session is LOCKED', () => {
    it('freezes the answer', async () => {
      const wrapper = await mountQ({
        sessionState: QuizSessionState.Locked,
        existingResponse: {
          id: 'R1',
          selectedAnswers: [{ id: 'a1' }],
        } as never,
      })

      expect(state(wrapper).mode).toBe('session-locked')
      expect(state(wrapper).isAnswerLocked).toBe(true)
      expect(alt(wrapper, 'Yes').attributes('disabled')).toBeDefined()
    })
  })
})
