<script setup lang="ts">
import { VueDraggable } from 'vue-draggable-plus'
import type { ProjectLinkFormData } from '../../../../../components/admin/project/AdminProjectLinkForm.vue'

definePageMeta({
  permission: 'projects:view',
  layout: 'admin',
})

const route = useRoute('admin-projects-projectId-links')
const { canEditProject } = usePermissions()
const canEdit = computed(() => canEditProject(route.params.projectId))

gql(`
  query AdminProjectLinks($projectId: ID!) {
    project(id: $projectId) {
      id
      links {
        id
        title
        description
        url
        sortOrder
        image {
          ...ImageFields
        }
        translationStatus {
          ...TranslationStatus
        }
      }
    }
  }
`)

const { isAuthReady } = useAuthReady()
const {
  data,
  error,
  fetching,
  executeQuery: refetch,
} = useAdminProjectLinksQuery({
  variables: computed(() => ({ projectId: route.params.projectId })),
  pause: computed(() => !isAuthReady.value),
})

// Drag-to-reorder needs a local copy it can mutate; the query result is the
// source of truth it resets to when a reorder fails.
type ProjectLinkNode = AdminProjectLinksQuery['project']['links'][number]
const links = ref<ProjectLinkNode[]>([])

watch(
  () => data.value?.project.links,
  (value) => {
    if (value) links.value = [...value]
  },
  { immediate: true },
)

const toast = useToast()
const { confirm } = useConfirm()

function refresh() {
  // Must be *this* query's executeQuery — urql holds a document cache only, so
  // nothing updates the list on its own after a mutation.
  refetch({ requestPolicy: 'network-only' })
}

function reportError(title: string, message: string) {
  toast.add({ title, description: message, color: 'error' })
}

/* ---------------------------------------------------------------- editing */

const editing = ref<ProjectLinkNode | null>(null)
const isAdding = ref(false)
const submitting = ref(false)

const isModalOpen = computed(() => isAdding.value || !!editing.value)

const blankLink: ProjectLinkFormData = {
  title: '',
  description: '',
  url: '',
  imageUrl: '',
}

const editingData = computed<ProjectLinkFormData>(() =>
  editing.value
    ? {
        title: editing.value.title,
        description: editing.value.description ?? '',
        url: editing.value.url,
        imageUrl: editing.value.image?.url ?? '',
      }
    : blankLink,
)

function addLink() {
  editing.value = null
  isAdding.value = true
}

function editLink(link: ProjectLinkNode) {
  isAdding.value = false
  editing.value = link
}

function closeModal() {
  isAdding.value = false
  editing.value = null
}

const { executeMutation: createLink } = useCreateProjectLinkMutation()
const { executeMutation: updateLink } = useUpdateProjectLinkMutation()
const { executeMutation: deleteLink } = useDeleteProjectLinkMutation()
const { executeMutation: reorderLinks } = useReorderProjectLinksMutation()

async function saveLink(form: ProjectLinkFormData) {
  submitting.value = true

  const result = editing.value
    ? await updateLink({
        id: editing.value.id,
        // Every field is sent: an empty description or image is how the API is
        // told to clear it, and an omitted one would mean "keep".
        input: {
          title: form.title,
          description: form.description,
          url: form.url,
          imageUrl: form.imageUrl,
        },
      })
    : await createLink({
        input: {
          projectId: route.params.projectId,
          title: form.title,
          description: form.description || null,
          url: form.url,
          imageUrl: form.imageUrl || null,
        },
      })

  submitting.value = false

  if (result.error) {
    reportError('Kunne ikke lagre lenken', result.error.message)
    return
  }

  closeModal()
  refresh()
  toast.add({ title: 'Lenke lagret', color: 'success' })
}

async function removeLink(link: ProjectLinkNode) {
  const confirmed = await confirm({
    title: `Slette "${link.title}"?`,
    description: 'Denne handlingen kan ikke angres.',
    icon: 'lucide:triangle-alert',
  })
  if (!confirmed) return

  const result = await deleteLink({ id: link.id })
  if (result.error) {
    reportError('Kunne ikke slette lenken', result.error.message)
    return
  }

  refresh()
  toast.add({ title: 'Lenke slettet', color: 'success' })
}

/* -------------------------------------------------------------- reordering */

const isReordering = ref(false)

async function handleReorder() {
  if (isReordering.value) return
  isReordering.value = true

  const result = await reorderLinks({
    projectId: route.params.projectId,
    linkIds: links.value.map((link) => link.id),
  })

  isReordering.value = false

  if (result.error) {
    reportError('Kunne ikke endre rekkefølge', result.error.message)
    refresh()
    return
  }

  toast.add({ title: 'Rekkefølge lagret', color: 'success' })
}
</script>

<template>
  <div>
    <div class="mb-4 flex items-center justify-between gap-4">
      <h2 class="text-xl">Lenker</h2>
      <UButton v-if="canEdit" icon="lucide:plus" @click="addLink">
        Ny lenke
      </UButton>
    </div>

    <AdminQueryState :fetching :error>
      <UEmpty
        v-if="!links.length"
        icon="lucide:link"
        title="Ingen lenker ennå"
        description="Lenker vises på forsiden til deltakerne i dette prosjektet."
      />
      <div v-else class="@container border-default rounded-lg border">
        <VueDraggable
          v-model="links"
          handle=".drag-handle"
          ghost-class="opacity-50"
          :animation="200"
          @end="handleReorder"
        >
          <div
            v-for="link in links"
            :key="link.id"
            class="border-default flex items-center gap-4 border-b px-4 py-3 last:border-b-0"
          >
            <div
              class="drag-handle text-muted cursor-grab active:cursor-grabbing"
            >
              <UIcon name="lucide:grip-vertical" class="size-5" />
            </div>
            <img
              v-if="link.image"
              :src="link.image.url"
              height="32"
              width="32"
              class="size-8 shrink-0 rounded object-cover"
            />
            <div
              v-else
              class="bg-elevated text-muted flex size-8 shrink-0 items-center justify-center rounded"
            >
              <UIcon name="lucide:link" class="size-4" />
            </div>
            <div class="min-w-0 flex-1">
              <div class="font-medium">{{ link.title }}</div>
              <div class="text-dimmed truncate text-sm">
                {{ link.description || link.url }}
              </div>
            </div>
            <UButton
              icon="lucide:pencil"
              variant="ghost"
              size="sm"
              @click="editLink(link)"
            >
              Rediger
            </UButton>
            <UButton
              v-if="canEdit"
              icon="lucide:trash-2"
              variant="ghost"
              color="error"
              size="sm"
              aria-label="Slett lenke"
              @click="removeLink(link)"
            />
          </div>
        </VueDraggable>
      </div>
    </AdminQueryState>

    <UModal
      :open="isModalOpen"
      :dismissible="false"
      :title="editing ? 'Rediger lenke' : 'Ny lenke'"
      @update:open="(open: boolean) => !open && closeModal()"
    >
      <template #body>
        <AdminProjectLinkForm
          :key="editing?.id ?? 'new'"
          :link="editingData"
          :translation-status="editing?.translationStatus"
          :submitting
          @save="saveLink"
          @cancel="closeModal"
        />
      </template>
    </UModal>
  </div>
</template>
