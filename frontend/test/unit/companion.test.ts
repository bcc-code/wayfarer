import { describe, it, expect } from 'vitest'
import {
  getCompanionUrl,
  isCompanionAvailable,
} from '../../layers/user/app/utils/companion'

describe('getCompanionUrl', () => {
  it('uses the locale prefix for a published translation', () => {
    expect(getCompanionUrl('nb')).toBe('https://companion.bcc.media/nb/read/1/')
  })

  it('serves English unprefixed', () => {
    expect(getCompanionUrl('en')).toBe('https://companion.bcc.media/read/1/')
  })

  it('falls back to English for an unpublished translation', () => {
    for (const locale of ['de', 'fr', 'zh-CN', 'tr']) {
      expect(getCompanionUrl(locale)).toBe(
        'https://companion.bcc.media/read/1/',
      )
    }
  })
})

describe('isCompanionAvailable', () => {
  it('is hidden before 1 January 2027 in Norway', () => {
    expect(isCompanionAvailable(new Date('2026-12-31T22:59:59Z'))).toBe(false)
  })

  it('is shown from midnight Norwegian time, not UTC midnight', () => {
    // 23:00 UTC on 31 December is already 00:00 on 1 January in Oslo.
    expect(isCompanionAvailable(new Date('2026-12-31T23:00:00Z'))).toBe(true)
  })

  it('stays visible afterwards', () => {
    expect(isCompanionAvailable(new Date('2027-03-14T12:00:00Z'))).toBe(true)
  })
})
