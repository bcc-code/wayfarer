import { describe, it, expect } from 'vitest'
import { resolveUiLocale } from '../../app/utils/uiLocale'

describe('resolveUiLocale', () => {
  it('maps the i18n code `nb` to the nb-NO Nuxt UI locale', () => {
    expect(resolveUiLocale('nb').code).toBe('nb-NO')
  })

  it('maps a region-tagged code declared in nuxt.config', () => {
    expect(resolveUiLocale('zh-CN').code).toBe('zh-CN')
  })

  it('resolves codes that match a Nuxt UI locale directly', () => {
    expect(resolveUiLocale('en').code).toBe('en')
    expect(resolveUiLocale('de').code).toBe('de')
    expect(resolveUiLocale('ru').code).toBe('ru')
  })

  it('falls back to the base language for an unlisted region tag', () => {
    expect(resolveUiLocale('en-GB').code).toBe('en')
  })

  it('falls back to Norwegian for unknown or missing codes', () => {
    expect(resolveUiLocale('ja').code).toBe('nb-NO')
    expect(resolveUiLocale(undefined).code).toBe('nb-NO')
    expect(resolveUiLocale('').code).toBe('nb-NO')
  })
})
