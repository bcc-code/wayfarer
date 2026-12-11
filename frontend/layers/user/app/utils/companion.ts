import type { Locale } from 'vue-i18n'

const COMPANION_BASE_URL = 'https://companion.bcc.media'

// Companion serves English unprefixed and every translation behind its own
// prefix. Only the ones listed here are published — anything else 404s, so it
// falls back to English.
const COMPANION_LOCALES: string[] = ['nb']

export function getCompanionUrl(locale: Locale): string {
  const prefix = COMPANION_LOCALES.includes(locale) ? `/${locale}` : ''

  return `${COMPANION_BASE_URL}${prefix}/read/1/`
}
