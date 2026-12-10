// @vitest-environment nuxt
import { describe, it, expect } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import { QuizQuestionType, QuizAnswerLabelStyle } from '../../app/api/generated'
import AdminQuizQuestionPreview from '../../layers/admin/app/components/admin/quiz/AdminQuizQuestionPreview.vue'
import QuizPredefinedQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizPredefinedQuestion.vue'
import QuizOrderingQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizOrderingQuestion.vue'
import QuizFreeTextQuestion from '../../layers/user/app/components/challenges/quiz/questions/QuizFreeTextQuestion.vue'

const predefined = {
  questionType: QuizQuestionType.Predefined,
  questionText: 'Hvem skrev Romerbrevet?',
  questionOrder: 1,
  allowMultipleSelection: false,
  predefinedAnswers: [
    { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
    { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
  ],
}

/**
 * The preview renders the participant app's own question components, so an
 * organiser sees the real thing rather than the admin's idea of it.
 */
describe('AdminQuizQuestionPreview', () => {
  it('shows the question and its alternatives as a participant sees them', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: { question: predefined },
    })

    expect(wrapper.findComponent(QuizPredefinedQuestion).exists()).toBe(true)
    expect(wrapper.text()).toContain('Hvem skrev Romerbrevet?')
    expect(wrapper.text()).toContain('Paulus')
    expect(wrapper.text()).toContain('Peter')
  })

  // The preview follows the editor, so a description shows while it is typed,
  // and a field opened but left empty adds nothing.
  it('shows answer descriptions as a participant sees them', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: {
        question: {
          ...predefined,
          predefinedAnswers: [
            {
              answerText: 'Paulus',
              description: 'Apostelen som skrev til romerne.',
              isCorrect: true,
              answerOrder: 1,
            },
            {
              answerText: 'Peter',
              description: '',
              isCorrect: false,
              answerOrder: 2,
            },
          ],
        },
      },
    })

    const alternatives = wrapper.findAll('button')
    const paulus = alternatives.find((b) => b.text().includes('Paulus'))!
    const peter = alternatives.find((b) => b.text().includes('Peter'))!
    expect(paulus.text()).toContain('Apostelen som skrev til romerne.')
    expect(peter.text()).toBe('Peter')
  })

  it.each([
    ['ordering', QuizQuestionType.Ordering, QuizOrderingQuestion],
    ['free text', QuizQuestionType.FreeText, QuizFreeTextQuestion],
  ])(
    'renders a %s question with its own component',
    async (_name, questionType, component) => {
      const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
        props: {
          question: {
            questionType,
            questionText: 'Sett i rekkefølge',
            questionOrder: 1,
            orderingItems: [
              { itemText: 'Først', correctOrder: 1 },
              { itemText: 'Så', correctOrder: 2 },
            ],
          },
        },
      })

      expect(wrapper.findComponent(component).exists()).toBe(true)
    },
  )

  // A draft has no ids until it is saved, and the components key on them.
  it('gives unsaved alternatives ids of their own', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: { question: predefined },
    })

    const answers = wrapper
      .findComponent(QuizPredefinedQuestion)
      .props('question').predefinedAnswers as { id: string }[]

    expect(answers.map((answer) => answer.id)).toEqual(['answer-0', 'answer-1'])
  })

  // Nothing in a preview may be answered.
  it('renders every question read-only', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: { question: predefined },
    })

    expect(
      wrapper.findComponent(QuizPredefinedQuestion).props('readonly'),
    ).toBe(true)
  })
})

describe('AdminQuizQuestionPreview image', () => {
  it('shows the question image above the question text', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: {
        question: { ...predefined, image: 'https://cdn.example.test/q.png' },
      },
    })

    const img = wrapper.find('img')
    expect(img.exists()).toBe(true)
    expect(img.attributes('src')).toBe('https://cdn.example.test/q.png')
    // The alt text is the question: the image is what is being asked about.
    expect(img.attributes('alt')).toBe('Hvem skrev Romerbrevet?')
  })

  it('renders no image when the question has none', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: { question: predefined },
    })

    expect(wrapper.find('img').exists()).toBe(false)
  })
})

describe('AdminQuizQuestionPreview answer labels', () => {
  it('shows the labels a participant will see', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: {
        question: {
          ...predefined,
          answerLabelStyle: QuizAnswerLabelStyle.Alpha,
        },
      },
    })

    expect(wrapper.text()).toContain('A.')
    expect(wrapper.text()).toContain('B.')
  })

  it('shows no labels when the question is unlabelled', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: { question: predefined },
    })

    expect(wrapper.text()).not.toContain('A.')
  })

  // There is no participant map view to render yet, so the preview says so
  // rather than leaving the phone frame blank below the map.
  it('explains that a map question cannot be previewed', async () => {
    const wrapper = await mountSuspended(AdminQuizQuestionPreview, {
      props: {
        question: {
          questionType: QuizQuestionType.MapPin,
          questionText: 'Hvor ble bildet tatt?',
          questionOrder: 1,
          image: 'https://example.test/tempelet.png',
        },
      },
    })

    expect(wrapper.text()).toContain('Hvor ble bildet tatt?')
    expect(wrapper.text()).toContain('setter én nål på kartet')
    expect(wrapper.find('img').attributes('src')).toContain('tempelet.png')
  })
})
