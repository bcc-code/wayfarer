// @vitest-environment nuxt
import { describe, it, expect } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import {
  MapPinScoringMode,
  QuizQuestionType,
  QuizAnswerLabelStyle,
} from '../../app/api/generated'
import type { QuizQuestionFormData } from '../../layers/admin/app/components/admin/quiz/AdminQuizForm.vue'
import AdminQuizQuestionEditor from '../../layers/admin/app/components/admin/quiz/AdminQuizQuestionEditor.vue'

const questionTypeOptions = [
  { value: QuizQuestionType.Predefined, label: 'Flervalg' },
  { value: QuizQuestionType.FreeText, label: 'Fritekst' },
  { value: QuizQuestionType.Number, label: 'Tall' },
  { value: QuizQuestionType.Ordering, label: 'Rekkefølge' },
  { value: QuizQuestionType.MapPin, label: 'Kart' },
]

const predefined = (
  answers: { answerText: string; isCorrect: boolean; answerOrder: number }[],
) => ({
  questionType: QuizQuestionType.Predefined,
  questionText: 'Hvem skrev Romerbrevet?',
  questionOrder: 1,
  points: 1,
  allowMultipleSelection: false,
  predefinedAnswers: answers,
})

const mount = (question: Record<string, unknown>) =>
  mountSuspended(AdminQuizQuestionEditor, {
    props: { question, questionTypeOptions },
  })

const saveButton = (wrapper: Awaited<ReturnType<typeof mount>>) =>
  wrapper
    .findAllComponents({ name: 'UButton' })
    .find((button) => button.text().includes('spørsmål'))!

