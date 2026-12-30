<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router'
import { useClientHandle } from '@urql/vue'
import type {
  BulkJobQuery,
  GrantQuizSessionAccessAsyncMutation,
} from '~/api/generated'
definePageMeta({
  permission: 'projects:view',
  layout: 'admin',
})

gql(`
  query AdminChallengeSessionsPage($challengeId: ID!) {
    challenge(id: $challengeId) {
      __typename
      id
      name
      project {
        id
        name
      }
      ... on QuizChallenge {
        quiz {
          id
        }
      }
    }
  }
`)

const route = useRoute(
  'admin-projects-projectId-challenges-challengeId-sessions',
)
const toast = useToast()
const { confirm } = useConfirm()

const { isAuthReady } = useAuthReady()
const { data, fetching, error } = useAdminChallengeSessionsPageQuery({
  variables: computed(() => ({
    challengeId: route.params.challengeId,
  })),
  pause: computed(() => !isAuthReady.value),
})

// Trailing breadcrumb crumbs; the path above them is derived from the route.
useAdminPage(() => [
  {
    label: data.value?.challenge.name ?? 'Utfordring',
    to: {
      name: 'admin-projects-projectId-challenges-challengeId',
      params: {
        projectId: route.params.projectId,
        challengeId: route.params.challengeId,
      },
    } as RouteLocationRaw,
  },
  'Sesjoner',
])

const quizId = computed(() => {
  if (data.value?.challenge.__typename === 'QuizChallenge') {
    return data.value.challenge.quiz?.id
  }
  return undefined
})

// State filter
const stateFilterOptions = [
  { value: 'all', label: 'Alle' },
  { value: QuizSessionState.Draft, label: 'Utkast' },
  { value: QuizSessionState.Open, label: 'Åpen' },
  { value: QuizSessionState.Locked, label: 'Låst' },
  { value: QuizSessionState.Finished, label: 'Fullført' },
]
const stateFilter = ref('all')

const {
  data: sessionsData,
  fetching: sessionsFetching,
  executeQuery: refetchSessions,
} = useAdminQuizSessionsQuery({
  variables: computed(() => ({
    quizId: quizId.value ?? '',
    state:
      stateFilter.value !== 'all'
        ? (stateFilter.value as QuizSessionState)
        : undefined,
  })),
  pause: computed(() => !isAuthReady.value || !quizId.value),
})

const sessions = computed(() => sessionsData.value?.quizSessions ?? [])

// Table columns
const columns = [
  { accessorKey: 'name', header: 'Navn' },
  { accessorKey: 'state', header: 'Status' },
  { accessorKey: 'openAt', header: 'Åpner' },
  { accessorKey: 'lockAt', header: 'Låses' },
  { accessorKey: 'finishAt', header: 'Avsluttes' },
  { accessorKey: 'accessCount', header: 'Tilganger' },
  { accessorKey: 'submissionCount', header: 'Besvarelser' },
  { accessorKey: 'createdAt', header: 'Opprettet' },
  { id: 'actions' },
]

// State badge config
function stateBadgeColor(state: QuizSessionState) {
  switch (state) {
    case QuizSessionState.Draft:
      return 'neutral' as const
    case QuizSessionState.Open:
      return 'info' as const
    case QuizSessionState.Locked:
      return 'warning' as const
    case QuizSessionState.Finished:
      return 'success' as const
  }
}

function stateLabel(state: QuizSessionState) {
  switch (state) {
    case QuizSessionState.Draft:
      return 'Utkast'
    case QuizSessionState.Open:
      return 'Åpen'
    case QuizSessionState.Locked:
      return 'Låst'
    case QuizSessionState.Finished:
      return 'Fullført'
  }
}

// Mutations
const { executeMutation: createSession } = useCreateQuizSessionMutation()
const { executeMutation: updateSession } = useUpdateQuizSessionMutation()
const { executeMutation: deleteSession } = useDeleteQuizSessionMutation()
const { executeMutation: openSession } = useOpenQuizSessionMutation()
const { executeMutation: lockSession } = useLockQuizSessionMutation()
const { executeMutation: reopenSession } = useReopenQuizSessionMutation()
const { executeMutation: finishSession } = useFinishQuizSessionMutation()
const { executeMutation: grantAccess } =
  useGrantQuizSessionAccessAsyncMutation()

// Create/Edit modal
const editModalOpen = ref(false)
const editingSession = ref<{
  id: string
  name?: string | null
  openAt?: string | null
  lockAt?: string | null
  finishAt?: string | null
} | null>(null)
const editForm = reactive({
  name: '',
  openAt: '',
  lockAt: '',
  finishAt: '',
})

