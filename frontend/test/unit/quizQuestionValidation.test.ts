import { describe, it, expect } from 'vitest'
import { MapPinScoringMode, QuizQuestionType } from '../../app/api/generated'
import { validateQuizQuestion } from '../../layers/admin/app/utils/quizQuestionValidation'

const predefined = (
  answers: { answerText: string; isCorrect: boolean }[],
  questionText = 'Hvem skrev Romerbrevet?',
) => ({
  questionType: QuizQuestionType.Predefined,
  questionText,
  predefinedAnswers: answers,
})

describe('validateQuizQuestion', () => {
  it('accepts a complete multiple-choice question', () => {
    expect(
      validateQuizQuestion(
        predefined([
          { answerText: 'Paulus', isCorrect: true },
          { answerText: 'Peter', isCorrect: false },
        ]),
      ),
    ).toBeUndefined()
  })

  it('requires question text', () => {
    expect(
      validateQuizQuestion(
        predefined([{ answerText: 'Paulus', isCorrect: true }], '   '),
      ),
    ).toContain('mangler tekst')
  })

  it('requires two answers', () => {
    expect(
      validateQuizQuestion(
        predefined([{ answerText: 'Paulus', isCorrect: true }]),
      ),
    ).toContain('minst to svar')
  })

  // The case that silently did nothing before.
  it('requires a correct answer', () => {
    expect(
      validateQuizQuestion(
        predefined([
          { answerText: 'Paulus', isCorrect: false },
          { answerText: 'Peter', isCorrect: false },
        ]),
      ),
    ).toContain('riktig svar')
  })

  /**
   * Grading matches the selection against the correct answers as a set, so a
   * second correct answer the UI will not let anyone pick makes the question
   * impossible — every attempt is graded wrong.
   */
  describe('more than one correct answer', () => {
    const twoCorrect = (allowMultipleSelection?: boolean) => ({
      ...predefined([
        { answerText: 'Paulus', isCorrect: true },
        { answerText: 'Peter', isCorrect: true },
        { answerText: 'Johannes', isCorrect: false },
      ]),
      allowMultipleSelection,
    })

    it('is rejected while the question takes a single answer', () => {
      expect(validateQuizQuestion(twoCorrect(false))).toContain(
        'Tillat flere svar',
      )
    })

    it('is rejected when the setting is absent, as it is on an older question', () => {
      expect(validateQuizQuestion(twoCorrect(undefined))).toContain(
        'Tillat flere svar',
      )
    })

    it('is accepted once the question takes several', () => {
      expect(validateQuizQuestion(twoCorrect(true))).toBeUndefined()
    })

    it('leaves a single correct answer alone either way', () => {
      const oneCorrect = {
        ...predefined([
          { answerText: 'Paulus', isCorrect: true },
          { answerText: 'Peter', isCorrect: false },
        ]),
        allowMultipleSelection: true,
      }
      expect(validateQuizQuestion(oneCorrect)).toBeUndefined()
    })
  })

  it('requires every answer to have text', () => {
    expect(
      validateQuizQuestion(
        predefined([
          { answerText: 'Paulus', isCorrect: true },
          { answerText: '  ', isCorrect: false },
        ]),
      ),
    ).toContain('må ha tekst')
  })

  it('checks ordering questions for enough non-empty items', () => {
    const ordering = (items: { itemText: string }[]) => ({
      questionType: QuizQuestionType.Ordering,
      questionText: 'Sorter hendelsene',
      orderingItems: items,
    })

    expect(validateQuizQuestion(ordering([{ itemText: 'Ett' }]))).toContain(
      'minst to ledd',
    )
    expect(
      validateQuizQuestion(ordering([{ itemText: 'Ett' }, { itemText: '' }])),
    ).toContain('må ha tekst')
    expect(
      validateQuizQuestion(ordering([{ itemText: 'Ett' }, { itemText: 'To' }])),
    ).toBeUndefined()
  })

  it('rejects an inverted number range', () => {
    const number = (minValue?: number, maxValue?: number) => ({
      questionType: QuizQuestionType.Number,
      questionText: 'Hvor mange?',
      minValue,
      maxValue,
    })

    expect(validateQuizQuestion(number(10, 5))).toContain('større enn')
    expect(validateQuizQuestion(number(5, 10))).toBeUndefined()
    expect(validateQuizQuestion(number(undefined, 10))).toBeUndefined()
    expect(validateQuizQuestion(number(Number.NaN, 5))).toBeUndefined()
  })

  it('accepts a free-text question with only its text', () => {
    expect(
      validateQuizQuestion({
        questionType: QuizQuestionType.FreeText,
        questionText: 'Skriv en refleksjon',
      }),
    ).toBeUndefined()
  })

  it('rejects points on a question with betting', () => {
    const answers = [
      { answerText: 'Paulus', isCorrect: true },
      { answerText: 'Peter', isCorrect: false },
    ]
    expect(
      validateQuizQuestion({
        ...predefined(answers),
        bettingEnabled: true,
        points: 10,
      }),
    ).toContain('innsats kan ikke også gi poeng')
    expect(
      validateQuizQuestion({
        ...predefined(answers),
        bettingEnabled: true,
        points: 0,
      }),
    ).toBeUndefined()
    expect(
      validateQuizQuestion({
        ...predefined(answers),
        bettingEnabled: false,
        points: 10,
      }),
    ).toBeUndefined()
  })

  describe('betting payout multipliers', () => {
    const betting = (extra: Record<string, unknown> = {}) => ({
      questionType: QuizQuestionType.FreeText,
      questionText: 'Hvorfor?',
      bettingEnabled: true,
      ...extra,
    })

    it('accepts a question that leaves the payout at the default', () => {
      expect(validateQuizQuestion(betting())).toBeUndefined()
    })

    it('accepts a valid custom curve', () => {
      expect(
        validateQuizQuestion(
          betting({
            bettingMultiplierCorrect: 2.5,
            bettingMultiplierWrong: 0.5,
          }),
        ),
      ).toBeUndefined()
    })

    it.each([1.1, 2.3, 1.13])(
      'accepts the valid decimal multiplier %s despite floating-point rounding',
      (value) => {
        expect(
          validateQuizQuestion(betting({ bettingMultiplierCorrect: value })),
        ).toBeUndefined()
      },
    )

    it('rejects a wrong-answer payout above the correct one', () => {
      expect(
        validateQuizQuestion(
          betting({ bettingMultiplierCorrect: 1, bettingMultiplierWrong: 2 }),
        ),
      ).toContain('kan ikke være høyere')
    })

    /**
     * The default correct multiplier is 2, so an unset correct field still
     * caps what the wrong field may be.
     */
    it('compares an unset correct multiplier against its default', () => {
      expect(
        validateQuizQuestion(betting({ bettingMultiplierWrong: 3 })),
      ).toContain('kan ikke være høyere')
      expect(
        validateQuizQuestion(betting({ bettingMultiplierWrong: 1.5 })),
      ).toBeUndefined()
    })

    it('rejects more than two decimals', () => {
      expect(
        validateQuizQuestion(betting({ bettingMultiplierCorrect: 1.234 })),
      ).toContain('to desimaler')
    })

    it.each([-1, 101])('rejects an out-of-range multiplier (%s)', (value) => {
      expect(
        validateQuizQuestion(betting({ bettingMultiplierCorrect: value })),
      ).toContain('mellom 0 og 100')
    })

    it('ignores the payout entirely when betting is off', () => {
      expect(
        validateQuizQuestion(
          betting({
            bettingEnabled: false,
            bettingMultiplierCorrect: 1,
            bettingMultiplierWrong: 99,
          }),
        ),
      ).toBeUndefined()
    })
  })

  describe('map pin', () => {
    const mapPin = (overrides = {}) => ({
      questionType: QuizQuestionType.MapPin,
      questionText: 'Hvor ble bildet tatt?',
      points: 100,
      mapPin: {
        scoringMode: MapPinScoringMode.PointRadius,
        imageUrl: 'https://example.test/tempelet.png',
        mapWidth: 2000,
        mapHeight: 1125,
        target: { x: 812, y: 430 },
        fullPointsRadius: 40,
        zeroPointsRadius: 200,
        ...overrides,
      },
    })

    it('accepts a complete map question', () => {
      expect(validateQuizQuestion(mapPin())).toBeUndefined()
    })

    // The map, not the optional picture above the question text.
    it('requires a map image', () => {
      expect(validateQuizQuestion(mapPin({ imageUrl: '  ' }))).toBe(
        'Et kartspørsmål trenger et kartbilde.',
      )
    })

    it('does not require a picture above the question text', () => {
      expect(validateQuizQuestion({ ...mapPin(), image: '' })).toBeUndefined()
    })

    it.each([undefined, 0])('requires points (%s)', (points) => {
      expect(validateQuizQuestion({ ...mapPin(), points })).toContain(
        'må gi poeng',
      )
    })

    // Before the generic betting check, which would say "remove the points".
    it('rejects betting with its own message', () => {
      expect(validateQuizQuestion({ ...mapPin(), bettingEnabled: true })).toBe(
        'Et kartspørsmål kan ikke ha innsats.',
      )
    })

    it('reports a geometry problem', () => {
      expect(validateQuizQuestion(mapPin({ zeroPointsRadius: 10 }))).toContain(
        'mindre enn radius for null poeng',
      )
    })

    // Such a viewer never receives the geometry and the save omits it.
    it('skips the geometry when it was withheld', () => {
      expect(
        validateQuizQuestion(
          mapPin({ target: undefined, geometryUnavailable: true }),
        ),
      ).toBeUndefined()
    })
  })
})
