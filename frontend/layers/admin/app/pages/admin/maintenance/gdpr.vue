<script setup lang="ts">
import type { GdprErasureTarget } from '~/api/generated'

// GDPR erasure by Members id or person UUID, also for people who never got a
// Wayfarer user (their content events and pending consents are still stored).
// The name is never shown here: the identifier is retyped to confirm. For a
// known user, the button on the user page confirms with the full name.
definePageMeta({
  permission: 'maintenance:view',
  layout: 'admin',
})

useAdminPage(() => 'GDPR-sletting')

type Kind = 'membersId' | 'personUuid'

const kinds: { label: string; value: Kind }[] = [
  { label: 'Members-ID', value: 'membersId' },
  { label: 'Person-UUID', value: 'personUuid' },
]

const kind = ref<Kind>('membersId')
const identifier = ref('')
const open = ref(false)
const target = ref<GdprErasureTarget>({})

function lookUp() {
  const value = identifier.value.trim()
  if (!value) return
  target.value = { [kind.value]: value }
  open.value = true
}

function onErased() {
  identifier.value = ''
}
</script>

<template>
  <div class="@container max-w-2xl">
    <div class="mb-8">
      <div class="mb-4 flex items-center gap-2">
        <UButton
          variant="ghost"
          icon="lucide:arrow-left"
          to="/admin/maintenance"
        />
        <h1 class="text-3xl">GDPR-sletting</h1>
      </div>
      <p class="text-muted">
        Slett en person på forespørsel. Finn personen med Members-ID eller
        person-UUID. Du ser hva som slettes, men ikke navnet, og bekrefter ved å
        skrive identifikatoren på nytt.
      </p>
    </div>

    <UCard>
      <form class="flex flex-wrap items-end gap-3" @submit.prevent="lookUp">
        <UFormField label="Identifikator">
          <USelect v-model="kind" :items="kinds" class="w-40" />
        </UFormField>
        <UFormField label="Verdi" class="min-w-64 flex-1">
          <UInput v-model="identifier" class="w-full" autocomplete="off" />
        </UFormField>
        <UButton
          type="submit"
          color="error"
          variant="soft"
          icon="lucide:search"
          :disabled="!identifier.trim()"
        >
          Finn og forhåndsvis
        </UButton>
      </form>
    </UCard>

    <AdminGdprEraseDialog
      v-model:open="open"
      :target="target"
      @erased="onErased"
    />
  </div>
</template>