function openCreateModal() {
  editingSession.value = null
  editForm.name = ''
  editForm.openAt = ''
  editForm.lockAt = ''
  editForm.finishAt = ''
  editModalOpen.value = true
}

function openEditModal(session: (typeof sessions.value)[number]) {
  editingSession.value = session
  editForm.name = session.name ?? ''
  // toLocalDatetimeLocal returns undefined for empty dates; the form fields are
  // plain strings, and openCreateModal uses '' for the same "unset" state.
  editForm.openAt = toLocalDatetimeLocal(session.openAt) ?? ''
  editForm.lockAt = toLocalDatetimeLocal(session.lockAt) ?? ''
  editForm.finishAt = toLocalDatetimeLocal(session.finishAt) ?? ''
  editModalOpen.value = true
}

async function handleSaveSession() {
  const input = {
    name: editForm.name || undefined,
    openAt: toISOString(editForm.openAt),
    lockAt: toISOString(editForm.lockAt),
    finishAt: toISOString(editForm.finishAt),
  }

  if (editingSession.value) {
    const result = await updateSession({ id: editingSession.value.id, input })
    if (result.error) {
      toast.add({
        title: 'Feil',
        description: result.error.message,
        color: 'error',
      })
      return
    }
    toast.add({
      title: 'Suksess',
      description: 'Sesjon oppdatert',
      color: 'success',
    })
  } else {
    if (!quizId.value) return
    const result = await createSession({
      input: { quizId: quizId.value, ...input },
    })
    if (result.error) {
      toast.add({
        title: 'Feil',
        description: result.error.message,
        color: 'error',
      })
      return
    }
    toast.add({
      title: 'Suksess',
      description: 'Sesjon opprettet',
      color: 'success',
    })
  }

  editModalOpen.value = false
  refetchSessions({ requestPolicy: 'network-only' })
}

// Access modal
const accessModalOpen = ref(false)
const accessSessionId = ref<string | null>(null)
const accessForm = reactive({
  churchIds: '',
  teamIds: '',
  superTeamIds: '',
})

function openAccessModal(sessionId: string) {
  accessSessionId.value = sessionId
  accessForm.churchIds = ''
  accessForm.teamIds = ''
  accessForm.superTeamIds = ''
  accessModalOpen.value = true
}

// The job may come back already finished: on Cloud Run bulk jobs run inside
// the request, elsewhere they run in the background and are still pending.
function notifyGrantJob(
  job:
    | {
        status: BulkJobStatus
        totalCount: number
        successCount: number
        errorMessage?: string | null
      }
    | null
    | undefined,
) {
  if (job?.status === BulkJobStatus.Failed) {
    toast.add({
      title: 'Feil',
      description: job.errorMessage ?? 'Kunne ikke gi tilgang',
      color: 'error',
    })
  } else if (job?.status === BulkJobStatus.Completed) {
    toast.add({
      title: 'Suksess',
      description: `${job.successCount} av ${job.totalCount} tilganger gitt`,
      color: 'success',
    })
  } else {
    toast.add({
      title: 'Suksess',
      description: `Jobb opprettet — ${job?.totalCount ?? 0} tilganger behandles`,
      color: 'success',
    })
  }
}

const { client } = useClientHandle()
const unmounted = new AbortController()
onBeforeUnmount(() => unmounted.abort())

// A background job is still inserting access rows when the mutation returns,
// so the access count is refetched again once the job is done.
async function followGrantJob(
  job: GrantQuizSessionAccessAsyncMutation['grantQuizSessionAccessAsync'],
) {
  notifyGrantJob(job)
  refetchSessions({ requestPolicy: 'network-only' })
  if (isBulkJobDone(job.status)) return

  const finished = await waitForBulkJob(
    async () => {
      const { data } = await client
        .query(
          BulkJobDocument,
          { id: job.id },
          { requestPolicy: 'network-only' },
        )
        .toPromise()
      return (data as BulkJobQuery | undefined)?.bulkJob
    },
    { signal: unmounted.signal },
  )
  if (unmounted.signal.aborted) return
  if (finished) notifyGrantJob(finished)
  refetchSessions({ requestPolicy: 'network-only' })
}

async function handleGrantAllProjectUsers() {
  if (!accessSessionId.value) return
  const result = await grantAccess({
    input: {
      sessionId: accessSessionId.value,
      allProjectUsers: true,
    },
  })
  if (result.error) {
    toast.add({
      title: 'Feil',
      description: result.error.message,
      color: 'error',
    })
    return
  }
  accessModalOpen.value = false
  if (result.data) followGrantJob(result.data.grantQuizSessionAccessAsync)
}

