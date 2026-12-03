import { describe, it, expect } from 'vitest'
import { normalizeLinkHref } from '../../layers/admin/app/utils/link'

describe('normalizeLinkHref', () => {
  it('rejects a destination that is only whitespace', () => {
    expect(normalizeLinkHref('')).toBe(null)
    expect(normalizeLinkHref('   ')).toBe(null)
  })

  it('keeps a destination that already carries an allowed scheme', () => {
    expect(normalizeLinkHref('https://bcc.no/kurs')).toBe('https://bcc.no/kurs')
    expect(normalizeLinkHref('http://bcc.no')).toBe('http://bcc.no')
    expect(normalizeLinkHref('mailto:post@bcc.no')).toBe('mailto:post@bcc.no')
    expect(normalizeLinkHref('tel:+4712345678')).toBe('tel:+4712345678')
  })

  it('is case-insensitive about the scheme', () => {
    expect(normalizeLinkHref('HTTPS://bcc.no')).toBe('HTTPS://bcc.no')
  })

  // Tiptap would refuse these silently; rejecting here lets the form say so.
  it('rejects a scheme that could execute something', () => {
    expect(normalizeLinkHref('javascript:alert(1)')).toBe(null)
    expect(normalizeLinkHref('data:text/html,<script>')).toBe(null)
    expect(normalizeLinkHref('  JavaScript:alert(1)')).toBe(null)
  })

  it('assumes https for a bare host', () => {
    expect(normalizeLinkHref('bcc.no')).toBe('https://bcc.no')
    expect(normalizeLinkHref('bcc.no/kurs?id=2')).toBe(
      'https://bcc.no/kurs?id=2',
    )
    expect(normalizeLinkHref('  bcc.no  ')).toBe('https://bcc.no')
  })

  it('assumes mailto for a bare mail address', () => {
    expect(normalizeLinkHref('post@bcc.no')).toBe('mailto:post@bcc.no')
  })

  // An `@` in the path is a path, not a mailbox.
  it('does not read an @ after the host as a mail address', () => {
    expect(normalizeLinkHref('bcc.no/@sigve')).toBe('https://bcc.no/@sigve')
  })

  it('keeps an in-app path or anchor as written', () => {
    expect(normalizeLinkHref('/challenges')).toBe('/challenges')
    expect(normalizeLinkHref('#regler')).toBe('#regler')
  })
})
