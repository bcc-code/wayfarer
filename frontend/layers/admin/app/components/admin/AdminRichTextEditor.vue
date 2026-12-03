<script setup lang="ts">
import type { EditorToolbarItem } from '@nuxt/ui'

withDefaults(
  defineProps<{
    /** What the field stores: a challenge description is HTML, a project's
     *  rules and info message are markdown. */
    contentType?: 'markdown' | 'html'
  }>(),
  { contentType: 'markdown' },
)

const modelValue = defineModel<string>({ default: '' })

const toolbarItems: EditorToolbarItem[][] = [
  [
    {
      kind: 'mark',
      mark: 'bold',
      icon: 'i-lucide-bold',
      tooltip: { text: 'Fet' },
    },
    {
      kind: 'mark',
      mark: 'italic',
      icon: 'i-lucide-italic',
      tooltip: { text: 'Kursiv' },
    },
    {
      kind: 'mark',
      mark: 'strike',
      icon: 'i-lucide-strikethrough',
      tooltip: { text: 'Gjennomstreking' },
    },
  ],
  [
    {
      kind: 'heading',
      level: 2,
      icon: 'i-lucide-heading-2',
      tooltip: { text: 'Overskrift 2' },
    },
    {
      kind: 'heading',
      level: 3,
      icon: 'i-lucide-heading-3',
      tooltip: { text: 'Overskrift 3' },
    },
  ],
  [
    {
      kind: 'bulletList',
      icon: 'i-lucide-list',
      tooltip: { text: 'Punktliste' },
    },
    {
      kind: 'orderedList',
      icon: 'i-lucide-list-ordered',
      tooltip: { text: 'Nummerert liste' },
    },
  ],
]

type LinkChain = {
  focus: () => LinkChain
  extendMarkRange: (name: string) => LinkChain
  setLink: (attributes: { href: string }) => LinkChain
  unsetLink: () => LinkChain
  run: () => boolean
}

type LinkEditor = {
  isEditable: boolean
  isActive: (name: string) => boolean
  state: { selection: { empty: boolean } }
  getAttributes: (name: string) => Record<string, unknown>
  chain: () => LinkChain
}

const open = ref(false)
const href = ref('')
const invalid = ref(false)

function canLink(editor: LinkEditor): boolean {
  return (
    editor.isEditable &&
    (!editor.state.selection.empty || editor.isActive('link'))
  )
}

function onOpen(editor: LinkEditor, isOpen: boolean) {
  if (!isOpen) return

  const current = editor.getAttributes('link').href
  href.value = typeof current === 'string' ? current : ''
  invalid.value = false
}

function apply(editor: LinkEditor) {
  const normalized = normalizeLinkHref(href.value)
  if (!normalized) {
    invalid.value = true
    return
  }

  // `extendMarkRange` so that editing an existing link from a bare cursor
  // rewrites the whole link rather than splitting it in two.
  editor
    .chain()
    .focus()
    .extendMarkRange('link')
    .setLink({ href: normalized })
    .run()
  open.value = false
}

function remove(editor: LinkEditor) {
  editor.chain().focus().extendMarkRange('link').unsetLink().run()
  open.value = false
}
</script>

<template>
  <UEditor
    v-model="modelValue"
    :content-type="contentType"
    :image="false"
    :mention="false"
    class="border-accented overflow-hidden rounded-md border"
    :ui="{ base: 'min-h-[150px] p-3 sm:px-3 *:my-2' }"
  >
    <template #default="{ editor }">
      <div
        class="bg-elevated border-accented flex items-stretch gap-1.5 border-b p-1"
      >
        <UEditorToolbar :editor="editor" :items="toolbarItems" size="xs" />
        <div class="bg-border w-px self-stretch" />
        <UPopover
          v-model:open="open"
          @update:open="onOpen(editor as LinkEditor, $event)"
        >
          <UButton
            icon="i-lucide-link"
            size="xs"
            :color="editor.isActive('link') ? 'primary' : 'neutral'"
            :variant="editor.isActive('link') ? 'soft' : 'ghost'"
            :disabled="!canLink(editor as LinkEditor)"
            title="Lenke"
            aria-label="Lenke"
          />
          <template #content>
            <form
              class="flex w-72 flex-col gap-2 p-2"
              @submit.prevent="apply(editor as LinkEditor)"
            >
              <UFormField
                label="Lenke"
                :error="invalid ? 'Ugyldig lenke' : undefined"
              >
                <UInput
                  v-model="href"
                  autofocus
                  size="sm"
                  placeholder="bcc.no eller post@bcc.no"
                  class="w-full"
                  @update:model-value="invalid = false"
                />
              </UFormField>
              <div class="flex justify-end gap-1">
                <UButton
                  v-if="editor.isActive('link')"
                  color="error"
                  variant="ghost"
                  size="xs"
                  label="Fjern"
                  @click="remove(editor as LinkEditor)"
                />
                <UButton type="submit" size="xs" label="Lagre" />
              </div>
            </form>
          </template>
        </UPopover>
      </div>
    </template>
  </UEditor>
</template>
