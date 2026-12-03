export function normalizeLinkHref(raw: string): string | null {
  const value = raw.trim()
  if (!value) return null

  // Same-page and same-app destinations are stored as written.
  if (value.startsWith('/') || value.startsWith('#')) return value

  const scheme = value.match(/^([a-z][a-z0-9+.-]*):/i)?.[1]?.toLowerCase()
  if (scheme) {
    return ['http', 'https', 'mailto', 'tel'].includes(scheme) ? value : null
  }

  // An `@` ahead of the first slash means a mail address, not a host.
  if (!value.split('/')[0]!.includes('@')) return `https://${value}`

  return `mailto:${value}`
}
