import type { ProjectImportResponse } from '../utils/projectBundle'
import { filenameFromDisposition } from '../utils/projectBundle'

/**
 * Superadmin project export (zip download) and import (zip upload). REST,
 * not GraphQL: the bundle is a binary file with images.
 */
export function useProjectBundle() {
  const config = useRuntimeConfig()
  const { getAccessToken } = useAuth()
  const baseUrl = computed(() => config.public.apiUrl.replace(/\/graphql$/, ''))

  async function authHeaders() {
    return { Authorization: `Bearer ${await getAccessToken()}` }
  }

  /**
   * Downloads the project's bundle through the browser. `images` adds copies
   * of the image files, for archiving only: the import keeps the original
   * image URLs and never reads them.
   */
  async function exportProject(
    projectId: string,
    options: { images?: boolean } = {},
  ): Promise<void> {
    const response = await $fetch.raw<Blob>(
      `${baseUrl.value}/api/admin/projects/${encodeURIComponent(projectId)}/export`,
      {
        headers: await authHeaders(),
        responseType: 'blob',
        query: options.images ? { images: 'true' } : undefined,
      },
    )
    const blob = response._data
    if (!blob) throw new Error('Tom eksport')

    const filename = filenameFromDisposition(
      response.headers.get('content-disposition'),
      `project-${projectId}.zip`,
    )
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = filename
    link.click()
    URL.revokeObjectURL(url)
  }

  /**
   * Uploads a bundle. With dryRun everything is checked and rolled back on
   * the server, which reports what would happen.
   */
  async function importProject(
    file: File,
    dryRun: boolean,
  ): Promise<ProjectImportResponse> {
    const form = new FormData()
    form.append('file', file)
    return await $fetch<ProjectImportResponse>(
      `${baseUrl.value}/api/admin/projects/import`,
      {
        method: 'POST',
        body: form,
        query: dryRun ? { dryRun: 'true' } : undefined,
        headers: await authHeaders(),
      },
    )
  }

  return { exportProject, importProject }
}
