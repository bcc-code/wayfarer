// @vitest-environment nuxt
import { describe, it, expect } from 'vitest'
import { mountSuspended } from '@nuxt/test-utils/runtime'
import AdminRichTextEditor from '../../layers/admin/app/components/admin/AdminRichTextEditor.vue'

// UPopover teleports its content and only renders it while open, so the link
// form is unreachable through the real one.
const UPopover = {
  name: 'UPopover',
  template: '<div><slot /><slot name="content" /></div>',
  emits: ['update:open'],
}

const mount = (modelValue = '', contentType: 'markdown' | 'html' = 'html') =>
  mountSuspended(AdminRichTextEditor, {
    props: { modelValue, contentType },
    global: { stubs: { UPopover } },
  })

type Wrapper = Awaited<ReturnType<typeof mount>>

const linkButton = (wrapper: Wrapper) =>
  wrapper.findAll('button').find((b) => b.attributes('aria-label') === 'Lenke')!

/** Select the whole document, the way an editor does before marking a link. */
function selectAll(wrapper: Wrapper) {
  const editor = wrapper.findComponent({ name: 'UEditor' }).vm.editor
  editor.commands.selectAll()
  return editor
}

describe('AdminRichTextEditor', () => {
  it('offers a link control alongside the other marks', async () => {
    const wrapper = await mount('<p>Les mer</p>')

    expect(linkButton(wrapper).exists()).toBe(true)
  })

  it('has nothing to link with no selection and no link under the cursor', async () => {
    const wrapper = await mount('<p>Les mer</p>')

    expect(linkButton(wrapper).attributes('disabled')).toBeDefined()
  })

  it('links the selection, filling in the scheme', async () => {
    const wrapper = await mount('<p>Les mer</p>')
    const editor = selectAll(wrapper)
    await wrapper.vm.$nextTick()

    await wrapper.find('input').setValue('bcc.no/kurs')
    await wrapper.find('form').trigger('submit')

    expect(editor.getHTML()).toContain('href="https://bcc.no/kurs"')
  })

  it('refuses a destination that could execute something', async () => {
    const wrapper = await mount('<p>Les mer</p>')
    const editor = selectAll(wrapper)
    await wrapper.vm.$nextTick()

    await wrapper.find('input').setValue('javascript:alert(1)')
    await wrapper.find('form').trigger('submit')

    expect(editor.getHTML()).not.toContain('<a')
    expect(wrapper.text()).toContain('Ugyldig lenke')
  })

  it('survives the markdown round trip the project fields store', async () => {
    const wrapper = await mount('Les mer', 'markdown')
    const editor = selectAll(wrapper)
    await wrapper.vm.$nextTick()

    await wrapper.find('input').setValue('https://bcc.no')
    await wrapper.find('form').trigger('submit')

    expect(editor.getMarkdown()).toContain('[Les mer](https://bcc.no)')
  })
})
