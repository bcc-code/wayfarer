// @vitest-environment nuxt
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import UFileUpload from '@nuxt/ui/components/FileUpload.vue'
import ProjectImportPage from '../../layers/admin/app/pages/admin/maintenance/project-import.vue'

const { importProject, confirm } = vi.hoisted(() => ({
  importProject: vi.fn(),
  confirm: vi.fn(),
}))
mockNuxtImport('useProjectBundle', () => () => ({
  importProject,
  exportProject: vi.fn(),
}))
mockNuxtImport('useConfirm', () => () => ({ confirm }))

const response = (dryRun: boolean, replacedProject = true) => ({
  result: {
    projectId: 'PR01ARZ3NDEKTSV4RRFFQ69G5FAV',
    projectName: 'Sommercamp',
    dryRun,
    replacedProject,
    counts: { projects: 1, quizzes: 2, quiz_translations: 3 },
    images: 0,
    reusedExternalContent: 0,
    warnings: ['1 webhook(s) imported inactive and without secret'],
  },
  manifest: {
    formatVersion: 1,
    schemaVersion: 123,
    projectId: 'PR01ARZ3NDEKTSV4RRFFQ69G5FAV',
    projectName: 'Sommercamp',
    exportedAt: '2026-12-01T12:00:00Z',
    images: [{ url: 'https://cdn/a.png' }],
    counts: {},
  },
})

const flush = () => new Promise((resolve) => setTimeout(resolve, 0))
const zip = () => new File(['PK'], 'bundle.zip', { type: 'application/zip' })

async function chooseFile(wrapper: Awaited<ReturnType<typeof mountSuspended>>) {
  const upload = wrapper.findComponent(UFileUpload)
  upload.vm.$emit('update:modelValue', zip())
  await flush()
  await flush()
}

describe('project import page', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    // UFileUpload previews the chosen file through an object URL, which the
    // test environment cannot make from its own File.
    URL.createObjectURL = vi.fn(() => 'blob:test')
    URL.revokeObjectURL = vi.fn()
  })

  it('checks the file with a dry run and shows what will be replaced', async () => {
    importProject.mockResolvedValue(response(true))
    const wrapper = await mountSuspended(ProjectImportPage)

    await chooseFile(wrapper)

    expect(importProject).toHaveBeenCalledTimes(1)
    expect(importProject.mock.calls[0]?.[1]).toBe(true)
    const text = wrapper.text()
    expect(text).toContain('Sommercamp')
    expect(text).toContain('Erstatter eksisterende prosjekt')
    expect(text).toContain('webhook(s) imported inactive')
  })

  it('imports only after confirmation', async () => {
    importProject
      .mockResolvedValueOnce(response(true))
      .mockResolvedValueOnce(response(false))
    const wrapper = await mountSuspended(ProjectImportPage)
    await chooseFile(wrapper)

    confirm.mockResolvedValueOnce(false)
    const button = () =>
      wrapper.findAll('button').find((b) => b.text() === 'Slett og importer')
    await button()!.trigger('click')
    await flush()
    expect(importProject).toHaveBeenCalledTimes(1)

    confirm.mockResolvedValueOnce(true)
    await button()!.trigger('click')
    await flush()
    await flush()
    expect(importProject).toHaveBeenCalledTimes(2)
    expect(importProject.mock.calls[1]?.[1]).toBe(false)
    expect(wrapper.text()).toContain('Importert')
  })

  it('shows the production refusal', async () => {
    importProject.mockRejectedValue({
      data: {
        error: 'project import is disabled in production',
        code: 'PRODUCTION',
      },
    })
    const wrapper = await mountSuspended(ProjectImportPage)
    await chooseFile(wrapper)

    expect(wrapper.text()).toContain('Import er slått av i produksjon')
    expect(wrapper.text()).not.toContain('Slett og importer')
  })
})
