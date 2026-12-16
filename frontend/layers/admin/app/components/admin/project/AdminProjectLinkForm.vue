<script setup lang="ts">
import z from 'zod'
import type { TranslationStatusFragment } from '~/api/generated'
import { normalizeLinkHref } from '../../../utils/link'

export interface ProjectLinkFormData {
  title: string
  description: string
  url: string
  imageUrl: string
}

const props = defineProps<{
  link: ProjectLinkFormData
  translationStatus?: TranslationStatusFragment[]
  submitting?: boolean
}>()

const emit = defineEmits<{
  save: [link: ProjectLinkFormData]
  cancel: []
}>()

const state = reactive<ProjectLinkFormData>({ ...props.link })

// Only http(s) reaches the participant app: the link is rendered as an anchor,
// where a javascript: or data: href would be a script injection. The backend
// refuses those too — this is so the admin finds out before saving.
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

// AdminFileUpload clears to null; the form stores an empty string, which is
// what the API reads as "clear this image".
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
    // A bare domain is what an admin pastes; store what the app will open.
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
