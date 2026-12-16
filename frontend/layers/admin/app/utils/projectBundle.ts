// Types and helpers for the superadmin project export/import
// (GET /api/admin/projects/:id/export, POST /api/admin/projects/import).
// See notes/project-export-import.md.

export interface ProjectBundleManifest {
  formatVersion: number
  schemaVersion: number
  projectId: string
  projectName: string
  exportedAt: string
  sourceUrl?: string
  images: { url: string }[]
  counts: Record<string, number>
  warnings?: string[]
}

export interface ProjectImportResult {
  projectId: string
  projectName: string
  dryRun: boolean
  replacedProject: boolean
  counts: Record<string, number>
  images: number
  reusedExternalContent: number
  warnings: string[]
}

export interface ProjectImportResponse {
  result: ProjectImportResult
  manifest: ProjectBundleManifest
}

/** Norwegian labels for the bundle's tables; unknown tables show their name. */
const TABLE_LABELS: Record<string, string> = {
  projects: 'Prosjekt',
  events: 'Arrangement',
  challenges: 'Utfordringer',
  quizzes: 'Quizer',
  quiz_questions: 'Quizspørsmål',
  quiz_predefined_answers: 'Svaralternativer',
  achievements: 'Utmerkelser',
  leaderboard_configs: 'Ledertavler',
  webhooks: 'Webhooks',
  consents: 'Samtykker',
  external_content: 'Eksternt innhold',
}

/**
 * The rows worth showing in a summary: labelled tables first, in label order,
 * then translations and link tables folded into one "other" count.
 */
export function summarizeCounts(
  counts: Record<string, number>,
): { label: string; count: number }[] {
  const rows: { label: string; count: number }[] = []
  let other = 0
  for (const [table, label] of Object.entries(TABLE_LABELS)) {
    if (table in counts) rows.push({ label, count: counts[table] ?? 0 })
  }
  for (const [table, count] of Object.entries(counts)) {
    if (!(table in TABLE_LABELS)) other += count
  }
  if (other > 0)
    rows.push({ label: 'Oversettelser og koblinger', count: other })
  return rows
}

/** The filename from a Content-Disposition header, or a fallback. */
export function filenameFromDisposition(
  header: string | null | undefined,
  fallback: string,
): string {
  const match = header?.match(/filename\*?=(?:UTF-8'')?"?([^";]+)"?/i)
  return match?.[1] ? decodeURIComponent(match[1]) : fallback
}

/** The error text from a failed request to the bundle endpoints. */
export function bundleErrorMessage(error: unknown): string {
  const data = (error as { data?: { error?: string; code?: string } })?.data
  if (data?.code === 'PRODUCTION') {
    return 'Import er slått av i produksjon. Importer i staging eller lokalt.'
  }
  if (data?.error) return data.error
  if (error instanceof Error) return error.message
  return 'Ukjent feil'
}
