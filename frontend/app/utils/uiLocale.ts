import {
  de,
  en,
  es,
  et,
  fi,
  fr,
  hu,
  it,
  nb_no,
  nl,
  pl,
  pt,
  ro,
  ru,
  tr,
  zh_cn,
} from '@nuxt/ui/locale'

type UiLocale = typeof en

/**
 * Nuxt UI locale per i18n locale code, keyed exactly as `nuxt.config.ts`
 * declares them.
 */
const UI_LOCALES: Record<string, UiLocale> = {
  nb: nb_no,
  en,
  de,
  fr,
  es,
  it,
  nl,
  et,
  fi,
  hu,
  pl,
  pt,
  ro,
  ru,
  tr,
  'zh-CN': zh_cn,
}

/**
 * Resolve an i18n locale code to its Nuxt UI locale, falling back to Norwegian
 * — the i18n `defaultLocale`, and the language the admin panel is written in.
 */
export function resolveUiLocale(code: string | undefined | null): UiLocale {
  if (!code) return nb_no
  return UI_LOCALES[code] ?? UI_LOCALES[code.split('-')[0] as string] ?? nb_no
}