async function handleGrantAccess() {
  if (!accessSessionId.value) return

  const parseIds = (str: string) => {
    const trimmed = str.trim()
    return trimmed
      ? trimmed
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean)
      : undefined
  }

  const result = await grantAccess({
    input: {
      sessionId: accessSessionId.value,
      churchIds: parseIds(accessForm.churchIds),
      teamIds: parseIds(accessForm.teamIds),
      superTeamIds: parseIds(accessForm.superTeamIds),
    },
  })
  if (result.error) {
    toast.add({
      title: 'Feil',
      description: result.error.message,
      color: 'error',
    })
    return
  }
  accessModalOpen.value = false
  if (result.data) followGrantJob(result.data.grantQuizSessionAccessAsync)
}

// State transition actions
async function handleStateAction(
  action: 'open' | 'lock' | 'reopen' | 'finish',
  sessionId: string,
) {
  const mutations = {
    open: openSession,
    lock: lockSession,
    reopen: reopenSession,
    finish: finishSession,
  }
  const labels = {
    open: 'åpnet',
    lock: 'låst',
    reopen: 'gjenåpnet',
    finish: 'fullført',
  }

  const result = await mutations[action]({ id: sessionId })
  if (result.error) {
    toast.add({
      title: 'Feil',
      description: result.error.message,
      color: 'error',
    })
    return
  }
  toast.add({
    title: 'Suksess',
    description: `Sesjon ${labels[action]}`,
    color: 'success',
  })
  refetchSessions({ requestPolicy: 'network-only' })
}

async function handleDelete(sessionId: string, sessionName?: string | null) {
  const confirmed = await confirm({
    title: `Slette sesjonen "${sessionName ?? sessionId}"?`,
    description: 'Denne handlingen kan ikke angres.',
    icon: 'lucide:triangle-alert',
  })
  if (!confirmed) return

  const result = await deleteSession({ id: sessionId })
  if (result.error) {
    toast.add({
      title: 'Feil',
      description: result.error.message,
      color: 'error',
    })
    return
  }
  toast.add({
    title: 'Suksess',
    description: 'Sesjon slettet',
    color: 'success',
  })
  refetchSessions({ requestPolicy: 'network-only' })
}

function getDropdownItems(session: (typeof sessions.value)[number]) {
  const items: { label: string; onSelect: () => void }[] = []

  switch (session.state) {
    case QuizSessionState.Draft:
      items.push(
        { label: 'Rediger', onSelect: () => openEditModal(session) },
        {
          label: 'Åpne',
          onSelect: () => handleStateAction('open', session.id),
        },
        {
          label: 'Administrer tilgang',
          onSelect: () => openAccessModal(session.id),
        },
        {
          label: 'Slett',
          onSelect: () => handleDelete(session.id, session.name),
        },
      )
      break
    case QuizSessionState.Open:
      items.push(
        { label: 'Lås', onSelect: () => handleStateAction('lock', session.id) },
        {
          label: 'Administrer tilgang',
          onSelect: () => openAccessModal(session.id),
        },
      )
      break
    case QuizSessionState.Locked:
      items.push(
        {
          label: 'Gjenåpne',
          onSelect: () => handleStateAction('reopen', session.id),
        },
        {
          label: 'Fullfør',
          onSelect: () => handleStateAction('finish', session.id),
        },
        {
          label: 'Administrer tilgang',
          onSelect: () => openAccessModal(session.id),
        },
      )
      break
  }

  return items
}
</script>

