<script setup lang="ts">
import z from 'zod'
import type { TranslationStatusFragment } from '~/api/generated'
import { normalizeLinkHref } from '../../../utils/link'

export interface ExternalLinkFormData {
  title: string
  description: string
  url: string
  imageUrl: string
}

const props = defineProps<{
  link: ExternalLinkFormData
  translationStatus?: TranslationStatusFragment[]
  submitting?: boolean
}>()

const emit = defineEmits<{
  save: [link: ExternalLinkFormData]
  cancel: []
}>()

const state = reactive<ExternalLinkFormData>({ ...props.link })

const schema = z.object({
  title: z.string().trim().nonempty({ error: 'Tittel er påkrevd' }),
  description: z.string().optional(),
  url: z
    .string()
    .trim()
    .nonempty({ error: 'URL er påkrevd' })
    .refine((value) => normalizeLinkHref(value)?.startsWith('http') ?? false, {
      error: 'Må være en nettadresse som starter med http:// eller https://',
    }),
  imageUrl: z.string().optional(),
})

// AdminFileUpload clears to null; the API reads an empty string as "clear".
const imageUrl = computed({
  get: () => state.imageUrl || null,
  set: (url: string | null) => {
    state.imageUrl = url ?? ''
  },
})

function save() {
  emit('save', {
    ...state,
    title: state.title.trim(),
    url: normalizeLinkHref(state.url) ?? state.url.trim(),
  })
}
</script>

<template>
  <UForm :state :schema class="flex flex-col gap-6" @submit.prevent="save">
    <AdminTranslatableFormField label="Tittel" :translation-status name="title">
      <UInput v-model="state.title" size="xl" required class="w-full" />
    </AdminTranslatableFormField>

    <AdminTranslatableFormField
      label="Beskrivelse"
      :translation-status
      name="description"
      hint="(valgfritt)"
    >
      <UTextarea v-model="state.description" class="w-full" autoresize />
    </AdminTranslatableFormField>

    <UFormField label="URL" name="url">
      <UInput
        v-model="state.url"
        placeholder="https://"
        required
        class="w-full"
      />
    </UFormField>

    <UFormField label="Bilde" name="imageUrl" hint="(valgfritt)">
      <AdminFileUpload v-model="imageUrl" />
    </UFormField>

    <div class="flex justify-end gap-2">
      <UButton variant="ghost" color="neutral" @click="emit('cancel')">
        Avbryt
      </UButton>
      <UButton type="submit" :loading="submitting">Lagre</UButton>
    </div>
  </UForm>
</template>
