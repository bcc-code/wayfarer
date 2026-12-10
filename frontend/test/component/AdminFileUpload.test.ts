// @vitest-environment nuxt
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import AdminFileUpload from '../../layers/admin/app/components/admin/AdminFileUpload.vue'

const { authMock, fetchMock } = vi.hoisted(() => ({
  authMock: vi.fn(),
  fetchMock: vi.fn(),
}))
mockNuxtImport('useAuth', () => authMock)
// Nuxt binds `$fetch` from `globalThis` at app-init time, so `vi.stubGlobal`
// comes too late — the component keeps the real one.
mockNuxtImport('$fetch', () => fetchMock)

/**
 * A drop event as the browser delivers it. `DataTransfer` cannot be
 * constructed in the test environment, and `useDropZone` only reads `items`
 * (during the drag) and `files` (on drop).
 */
function dropEvent(files: File[]) {
  const event = new Event('drop', { bubbles: true, cancelable: true })
  Object.defineProperty(event, 'dataTransfer', {
    value: {
      items: files.map((file) => ({ kind: 'file', type: file.type })),
      files,
      dropEffect: 'none',
    },
  })
  return event
}

const image = () => new File(['x'], 'logo.png', { type: 'image/png' })

const mount = (props: Record<string, unknown> = {}) =>
  mountSuspended(AdminFileUpload, { props })

/** Lets the upload's awaits settle before assertions. */
const flush = () => new Promise((resolve) => setTimeout(resolve, 0))

describe('AdminFileUpload', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    authMock.mockReturnValue({ getAccessToken: vi.fn().mockResolvedValue('t') })
    fetchMock.mockResolvedValue({ publicUrl: 'https://cdn.test/logo.png' })
  })

  it('uploads an image dropped on the field', async () => {
    const wrapper = await mount()

    const event = dropEvent([image()])
    wrapper.element.dispatchEvent(event)
    await flush()

    expect(fetchMock).toHaveBeenCalledTimes(1)
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([
      'https://cdn.test/logo.png',
    ])
  })

  // The bug: an unhandled drop makes the browser navigate to the file,
  // replacing the admin page — and whatever was half-filled in the form.
  it('stops the browser from opening the dropped file', async () => {
    const wrapper = await mount()

    const event = dropEvent([image()])
    wrapper.element.dispatchEvent(event)
    await flush()

    expect(event.defaultPrevented).toBe(true)
  })

  it('replaces the current image when one is dropped on the preview', async () => {
    const wrapper = await mount({ modelValue: 'https://cdn.test/old.png' })
    expect(wrapper.find('img').attributes('src')).toBe(
      'https://cdn.test/old.png',
    )

    wrapper.element.dispatchEvent(dropEvent([image()]))
    await flush()

    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([
      'https://cdn.test/logo.png',
    ])
  })

  it('ignores a file type the field does not accept, without navigating', async () => {
    const wrapper = await mount()

    const event = dropEvent([
      new File(['x'], 'notes.pdf', { type: 'application/pdf' }),
    ])
    wrapper.element.dispatchEvent(event)
    await flush()

    expect(fetchMock).not.toHaveBeenCalled()
    expect(event.defaultPrevented).toBe(true)
  })

  it('takes the first file when several are dropped at once', async () => {
    const wrapper = await mount()

    wrapper.element.dispatchEvent(
      dropEvent([
        image(),
        new File(['y'], 'second.png', { type: 'image/png' }),
      ]),
    )
    await flush()

    expect(fetchMock).toHaveBeenCalledTimes(1)
    const body = fetchMock.mock.calls[0]?.[1]?.body as FormData
    expect((body.get('file') as File).name).toBe('logo.png')
  })

  it('reports an upload that fails instead of silently doing nothing', async () => {
    fetchMock.mockRejectedValue(new Error('Opplasting feilet'))
    const wrapper = await mount()

    wrapper.element.dispatchEvent(dropEvent([image()]))
    await flush()

    expect(wrapper.emitted('error')).toHaveLength(1)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  // For callers that render the file at a useful size themselves, so the
  // thumbnail would only be a second, smaller copy of the same image.
  it('can drop the thumbnail while keeping the upload controls', async () => {
    const wrapper = await mount({
      modelValue: 'https://cdn.test/old.png',
      hidePreview: true,
    })

    expect(wrapper.find('img').exists()).toBe(false)
    expect(wrapper.text()).toContain('Bytt bilde')
    expect(wrapper.text()).toContain('Fjern')
  })

  it('still replaces the file when one is dropped with no thumbnail', async () => {
    const wrapper = await mount({
      modelValue: 'https://cdn.test/old.png',
      hidePreview: true,
    })

    wrapper.element.dispatchEvent(dropEvent([image()]))
    await flush()

    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([
      'https://cdn.test/logo.png',
    ])
  })
})
