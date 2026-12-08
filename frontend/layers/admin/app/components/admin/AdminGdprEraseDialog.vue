<script setup lang="ts">
import type { GdprErasureTarget } from '~/api/generated'

/**
 * GDPR erasure (superadmin). Shows what would be deleted and requires the
 * person's full name to be retyped. When no name is known (no user row and no
 * Members record), the identifier itself has to be retyped instead.
 * See notes/gdpr-erasure.md.
 */
gql(`
  query AdminGdprErasurePreview($target: GdprErasureTarget!) {
    gdprErasurePreview(target: $target) {
      userId
      membersId
      personUuid
      name
      nameFromMembers
      alreadyErasedAt
      counts {
        scoreEntries
        totalPoints
        achievements
        challengeRecords
        memberships
        progressRecords
        quizRecords
        consentRecords
        feedback
        pushRecords
        authSessions
        roles
        contentEvents
        pendingConsentEvents
        webhookLogs
      }
    }
  }
`)

gql(`
  mutation AdminGdprEraseUser($input: GdprEraseUserInput!) {
    gdprEraseUser(input: $input) {
      erasureId
      userId
    }
  }
`)

const props = defineProps<{ target: GdprErasureTarget }>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ erased: [userId: string | null] }>()

const toast = useToast()
const confirmText = ref('')
const erasing = ref(false)

const { data, fetching, error } = useAdminGdprErasurePreviewQuery({
  variables: computed(() => ({ target: props.target })),
  pause: computed(() => !open.value),
  requestPolicy: 'network-only',
})

const preview = computed(() => data.value?.gdprErasurePreview)

/** What has to be retyped: the name, else the identifier. */
const confirmPhrase = computed(
  () =>
    preview.value?.name ??
    props.target.userId ??
    props.target.membersId ??
    props.target.personUuid ??
    '',
)

// Same rule as the server: case and runs of whitespace are ignored.
const normalize = (s: string) => s.trim().split(/\s+/).join(' ').toLowerCase()
const matches = computed(
  () =>
    !!confirmPhrase.value &&
    normalize(confirmText.value) === normalize(confirmPhrase.value),
)

const counts = computed(() => {
  const c = preview.value?.counts
  if (!c) return []
  return [
    {
      label: 'Poengoppføringer',
      value: c.scoreEntries,
      hint: `${c.totalPoints} poeng trekkes fra lag, superlag og menighet`,
    },
    { label: 'Medlemskap (lag, prosjekt, event)', value: c.memberships },
    { label: 'Prestasjoner', value: c.achievements },
    { label: 'Utfordringer (fullført/påmeldt)', value: c.challengeRecords },
    { label: 'Fremgang (innhold/streak)', value: c.progressRecords },
    { label: 'Quiz (svar/tilgang)', value: c.quizRecords },
    { label: 'Samtykkehistorikk', value: c.consentRecords },
    { label: 'Tilbakemeldinger', value: c.feedback },
    { label: 'Push (abonnement/innstillinger)', value: c.pushRecords },
    { label: 'Innloggingsøkter', value: c.authSessions },
    { label: 'Roller', value: c.roles },
    { label: 'Innholdseventer (Brunstad TV)', value: c.contentEvents },
    { label: 'Ventende samtykker', value: c.pendingConsentEvents },
    { label: 'Webhook-logger', value: c.webhookLogs },
  ]
})

watch(open, (isOpen) => {
  if (isOpen) confirmText.value = ''
})

const { executeMutation } = useAdminGdprEraseUserMutation()

async function erase() {
  if (!matches.value) return
  erasing.value = true
  const result = await executeMutation({
    input: { target: props.target, confirmName: confirmText.value },
  })
  erasing.value = false

  if (result.error) {
    toast.add({
      title: 'Sletting feilet',
      description: result.error.message,
      color: 'error',
    })
    return
  }

  toast.add({
    title: 'Personen er slettet (GDPR)',
    description: `Referanse: ${result.data?.gdprEraseUser.erasureId}`,
    color: 'success',
  })
  open.value = false
  emit('erased', result.data?.gdprEraseUser.userId ?? null)
}
</script>

<template>
  <UModal
    v-model:open="open"
    title="Slett person (GDPR)"
    :ui="{ content: 'max-w-xl' }"
  >
    <template #body>
      <AdminErrorState v-if="error" :error />
      <p v-else-if="fetching || !preview" class="text-muted text-sm">
        Laster...
      </p>
      <div v-else class="space-y-5">
        <UAlert
          color="error"
          variant="soft"
          icon="lucide:triangle-alert"
          title="Kan ikke angres"
          description="Alle personopplysninger og all aktivitet slettes. Poengene fjernes fra lag, superlag og menighet. Brukerraden beholdes som «Deleted user» så andre referanser fortsatt virker. Personen importeres ikke igjen fra Members, men kan logge inn på nytt og får da en ny, tom bruker."
        />

        <UAlert
          v-if="preview.alreadyErasedAt"
          color="warning"
          variant="soft"
          icon="lucide:history"
          :title="`Slettet tidligere: ${new Date(preview.alreadyErasedAt).toLocaleString('nb')}`"
        />

        <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
          <dt class="text-muted">Navn</dt>
          <dd>
            {{ preview.name ?? 'Ukjent' }}
            <span v-if="preview.nameFromMembers" class="text-muted">
              (fra Members, ingen bruker i Wayfarer)
            </span>
          </dd>
          <dt class="text-muted">Bruker-ID</dt>
          <dd class="font-mono">{{ preview.userId ?? '–' }}</dd>
          <dt class="text-muted">Members-ID</dt>
          <dd class="font-mono">{{ preview.membersId ?? '–' }}</dd>
          <dt class="text-muted">Person-UUID</dt>
          <dd class="font-mono">{{ preview.personUuid ?? '–' }}</dd>
        </dl>

        <div>
          <h3 class="mb-2 font-medium">Slettes</h3>
          <ul class="divide-default divide-y text-sm">
            <li
              v-for="row in counts"
              :key="row.label"
              class="flex justify-between gap-4 py-1"
            >
              <span>
                {{ row.label }}
                <span v-if="row.hint && row.value" class="text-muted block">
                  {{ row.hint }}
                </span>
              </span>
              <span class="font-mono">{{ row.value }}</span>
            </li>
          </ul>
        </div>

        <UFormField
          :label="
            preview.name
              ? 'Skriv personens fulle navn for å bekrefte'
              : 'Navnet er ukjent. Skriv identifikatoren for å bekrefte'
          "
          :help="confirmPhrase"
        >
          <UInput
            v-model="confirmText"
            class="w-full"
            autocomplete="off"
            data-1p-ignore
            @keydown.enter="erase"
          />
        </UFormField>
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton variant="soft" color="neutral" @click="open = false">
          Avbryt
        </UButton>
        <UButton
          color="error"
          icon="lucide:trash-2"
          :disabled="!matches || !preview"
          :loading="erasing"
          @click="erase"
        >
          Slett permanent
        </UButton>
      </div>
    </template>
  </UModal>
</template>
