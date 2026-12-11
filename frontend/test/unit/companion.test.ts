import { describe, it, expect } from 'vitest'
import { getCompanionUrl } from '../../layers/user/app/utils/companion'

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