<template>
  <div>
    <div>
      <AdminQueryState :fetching :error>
        <template v-if="data">
          <div
            v-if="data.challenge.__typename !== 'QuizChallenge'"
            class="text-center py-12"
          >
            <p class="text-muted">
              Denne utfordringen er ikke en quiz-utfordring.
            </p>
            <UButton
              icon="lucide:arrow-left"
              class="mt-4"
              :to="{
                name: 'admin-projects-projectId-challenges-challengeId',
                params: {
                  projectId: route.params.projectId,
                  challengeId: route.params.challengeId,
                },
              }"
            >
              Tilbake til utfordring
            </UButton>
          </div>
          <template v-else>
            <div class="mb-6 flex items-center justify-between">
              <h1 class="text-2xl font-bold">Sesjoner</h1>
              <UButton icon="lucide:plus" @click="openCreateModal">
                Opprett sesjon
              </UButton>
            </div>

            <div class="mb-4">
              <USelect
                v-model="stateFilter"
                :items="stateFilterOptions"
                value-key="value"
                label-key="label"
                class="w-48"
              />
            </div>

            <UTable :data="sessions" :loading="sessionsFetching" :columns>
              <template #empty>
                <AdminTableEmpty
                  :filtered="stateFilter !== 'all'"
                  title="Ingen sesjoner ennå"
                  filtered-title="Ingen sesjoner med denne statusen"
                  clear-label="Vis alle"
                  @clear="stateFilter = 'all'"
                />
              </template>
              <template #loading>
                <AdminTableLoading />
              </template>
              <template #name-cell="{ row }">
                {{ row.original.name || '(uten navn)' }}
              </template>
              <template #state-cell="{ row }">
                <UBadge
                  variant="soft"
                  :color="stateBadgeColor(row.original.state)"
                >
                  {{ stateLabel(row.original.state) }}
                </UBadge>
              </template>
              <template #openAt-cell="{ row }">
                <span v-if="row.original.openAt">
                  {{ formatDateTime(row.original.openAt) }}
                </span>
                <span v-else class="text-dimmed">—</span>
              </template>
              <template #lockAt-cell="{ row }">
                <span v-if="row.original.lockAt">
                  {{ formatDateTime(row.original.lockAt) }}
                </span>
                <span v-else class="text-dimmed">—</span>
              </template>
              <template #finishAt-cell="{ row }">
                <span v-if="row.original.finishAt">
                  {{ formatDateTime(row.original.finishAt) }}
                </span>
                <span v-else class="text-dimmed">—</span>
              </template>
              <template #createdAt-cell="{ row }">
                {{ formatDateTime(row.original.createdAt) }}
              </template>
              <template #actions-cell="{ row }">
                <div class="flex justify-end">
                  <UDropdownMenu
                    v-if="row.original.state !== QuizSessionState.Finished"
                    :items="getDropdownItems(row.original)"
                  >
                    <UButton
                      variant="ghost"
                      size="sm"
                      icon="lucide:more-horizontal"
                    />
                  </UDropdownMenu>
                </div>
              </template>
            </UTable>
          </template>
        </template>
      </AdminQueryState>
    </div>

    <!-- Create/Edit modal -->
    <UModal v-model:open="editModalOpen">
      <template #content>
        <div class="p-6">
          <h3 class="mb-4 text-lg font-semibold">
            {{ editingSession ? 'Rediger sesjon' : 'Opprett sesjon' }}
          </h3>
          <div class="space-y-4">
            <UFormField name="name" label="Navn">
              <UInput v-model="editForm.name" class="w-full" />
            </UFormField>
            <UFormField name="openAt" label="Åpningstidspunkt">
              <UInput
                v-model="editForm.openAt"
                type="datetime-local"
                class="w-full"
              />
            </UFormField>
            <UFormField name="lockAt" label="Låsetidspunkt">
              <UInput
                v-model="editForm.lockAt"
                type="datetime-local"
                class="w-full"
              />
            </UFormField>
            <UFormField name="finishAt" label="Avslutningstidspunkt">
              <UInput
                v-model="editForm.finishAt"
                type="datetime-local"
                class="w-full"
              />
            </UFormField>
          </div>
          <div class="mt-6 flex justify-end gap-3">
            <UButton
              variant="ghost"
              color="neutral"
              @click="
                () => {
                  editModalOpen = false
                }
              "
            >
              Avbryt
            </UButton>
            <UButton @click="handleSaveSession">
              {{ editingSession ? 'Lagre' : 'Opprett' }}
            </UButton>
          </div>
        </div>
      </template>
    </UModal>

    <!-- Access modal -->
    <UModal v-model:open="accessModalOpen">
      <template #content>
        <div class="p-6">
          <h3 class="mb-4 text-lg font-semibold">Administrer tilgang</h3>
          <div class="space-y-4">
            <UButton block @click="handleGrantAllProjectUsers">
              Gi tilgang til alle prosjektbrukere
            </UButton>
            <USeparator label="eller" />
            <UFormField name="churchIds" label="Kirke-IDer (kommaseparert)">
              <UInput
                v-model="accessForm.churchIds"
                class="w-full"
                placeholder="CH..., CH..."
              />
            </UFormField>
            <UFormField name="teamIds" label="Lag-IDer (kommaseparert)">
              <UInput
                v-model="accessForm.teamIds"
                class="w-full"
                placeholder="TM..., TM..."
              />
            </UFormField>
            <UFormField
              name="superTeamIds"
              label="Superlag-IDer (kommaseparert)"
            >
              <UInput
                v-model="accessForm.superTeamIds"
                class="w-full"
                placeholder="ST..., ST..."
              />
            </UFormField>
          </div>
          <div class="mt-6 flex justify-end gap-3">
            <UButton
              variant="ghost"
              color="neutral"
              @click="
                () => {
                  accessModalOpen = false
                }
              "
            >
              Avbryt
            </UButton>
            <UButton @click="handleGrantAccess"> Gi tilgang </UButton>
          </div>
        </div>
      </template>
    </UModal>
  </div>
</template>
