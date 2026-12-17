// @vitest-environment nuxt
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import { ref } from 'vue'
import { VueDraggable } from 'vue-draggable-plus'
import LinksPage from '../../layers/admin/app/pages/admin/projects/[projectId]/links/index.vue'
import AdminExternalLinkForm from '../../layers/admin/app/components/admin/project/AdminExternalLinkForm.vue'

const { createLink, updateLink, deleteLink, reorderLinks, confirm, refetch } =
  vi.hoisted(() => ({
    createLink: vi.fn().mockResolvedValue({}),
    updateLink: vi.fn().mockResolvedValue({}),
    deleteLink: vi.fn().mockResolvedValue({}),
    reorderLinks: vi.fn().mockResolvedValue({}),
    confirm: vi.fn().mockResolvedValue(true),
    refetch: vi.fn(),
  }))

const permissions = vi.hoisted(() => ({ canEdit: true }))

const links = [
  {
    id: 'EL1',
    title: 'Hebrews Companion',
    description: 'Les med oss',
    url: 'https://companion.bcc.media/read/1/',
    sortOrder: 0,
    image: { url: 'https://cdn.example.com/hebrews.png' },
    translationStatus: [],
  },
  {
    id: 'EL2',
    title: 'Sangbok',
    description: null,
    url: 'https://songs.bcc.no',
    sortOrder: 1,
    image: null,
    translationStatus: [],
  },
]

mockNuxtImport('useRoute', () => () => ({ params: { projectId: 'PR1' } }))
mockNuxtImport('usePermissions', () => () => ({
  canEditProject: () => permissions.canEdit,
}))
mockNuxtImport('useAuthReady', () => () => ({ isAuthReady: ref(true) }))
mockNuxtImport('useAdminExternalLinksQuery', () => () => ({
  data: ref({ project: { id: 'PR1', externalLinks: links } }),
  error: ref(null),
  fetching: ref(false),
  executeQuery: refetch,
}))
mockNuxtImport('useCreateExternalLinkMutation', () => () => ({
  executeMutation: createLink,
}))
mockNuxtImport('useUpdateExternalLinkMutation', () => () => ({
  executeMutation: updateLink,
}))
mockNuxtImport('useDeleteExternalLinkMutation', () => () => ({
  executeMutation: deleteLink,
}))
mockNuxtImport('useReorderExternalLinksMutation', () => () => ({
  executeMutation: reorderLinks,
}))
mockNuxtImport('useToast', () => () => ({ add: vi.fn() }))
mockNuxtImport('useConfirm', () => () => ({ confirm }))

describe('admin external links page', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    confirm.mockResolvedValue(true)
    permissions.canEdit = true
  })

  it('shows no edit controls to a view-only admin', async () => {
    permissions.canEdit = false
    const wrapper = await mountSuspended(LinksPage)

    expect(wrapper.text()).toContain('Hebrews Companion')
    expect(wrapper.text()).not.toContain('Rediger')
    expect(wrapper.text()).not.toContain('Ny lenke')
    expect(wrapper.find('.drag-handle').exists()).toBe(false)
    expect(wrapper.findComponent(VueDraggable).props('disabled')).toBe(true)

    await wrapper.findComponent(VueDraggable).vm.$emit('end')
    expect(reorderLinks).not.toHaveBeenCalled()
  })

  it('lists the external links', async () => {
    const wrapper = await mountSuspended(LinksPage)
    expect(wrapper.text()).toContain('Hebrews Companion')
    expect(wrapper.text()).toContain('Sangbok')
    // A link without a description falls back to its URL.
    expect(wrapper.text()).toContain('https://songs.bcc.no')
  })

  it('sends the new order as a single bulk mutation', async () => {
    const wrapper = await mountSuspended(LinksPage)
    const draggable = wrapper.findComponent(VueDraggable)

    await draggable.vm.$emit('update:modelValue', [...links].reverse())
    await draggable.vm.$emit('end')

    expect(reorderLinks).toHaveBeenCalledWith({
      projectId: 'PR1',
      linkIds: ['EL2', 'EL1'],
    })
  })

  it('restores the server order when a reorder fails', async () => {
    reorderLinks.mockResolvedValueOnce({ error: { message: 'nope' } })
    const wrapper = await mountSuspended(LinksPage)
    const draggable = wrapper.findComponent(VueDraggable)

    await draggable.vm.$emit('update:modelValue', [...links].reverse())
    await draggable.vm.$emit('end')

    expect(refetch).toHaveBeenCalledWith({ requestPolicy: 'network-only' })
  })

  it('deletes a link once the confirmation is accepted', async () => {
    const wrapper = await mountSuspended(LinksPage)

    const deleteButton = wrapper
      .findAll('button')
      .find((b) => b.attributes('aria-label') === 'Slett lenke')
    expect(deleteButton).toBeDefined()
    await deleteButton!.trigger('click')
    await new Promise((resolve) => setTimeout(resolve))

    expect(confirm).toHaveBeenCalled()
    expect(deleteLink).toHaveBeenCalledWith({ id: 'EL1' })
  })

  it('leaves the link alone when the confirmation is declined', async () => {
    confirm.mockResolvedValueOnce(false)
    const wrapper = await mountSuspended(LinksPage)

    const deleteButton = wrapper
      .findAll('button')
      .find((b) => b.attributes('aria-label') === 'Slett lenke')
    await deleteButton!.trigger('click')
    await new Promise((resolve) => setTimeout(resolve))

    expect(deleteLink).not.toHaveBeenCalled()
  })
})

describe('admin external link form', () => {
  const blank = { title: '', description: '', url: '', imageUrl: '' }

  it('normalises a bare domain to https before saving', async () => {
    const wrapper = await mountSuspended(AdminExternalLinkForm, {
      props: { link: { ...blank, title: 'Sangbok', url: 'songs.bcc.no' } },
    })

    await wrapper.find('form').trigger('submit')
    await new Promise((resolve) => setTimeout(resolve))

    const saved = wrapper.emitted('save')
    expect(saved).toBeTruthy()
    expect(saved![0]![0]).toMatchObject({
      title: 'Sangbok',
      url: 'https://songs.bcc.no',
    })
  })

  it('refuses a javascript: url', async () => {
    const wrapper = await mountSuspended(AdminExternalLinkForm, {
      props: {
        link: { ...blank, title: 'Bad', url: 'javascript:alert(1)' },
      },
    })

    await wrapper.find('form').trigger('submit')
    await new Promise((resolve) => setTimeout(resolve))

    expect(wrapper.emitted('save')).toBeFalsy()
  })

  it('refuses a blank title', async () => {
    const wrapper = await mountSuspended(AdminExternalLinkForm, {
      props: { link: { ...blank, title: '  ', url: 'https://example.com' } },
    })

    await wrapper.find('form').trigger('submit')
    await new Promise((resolve) => setTimeout(resolve))

    expect(wrapper.emitted('save')).toBeFalsy()
  })
})
