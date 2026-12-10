<script setup lang="ts">
import { useDropZone } from '@vueuse/core'

interface UploadResponse {
  id: string
  filename: string
  storedFilename: string
  fileSize: number
  mimeType: string
  publicUrl: string
  uploadedBy: string
  createdAt: string
}

const props = withDefaults(
  defineProps<{
    accept?: string
    label?: string
    description?: string
    maxSize?: number
    /** For callers that already show the file at a useful size themselves. */
    hidePreview?: boolean
  }>(),
  {
    accept: 'image/*',
    label: 'Last opp bilde',
    description: 'Slipp et bilde her eller klikk for å laste opp',
    maxSize: 30 * 1024 * 1024, // 30MB
  },
)

const modelValue = defineModel<string | null>()

const emit = defineEmits<{
  uploaded: [response: UploadResponse]
  error: [error: Error]
}>()

const toast = useToast()
const config = useRuntimeConfig()
const { getAccessToken } = useAuth()

// Derive base URL from apiUrl (remove /graphql)
const baseUrl = computed(() => {
  const apiUrl = config.public.apiUrl
  return apiUrl.replace(/\/graphql$/, '')
})

const uploading = ref(false)
const selectedFile = ref<File | null>(null)

watch(selectedFile, async (file) => {
  if (!file) return
  await handleUpload(file)
  selectedFile.value = null
})

/**
 * `accept` as `useDropZone` matches it: substrings of the dragged item's MIME
 * type. `image/*` becomes `image/`, extensions are dropped (a drag only
 * exposes types, not filenames), and a wildcard accept means "no filter".
 */
const acceptedTypes = computed(() => {
  const types = props.accept
    .split(',')
    .map((type) => type.trim())
    .filter((type) => type && !type.startsWith('.'))
    .map((type) => (type.endsWith('/*') ? type.slice(0, -1) : type))

  return types.some((type) => type === '*' || type === '*/*') ? [] : types
})

const dropzone = useTemplateRef<HTMLElement>('dropzone')

const { isOverDropZone } = useDropZone(dropzone, {
  dataTypes: acceptedTypes,
  // Without this, a file the filter rejects falls through to the browser.
  preventDefaultForUnhandled: true,
  onDrop: (files) => {
    const file = files?.[0]
    if (!file || uploading.value) return
    handleUpload(file)
  },
})

const isDropping = computed(() => isOverDropZone.value && !uploading.value)

const maxSizeLabel = computed(
  () => `${Math.round(props.maxSize / 1024 / 1024)} MB`,
)

async function handleUpload(file: File) {
  if (file.size > props.maxSize) {
    const error = new Error(`File size exceeds ${maxSizeLabel.value} limit`)
    emit('error', error)
    toast.add({
      title: 'Filen er for stor',
      description: `Maks filstørrelse er ${maxSizeLabel.value}`,
      color: 'error',
    })
    return
  }

  uploading.value = true

  try {
    const token = await getAccessToken()
    if (!token) {
      throw new Error('Ikke autentisert')
    }

    const formData = new FormData()
    formData.append('file', file)

    const response = await $fetch<UploadResponse>(
      `${baseUrl.value}/api/upload`,
      {
        method: 'POST',
        body: formData,
        headers: {
          Authorization: `Bearer ${token}`,
        },
      },
    )

    modelValue.value = response.publicUrl
    emit('uploaded', response)
    toast.add({
      title: 'Opplastning fullført',
      description: 'Filen ble lastet opp',
      color: 'success',
    })
  } catch (err) {
    const error = err instanceof Error ? err : new Error('Opplasting feilet')
    emit('error', error)
    toast.add({
      title: 'Opplasting feilet',
      description: error.message,
      color: 'error',
    })
  } finally {
    uploading.value = false
  }
}

function clear() {
  modelValue.value = null
}
</script>

<template>
  <div ref="dropzone">
    <UFileUpload v-model="selectedFile" :accept="accept" :disabled="uploading">
      <template #default="{ open }">
        <div
          v-if="modelValue"
          class="flex flex-col gap-2 rounded-lg border p-2 transition-colors"
          :class="isDropping ? 'border-primary bg-primary/5' : 'border-default'"
        >
          <div
            v-if="!hidePreview"
            class="relative flex items-center justify-center overflow-hidden rounded-md bg-elevated"
          >
            <img
              :src="modelValue"
              :alt="label"
              class="max-h-48 w-auto object-contain"
            />

            <div
              v-if="isDropping || uploading"
              class="absolute inset-0 flex items-center justify-center gap-2 bg-default/80 text-sm font-medium"
            >
              <UIcon
                v-if="uploading"
                name="i-lucide-loader-2"
                class="size-4 animate-spin"
              />
              {{ uploading ? 'Laster opp...' : 'Slipp for å erstatte bildet' }}
            </div>
          </div>

          <div
            v-else-if="isDropping || uploading"
            class="text-muted flex items-center gap-2 px-1 text-sm font-medium"
          >
            <UIcon
              v-if="uploading"
              name="i-lucide-loader-2"
              class="size-4 animate-spin"
            />
            {{ uploading ? 'Laster opp...' : 'Slipp for å erstatte bildet' }}
          </div>

          <div class="flex items-center gap-1">
            <UButton
              icon="i-lucide-image-up"
              size="xs"
              color="neutral"
              variant="ghost"
              label="Bytt bilde"
              :disabled="uploading"
              @click="() => open()"
            />
            <UButton
              icon="i-lucide-trash-2"
              size="xs"
              color="neutral"
              variant="ghost"
              label="Fjern"
              :disabled="uploading"
              @click="clear"
            />
          </div>
        </div>

        <div
          v-else
          class="flex cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed p-6 transition-colors"
          :class="
            isDropping
              ? 'border-primary bg-primary/5'
              : 'border-accented hover:border-primary/60 hover:bg-elevated/50'
          "
          @click="() => open()"
        >
          <UIcon
            v-if="uploading"
            name="i-lucide-loader-2"
            class="size-8 animate-spin text-dimmed"
          />
          <UIcon v-else name="i-lucide-image-up" class="size-8 text-dimmed" />
          <div class="text-center">
            <p class="text-sm font-medium text-default">
              {{ uploading ? 'Laster opp...' : label }}
            </p>
            <p class="text-xs text-muted">
              {{ description }}
            </p>
            <p class="mt-1 text-xs text-dimmed">Maks {{ maxSizeLabel }}</p>
          </div>
        </div>
      </template>
    </UFileUpload>
  </div>
</template>
