import { describe, it, expect } from 'vitest'
import {
  bundleErrorMessage,
  filenameFromDisposition,
  summarizeCounts,
} from '../../layers/admin/app/utils/projectBundle'

describe('filenameFromDisposition', () => {
  it('reads a quoted filename', () => {
    expect(
      filenameFromDisposition(
        'attachment; filename="project-camp-20261201-1000.zip"',
        'fallback.zip',
      ),
    ).toBe('project-camp-20261201-1000.zip')
  })

  it('reads an RFC 5987 filename', () => {
    expect(
      filenameFromDisposition(
        "attachment; filename*=UTF-8''sommer%20camp.zip",
        'x',
      ),
    ).toBe('sommer camp.zip')
  })

  it('falls back without a header', () => {
    expect(filenameFromDisposition(null, 'fallback.zip')).toBe('fallback.zip')
    expect(filenameFromDisposition('attachment', 'fallback.zip')).toBe(
      'fallback.zip',
    )
  })
})

describe('summarizeCounts', () => {
  it('labels known tables and folds the rest into one row', () => {
    expect(
      summarizeCounts({
        achievements: 4,
        projects: 1,
        quiz_translations: 3,
        project_translations: 2,
        quizzes: 0,
      }),
    ).toEqual([
      { label: 'Prosjekt', count: 1 },
      { label: 'Quizer', count: 0 },
      { label: 'Utmerkelser', count: 4 },
      { label: 'Oversettelser og koblinger', count: 5 },
    ])
  })

  it('omits the other row when there is nothing else', () => {
    expect(summarizeCounts({ projects: 1 })).toEqual([
      { label: 'Prosjekt', count: 1 },
    ])
  })
})

describe('bundleErrorMessage', () => {
  it('explains the production refusal', () => {
    expect(
      bundleErrorMessage({
        data: { error: 'project import is disabled', code: 'PRODUCTION' },
      }),
    ).toContain('produksjon')
  })

  it('uses the server message', () => {
    expect(
      bundleErrorMessage({ data: { error: 'schema version mismatch' } }),
    ).toBe('schema version mismatch')
  })

  it('falls back to the error message', () => {
    expect(bundleErrorMessage(new Error('offline'))).toBe('offline')
    expect(bundleErrorMessage(42)).toBe('Ukjent feil')
  })
})
