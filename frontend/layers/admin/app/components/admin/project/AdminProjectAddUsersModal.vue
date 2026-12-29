<script setup lang="ts">
import { useClientHandle } from '@urql/vue'
import { BulkJobDocument, BulkJobStatus } from '~/api/generated'
import type {
  AddUsersToProjectTargetInput,
  BulkJobQuery,
} from '~/api/generated'
import { isBulkJobDone, waitForBulkJob } from '../../../utils/bulkJob'

const props = defineProps<{ projectId: string }>()

const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ added: [] }>()

gql(`
  query AdminUsersToAddToProjectCount($projectId: ID!, $target: AddUsersToProjectTargetInput!) {
    usersToAddToProjectCount(projectId: $projectId, target: $target)
  }
`)

gql(`
  mutation AddUsersToProject($projectId: ID!, $target: AddUsersToProjectTargetInput!) {
    addUsersToProjectAsync(projectId: $projectId, target: $target) {
      id
      status
      totalCount
      successCount
      failureCount
      errorMessage
    }
  }
`)

const MAX_AGE = 150

const mode = ref<'all' | 'age'>('age')
const minAge = ref<number | null>()
const maxAge = ref<number | null>()

const modes = [
  { label: 'Aldersgruppe', value: 'age' },
  { label: 'Alle brukere', value: 'all' },
]

const rangeError = computed(() =>
  minAge.value != null && maxAge.value != null && minAge.value > maxAge.value
    ? 'Fra-alder kan ikke være høyere enn til-alder'
    : undefined,
)

/** Undefined until the form describes a target the server would accept. */
const target = computed<AddUsersToProjectTargetInput | undefined>(() => {
  if (mode.value === 'all') return { all: true }
  if (minAge.value == null && maxAge.value == null) return undefined
  if (rangeError.value) return undefined
  return {
    minAge: minAge.value ?? undefined,
    maxAge: maxAge.value ?? undefined,
  }
})

const { isAuthReady } = useAuthReady()
const {
  data,
  fetching: counting,
  error: countError,
} = useAdminUsersToAddToProjectCountQuery({
  variables: computed(() => ({
    projectId: props.projectId,
    target: target.value ?? {},
  })),
  pause: computed(() => !isAuthReady.value || !open.value || !target.value),
  requestPolicy: 'network-only',
})

const count = computed(() =>
  target.value && !counting.value && !countError.value
    ? data.value?.usersToAddToProjectCount
    : undefined,
)

const { executeMutation: addUsers, fetching: adding } =
  useAddUsersToProjectMutation()
const { client } = useClientHandle()
const toast = useToast()

const unmounted = new AbortController()
onBeforeUnmount(() => unmounted.abort())

watch(open, (isOpen) => {
  if (!isOpen) return
  mode.value = 'age'
  minAge.value = undefined
  maxAge.value = undefined
})

type Job = NonNullable<BulkJobQuery['bulkJob']>

function notifyFinished(job: Job) {
  if (job.status === BulkJobStatus.Failed || job.failureCount > 0) {
    toast.add({
      title: 'Kunne ikke legge til alle brukerne',
      description:
        job.errorMessage ??
        `${formatNumber(job.successCount)} ble lagt til, ${formatNumber(job.failureCount)} feilet. Prøv igjen for å legge til resten.`,
      color: 'error',
    })
    return
  }
  toast.add({
    title: 'Brukere lagt til',
    description: `${formatNumber(job.successCount)} brukere ble lagt til i prosjektet.`,
    color: 'success',
  })
}

// The job may outlive the request, so the result is reported when it is done.
async function followJob(job: Job) {
  if (isBulkJobDone(job.status)) {
    notifyFinished(job)
    emit('added')
    return
  }

  toast.add({
    title: 'Legger til brukere',
    description: `${formatNumber(job.totalCount)} brukere legges til i bakgrunnen.`,
    color: 'info',
  })

  const finished = await waitForBulkJob(
    async () => {
      const { data: result } = await client
        .query(
          BulkJobDocument,
          { id: job.id },
          { requestPolicy: 'network-only' },
        )
        .toPromise()
      return (result as BulkJobQuery | undefined)?.bulkJob
    },
    { signal: unmounted.signal, timeoutMs: 10 * 60_000 },
  )
  if (unmounted.signal.aborted) return
  if (finished) notifyFinished(finished)
  emit('added')
}

async function handleSubmit() {
  if (!target.value || !count.value) return

  const result = await addUsers({
    projectId: props.projectId,
    target: target.value,
  })

  if (result.error || !result.data) {
    toast.add({
      title: 'Kunne ikke legge til brukere',
      description: result.error?.message,
      color: 'error',
    })
    return
  }

  open.value = false
  followJob(result.data.addUsersToProjectAsync)
}
</script>

<template>
  <UModal v-model:open="open">
    <template #header>
      <h3 class="text-lg font-semibold">Legg til brukere i prosjektet</h3>
    </template>

    <template #body>
      <div class="space-y-4">
        <URadioGroup
          v-model="mode"
          legend="Hvem skal legges til?"
          :items="modes"
        />

        <UFormField
          v-if="mode === 'age'"
          label="Alder"
          description="Alderen brukeren fyller i år. La ett felt stå tomt for ingen grense."
          :error="rangeError"
        >
          <div class="flex items-center gap-3">
            <UInputNumber
              v-model="minAge"
              :min="0"
              :max="MAX_AGE"
              placeholder="Fra"
              aria-label="Fra alder"
            />
            <span class="text-muted">–</span>
            <UInputNumber
              v-model="maxAge"
              :min="0"
              :max="MAX_AGE"
              placeholder="Til"
              aria-label="Til alder"
            />
          </div>
        </UFormField>

        <p v-if="countError" class="text-error text-sm">
          Kunne ikke telle brukere: {{ countError.message }}
        </p>
        <p v-else-if="target" class="text-sm" aria-live="polite">
          <template v-if="count === undefined">Teller brukere …</template>
          <template v-else-if="count === 0">
            Alle som passer er allerede med i prosjektet.
          </template>
          <template v-else>
            <strong class="tabular-nums">{{ formatNumber(count) }}</strong>
            {{ count === 1 ? 'bruker' : 'brukere' }} blir lagt til.
          </template>
        </p>

        <p class="text-dimmed text-sm">
          Gjelder brukere som finnes nå. Nye brukere legges ikke til automatisk,
          og handlingen kan ikke angres samlet.
        </p>
      </div>
    </template>

    <template #footer>
      <div class="flex w-full justify-end gap-3">
        <UButton
          variant="ghost"
          color="neutral"
          @click="
            () => {
              open = false
            }
          "
        >
          Avbryt
        </UButton>
        <UButton
          icon="lucide:user-plus"
          :disabled="!count"
          :loading="adding"
          @click="handleSubmit"
        >
          Legg til brukere
        </UButton>
      </div>
    </template>
  </UModal>
</template>