describe('AdminQuizQuestionEditor', () => {
  it('saves a complete question', async () => {
    const wrapper = await mount(
      predefined([
        { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
        { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
      ]),
    )

    expect(saveButton(wrapper).props('disabled')).toBe(false)
    await saveButton(wrapper).trigger('click')
    expect(wrapper.emitted('save')).toHaveLength(1)
  })

  // It used to `return` silently, so the button looked broken.
  it('says why it cannot be saved, instead of doing nothing', async () => {
    const wrapper = await mount(
      predefined([
        { answerText: 'Paulus', isCorrect: false, answerOrder: 1 },
        { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
      ]),
    )

    expect(wrapper.text()).toContain('Kryss av minst ett riktig svar')
    expect(saveButton(wrapper).props('disabled')).toBe(true)

    await saveButton(wrapper).trigger('click')
    expect(wrapper.emitted('save')).toBeUndefined()
  })

  const answered = () =>
    predefined([
      { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
      { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
    ])

  // Free to drag: `updateQuizQuestion` replaces the whole answer set in one
  // transaction, so the unique order index is never asked to hold a duplicate.
  it('lets the answers be dragged into a new order', async () => {
    const wrapper = await mount(answered())

    expect(wrapper.findAll('.answer-handle')).toHaveLength(2)
    expect(wrapper.text()).toContain('Dra for å endre rekkefølgen')
  })

  it('renumbers the answers after a drag', async () => {
    const wrapper = await mount(answered())

    const draggable = wrapper.findComponent({ name: 'VueDraggable' })
    await draggable.setValue(
      [
        {
          answerText: 'Peter',
          isCorrect: false,
          answerOrder: 2,
          localKey: 'a2',
        },
        {
          answerText: 'Paulus',
          isCorrect: true,
          answerOrder: 1,
          localKey: 'a1',
        },
      ],
      'modelValue',
    )
    draggable.vm.$emit('end')
    await wrapper.vm.$nextTick()

    await saveButton(wrapper).trigger('click')
    const saved = wrapper.emitted('save')?.[0]?.[0] as {
      predefinedAnswers: { answerText: string; answerOrder: number }[]
    }
    expect(
      saved.predefinedAnswers.map((a) => [a.answerText, a.answerOrder]),
    ).toEqual([
      ['Peter', 1],
      ['Paulus', 2],
    ])
  })

  // The button was simply greyed out with no explanation.
  it('says why a removal is blocked at two answers', async () => {
    const wrapper = await mount(answered())

    // UTooltip is stubbed globally in test/component/setup.ts, which keeps the
    // text as `data-tooltip`.
    const tooltips = wrapper
      .findAll('[data-tooltip]')
      .map((el) => el.attributes('data-tooltip'))
    expect(tooltips).toContain('Et flervalgsspørsmål trenger minst to svar')
  })

  it('says what the checkbox means before the answers, not after', async () => {
    const wrapper = await mount(answered())

    const text = wrapper.text()
    expect(text.indexOf('Kryss av for riktig(e) svar')).toBeGreaterThan(-1)
    expect(text.indexOf('Kryss av for riktig(e) svar')).toBeLessThan(
      text.indexOf('Tillat flere svar'),
    )
  })

  // Answers are whole sentences; a single-line input hid the end of most.
  it('gives each answer a growing textarea, not a one-line input', async () => {
    const wrapper = await mount(answered())

    const areas = wrapper.findAllComponents({ name: 'UTextarea' })
    // The question text and its description, plus one per answer.
    expect(areas).toHaveLength(4)
    expect(areas[2]!.props('autoresize')).toBe(true)
  })

  // The answers are the question; scoring and betting are settings about it.
  it('puts the answers before the scoring and betting settings', async () => {
    const wrapper = await mount(answered())

    const text = wrapper.text()
    const answers = text.indexOf('Svaralternativer')
    expect(answers).toBeGreaterThan(-1)
    expect(answers).toBeLessThan(text.indexOf('Poeng'))
    expect(answers).toBeLessThan(text.indexOf('Aktiver betting'))
  })

  // It used to sit above the betting box, away from the list it governs.
  it('keeps "Tillat flere svar" with the answers', async () => {
    const wrapper = await mount(answered())

    const text = wrapper.text()
    expect(text.indexOf('Tillat flere svar')).toBeLessThan(
      text.indexOf('Aktiver betting'),
    )
  })

  // The button that adds to a list belongs under the list, where the next
  // alternative will appear.
  it('puts the add button under the alternatives', async () => {
    const wrapper = await mount(
      predefined([
        { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
        { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
      ]),
    )

    // By document position, not by text: the answers live in textareas, whose
    // values never reach `text()`, and the preview repeats them further down.
    const list = wrapper.findComponent({ name: 'VueDraggable' }).element
    const button = wrapper
      .findAll('button')
      .find((candidate) =>
        candidate.text().includes('Legg til svaralternativ'),
      )!

    expect(
      list.compareDocumentPosition(button.element) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy()
  })

  // Points are awarded off `is_correct`, which free text and number answers
  // never get.
  it('says when points are actually awarded', async () => {
    const wrapper = await mount(
      predefined([
        { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
        { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
      ]),
    )

    expect(wrapper.text()).toContain('Gis når deltakeren treffer helt riktig')
  })

  it.each([
    ['Fritekst', QuizQuestionType.FreeText],
    ['Tall', QuizQuestionType.Number],
  ])('offers no points field for %s', async (_label, questionType) => {
    const wrapper = await mount({
      questionType,
      questionText: 'Hva husker du best?',
      questionOrder: 1,
    })

    expect(wrapper.text()).not.toContain('Poeng')
  })

  // A number left behind by an earlier type choice would still count towards
  // the max score a participant is shown, while never paying out.
  it('drops points a question type cannot earn', async () => {
    const wrapper = await mount({
      questionType: QuizQuestionType.FreeText,
      questionText: 'Hva husker du best?',
      questionOrder: 1,
      points: 10,
    })

    await saveButton(wrapper).trigger('click')

    expect(wrapper.emitted('save')?.[0]?.[0]).toMatchObject({
      points: undefined,
    })
  })

  describe('answer descriptions', () => {
    const withDescription = () =>
      predefined([
        {
          answerText: 'Kjøttgryten fra Egypt',
          description: 'En gryte som symboliserer maten.',
          isCorrect: true,
          answerOrder: 1,
        },
        { answerText: 'Melkekrukken', isCorrect: false, answerOrder: 2 },
      ] as Parameters<typeof predefined>[0])

    const descriptionButtons = (wrapper: Awaited<ReturnType<typeof mount>>) =>
      wrapper
        .findAllComponents({ name: 'UButton' })
        .filter((button) => button.text() === 'Beskrivelse')

    const descriptionFields = (wrapper: Awaited<ReturnType<typeof mount>>) =>
      wrapper
        .findAllComponents({ name: 'UTextarea' })
        .filter((area) =>
          area
            .find('textarea')
            .attributes('aria-label')
            ?.startsWith('Beskrivelse'),
        )

    // Most quizzes never use descriptions; they should look as before.
    it('keeps the field closed for answers without a description', async () => {
      const wrapper = await mount(answered())

      expect(descriptionFields(wrapper)).toHaveLength(0)
      expect(descriptionButtons(wrapper)).toHaveLength(2)
    })

    it('shows an existing description open', async () => {
      const wrapper = await mount(withDescription())

      const fields = descriptionFields(wrapper)
      expect(fields).toHaveLength(1)
      expect(fields[0]!.find('textarea').element.value).toBe(
        'En gryte som symboliserer maten.',
      )
      // Only the answer without one offers to add it.
      expect(descriptionButtons(wrapper)).toHaveLength(1)
    })

    it('opens the field for an answer and saves what is typed', async () => {
      const wrapper = await mount(answered())

      await descriptionButtons(wrapper)[1]!.trigger('click')
      const fields = descriptionFields(wrapper)
      expect(fields).toHaveLength(1)
      expect(fields[0]!.find('textarea').attributes('aria-label')).toBe(
        'Beskrivelse for svar 2',
      )

      await fields[0]!.find('textarea').setValue('Han ble korsfestet i Roma.')
      await saveButton(wrapper).trigger('click')

      const saved = wrapper.emitted('save')?.[0]?.[0] as {
        predefinedAnswers: { answerText: string; description?: string }[]
      }
      expect(saved.predefinedAnswers[0]!.description).toBeUndefined()
      expect(saved.predefinedAnswers[1]!.description).toBe(
        'Han ble korsfestet i Roma.',
      )
    })

    // Saving rewrites every answer, so a description the editor did not carry
    // through would be erased by an unrelated edit.
    it('keeps an existing description when something else is edited', async () => {
      const wrapper = await mount(withDescription())

      await wrapper
        .findAllComponents({ name: 'UTextarea' })[0]!
        .find('textarea')
        .setValue('Hva er ukas greie?')
      await saveButton(wrapper).trigger('click')

      const saved = wrapper.emitted('save')?.[0]?.[0] as {
        predefinedAnswers: { description?: string }[]
      }
      expect(saved.predefinedAnswers[0]!.description).toBe(
        'En gryte som symboliserer maten.',
      )
    })
  })
})

/**
 * The image belongs to the question, not to one question type, so it has to
 * survive a save whichever type is being edited — and a removed one has to
 * travel as a blank string rather than fall out of the saved question.
 */
describe('AdminQuizQuestionEditor image', () => {
  const savedImage = async (question: Record<string, unknown>) => {
    const wrapper = await mount(question)
    await saveButton(wrapper).trigger('click')
    const saved = wrapper.emitted('save')?.[0]?.[0] as { image?: string }
    return saved.image
  }

  it('keeps the image on a predefined question', async () => {
    const image = await savedImage({
      ...predefined([
        { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
        { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
      ]),
      image: 'https://cdn.example.test/q.png',
    })

    expect(image).toBe('https://cdn.example.test/q.png')
  })

  it('keeps the image on a question type that has no answers', async () => {
    const image = await savedImage({
      questionType: QuizQuestionType.FreeText,
      questionText: 'Hva betyr nåde?',
      questionOrder: 1,
      image: 'https://cdn.example.test/q.png',
    })

    expect(image).toBe('https://cdn.example.test/q.png')
  })

  it('saves a blank image for a question without one', async () => {
    const image = await savedImage({
      questionType: QuizQuestionType.FreeText,
      questionText: 'Hva betyr nåde?',
      questionOrder: 1,
    })

    expect(image).toBe('')
  })

  it('offers an upload field for the image', async () => {
    const wrapper = await mount({
      questionType: QuizQuestionType.FreeText,
      questionText: 'Hva betyr nåde?',
      questionOrder: 1,
    })

    expect(wrapper.findComponent({ name: 'AdminFileUpload' }).exists()).toBe(
      true,
    )
  })
})

/**
 * The label follows each alternative's position, so the editor stores only
 * the style — nothing to retype after a drag.
 */
describe('AdminQuizQuestionEditor answer labels', () => {
  const twoAnswers = [
    { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
    { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
  ]

  it('saves the chosen label style', async () => {
    const wrapper = await mount({
      ...predefined(twoAnswers),
      answerLabelStyle: QuizAnswerLabelStyle.Alpha,
    })
    await saveButton(wrapper).trigger('click')

    const saved = wrapper.emitted('save')?.[0]?.[0] as {
      answerLabelStyle?: string
    }
    expect(saved.answerLabelStyle).toBe(QuizAnswerLabelStyle.Alpha)
  })

  it('saves NONE for a question that was never given a style', async () => {
    const wrapper = await mount(predefined(twoAnswers))
    await saveButton(wrapper).trigger('click')

    const saved = wrapper.emitted('save')?.[0]?.[0] as {
      answerLabelStyle?: string
    }
    expect(saved.answerLabelStyle).toBe(QuizAnswerLabelStyle.None)
  })

  // Only predefined questions have alternatives to label.
  it('leaves the style off a question type with no alternatives', async () => {
    const wrapper = await mount({
      questionType: QuizQuestionType.FreeText,
      questionText: 'Hva betyr nåde?',
      questionOrder: 1,
    })
    await saveButton(wrapper).trigger('click')

    const saved = wrapper.emitted('save')?.[0]?.[0] as {
      answerLabelStyle?: string
    }
    expect(saved.answerLabelStyle).toBeUndefined()
  })

  describe('map pin', () => {
    const mapQuestion = (overrides: Record<string, unknown> = {}) => ({
      questionType: QuizQuestionType.MapPin,
      questionText: 'Hvor ble bildet tatt?',
      questionOrder: 1,
      points: 100,
      mapPin: {
        scoringMode: MapPinScoringMode.PointRadius,
        imageUrl: 'https://example.test/tempelet.png',
        mapWidth: 1200,
        mapHeight: 600,
        target: { x: 600, y: 300 },
        fullPointsRadius: 40,
        zeroPointsRadius: 200,
      },
      ...overrides,
    })

    // MAP_PIN requires points > 0, and the editor used to drop them.
    it('offers the points field', async () => {
      const wrapper = await mount(mapQuestion())
      await saveButton(wrapper).trigger('click')

      const saved = wrapper.emitted('save')?.[0]?.[0] as QuizQuestionFormData
      expect(saved.points).toBe(100)
    })

    it('does not offer betting', async () => {
      const wrapper = await mount(mapQuestion())
      expect(wrapper.text()).not.toContain('Aktiver betting')
    })

    // Two images: the picture above the question text, as on every other
    // type, and the map the pin goes on.
    it('offers a map image beside the question image', async () => {
      const wrapper = await mount(mapQuestion())
      const uploads = wrapper.findAllComponents({ name: 'AdminFileUpload' })

      expect(uploads).toHaveLength(2)
      expect(uploads[0]!.props('modelValue')).toBeUndefined()
      expect(uploads[1]!.props('modelValue')).toBe(
        'https://example.test/tempelet.png',
      )
    })

    it('saves the map on the map config, not as the question image', async () => {
      const wrapper = await mount(mapQuestion({ image: 'https://cdn/x.png' }))
      await saveButton(wrapper).trigger('click')

      const saved = wrapper.emitted('save')?.[0]?.[0] as QuizQuestionFormData
      expect(saved.image).toBe('https://cdn/x.png')
      expect(saved.mapPin?.imageUrl).toBe('https://example.test/tempelet.png')
    })

    // The map editor renders the map full size; the upload field would
    // otherwise show a second, smaller copy of it right above.
    it('leaves the map thumbnail to the editor', async () => {
      const wrapper = await mount(mapQuestion())
      const uploads = wrapper.findAllComponents({ name: 'AdminFileUpload' })
      expect(uploads[1]!.props('hidePreview')).toBe(true)
    })

    it('keeps the thumbnail for every other question type', async () => {
      const wrapper = await mount(predefined(twoAnswers))
      expect(
        wrapper.findComponent({ name: 'AdminFileUpload' }).props('hidePreview'),
      ).toBe(false)
    })

    it('saves only the active mode fields', async () => {
      const wrapper = await mount(mapQuestion())
      await saveButton(wrapper).trigger('click')

      const saved = wrapper.emitted('save')?.[0]?.[0] as QuizQuestionFormData
      expect(saved.mapPin?.target).toEqual({ x: 600, y: 300 })
      expect(saved.mapPin?.polygon).toBeUndefined()
      expect(saved.bettingEnabled).toBe(false)
    })

    it('blocks the save while the area is unusable', async () => {
      const wrapper = await mount(
        mapQuestion({
          mapPin: {
            scoringMode: MapPinScoringMode.Polygon,
            imageUrl: 'https://example.test/tempelet.png',
            mapWidth: 1200,
            mapHeight: 600,
            polygon: [
              { x: 10, y: 10 },
              { x: 100, y: 10 },
            ],
          },
        }),
      )

      expect(wrapper.text()).toContain('minst 3 hjørner')
      expect(saveButton(wrapper).props('disabled')).toBe(true)
    })

    // The dialog deep-copies nested structures so Avbryt discards edits.
    it('does not write through to the question it was given', async () => {
      const question = mapQuestion()
      const wrapper = await mount(question)

      const editor = wrapper.findComponent({ name: 'AdminQuizMapEditor' })
      editor.vm.$emit('update:modelValue', {
        ...question.mapPin,
        target: { x: 1, y: 2 },
      })
      await nextTick()

      expect(question.mapPin.target).toEqual({ x: 600, y: 300 })
    })
  })
})

/**
 * The description is cleaned off the question on save like every other field,
 * so it has to survive `handleSave` for each question type rather than only
 * the branch that happens to be tested.
 */
describe('AdminQuizQuestionEditor description', () => {
  const savedDescription = async (question: Record<string, unknown>) => {
    const wrapper = await mount(question)
    await saveButton(wrapper).trigger('click')
    const saved = wrapper.emitted('save')?.[0]?.[0] as { description?: string }
    return saved.description
  }

  it('keeps the description on a predefined question', async () => {
    const description = await savedDescription({
      ...predefined([
        { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
        { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
      ]),
      description: 'Svar med fullt navn.',
    })

    expect(description).toBe('Svar med fullt navn.')
  })

  it('keeps the description on a question type that has no answers', async () => {
    const description = await savedDescription({
      questionType: QuizQuestionType.FreeText,
      questionText: 'Hva betyr nåde?',
      questionOrder: 1,
      description: 'Skriv med dine egne ord.',
    })

    expect(description).toBe('Skriv med dine egne ord.')
  })

  it('offers the field with a label of its own', async () => {
    const wrapper = await mount(
      predefined([
        { answerText: 'Paulus', isCorrect: true, answerOrder: 1 },
        { answerText: 'Peter', isCorrect: false, answerOrder: 2 },
      ]),
    )

    expect(wrapper.text()).toContain('Beskrivelse')
  })
})
