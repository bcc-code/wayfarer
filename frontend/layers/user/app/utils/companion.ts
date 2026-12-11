import type { Locale } from 'vue-i18n'

const COMPANION_BASE_URL = 'https://companion.bcc.media'

// Companion serves English unprefixed and every translation behind its own
// prefix. Only the ones listed here are published — anything else 404s, so it
// falls back to English.
const COMPANION_LOCALES: string[] = ['nb']

// 1 January 2027, midnight in Norway. January is CET (UTC+1) with no DST, so
// the fixed offset is exact.
const COMPANION_AVAILABLE_FROM = new Date('2027-01-01T00:00:00+01:00')

export function getCompanionUrl(locale: Locale): string {
  const prefix = COMPANION_LOCALES.includes(locale) ? `/${locale}` : ''

  return `${COMPANION_BASE_URL}${prefix}/read/1/`
}

export function isCompanionAvailable(now: Date): boolean {
  return now.getTime() >= COMPANION_AVAILABLE_FROM.getTime()
}
