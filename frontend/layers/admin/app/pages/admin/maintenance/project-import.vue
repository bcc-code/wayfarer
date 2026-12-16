<script setup lang="ts">
import type { ProjectImportResponse } from '../../../utils/projectBundle'
import {
  bundleErrorMessage,
  summarizeCounts,
} from '../../../utils/projectBundle'

// Replaces a project with an export bundle from another instance. The server
// refuses this in production. Choosing a file runs a dry run first, which
// checks everything and rolls back, so the admin sees what will be replaced
// before confirming. See notes/project-export-import.md.
definePageMeta({
  permission: 'maintenance:view',
  layout: 'admin',
})

useAdminPage(() => 'Importer prosjekt')

const { importProject } = useProjectBundle()
const { confirm } = useConfirm()
const toast = useToast()

const file = ref<File | null>(null)
const checking = ref(false)
const importing = ref(false)
const preview = ref<ProjectImportResponse | null>(null)
const done = ref<ProjectImportResponse | null>(null)
const errorMessage = ref<string | null>(null)

watch(file, async (selected) => {
  preview.value = null
  done.value = null
  errorMessage.value = null
  if (!selected) return

  checking.value = true
  try {
    preview.value = await importProject(selected, true)
  } catch (error) {
    errorMessage.value = bundleErrorMessage(error)
  } finally {
    checking.value = false
  }
})

const shown = computed(() => done.value ?? preview.value)
const counts = computed(() =>
  shown.value ? summarizeCounts(shown.value.result.counts) : [],
)

async function runImport() {
  const selected = file.value
  const result = preview.value?.result
  if (!selected || !result) return

  const confirmed = await confirm({
    title: result.replacedProject
      ? `Erstatte "${result.projectName}"?`
      : `Opprette "${result.projectName}"?`,
    description: result.replacedProject
      ? 'Alt i prosjektet på denne instansen slettes og erstattes med innholdet i filen: deltakere, poeng, lag, fremgang, quizsvar og ledertavler for prosjektet forsvinner. Dette kan ikke angres.'
      : 'Prosjektet opprettes med innholdet i filen.',
    confirmLabel: result.replacedProject ? 'Slett og importer' : 'Importer',
    icon: 'lucide:triangle-alert',
  })
  if (!confirmed) return

  importing.value = true
  errorMessage.value = null
  try {
    done.value = await importProject(selected, false)
    toast.add({
      title: 'Importert',
      description: `${done.value.result.projectName} er importert.`,
      color: 'success',
    })
  } catch (error) {
    errorMessage.value = bundleErrorMessage(error)
  } finally {
    importing.value = false
  }
}
</script>

<template>
  <div class="@container max-w-3xl">
    <div class="mb-8">
      <div class="mb-4 flex items-center gap-2">
        <UButton
          variant="ghost"
          icon="lucide:arrow-left"
          to="/admin/maintenance"
        />
        <h1 class="text-3xl">Importer prosjekt</h1>
      </div>
      <p class="text-muted">
        Importer en prosjekteksport fra en annen instans. Prosjektet med samme
        ID erstattes helt, eller opprettes hvis det ikke finnes. Bare innhold
        følger med, ingen personer eller aktivitet. Bildene beholder sine
        adresser; bildefiler i zip-filen brukes ikke. Ikke tilgjengelig i
        produksjon.
      </p>
    </div>

    <div class="space-y-6">
      <UFileUpload
        v-model="file"
        accept=".zip,application/zip"
        label="Velg eksportfil"
        description="Zip-fil fra «Eksporter prosjekt»"
        icon="lucide:file-archive"
        :disabled="checking || importing"
        class="w-full"
      />

      <UAlert
        v-if="checking"
        icon="lucide:loader-circle"
        color="neutral"
        variant="subtle"
        title="Kontrollerer filen …"
      />

      <UAlert
        v-if="errorMessage"
        icon="lucide:circle-x"
        color="error"
        variant="subtle"
        title="Kan ikke importere"
        :description="errorMessage"
      />

      <UCard v-if="shown">
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 class="text-lg font-medium">
                {{ shown.result.projectName }}
              </h2>
              <p class="text-dimmed font-mono text-xs">
                {{ shown.result.projectId }}
              </p>
            </div>
            <UBadge
              v-if="done"
              color="success"
              variant="subtle"
              icon="lucide:check"
            >
              Importert
            </UBadge>
            <UBadge
              v-else-if="shown.result.replacedProject"
              color="error"
              variant="subtle"
            >
              Erstatter eksisterende prosjekt
            </UBadge>
            <UBadge v-else color="primary" variant="subtle">
              Nytt prosjekt
            </UBadge>
          </div>
        </template>

        <div class="space-y-4">
          <p class="text-muted text-sm">
            Eksportert {{ formatDateTime(shown.manifest.exportedAt) }}
            <template v-if="shown.manifest.sourceUrl">
              fra {{ shown.manifest.sourceUrl }}
            </template>
          </p>

          <dl class="grid grid-cols-2 gap-x-6 gap-y-1 text-sm @md:grid-cols-3">
            <template v-for="row in counts" :key="row.label">
              <div class="flex justify-between gap-2">
                <dt class="text-muted">{{ row.label }}</dt>
                <dd class="tabular-nums">{{ formatNumber(row.count) }}</dd>
              </div>
            </template>
            <div class="flex justify-between gap-2">
              <dt class="text-muted">Bilder</dt>
              <dd class="tabular-nums">
                {{ formatNumber(shown.manifest.images.length) }}
              </dd>
            </div>
          </dl>

          <div v-if="shown.result.warnings.length" class="space-y-1">
            <p class="text-sm font-medium">Merknader</p>
            <ul class="text-muted list-disc pl-5 text-sm">
              <li v-for="warning in shown.result.warnings" :key="warning">
                {{ warning }}
              </li>
            </ul>
          </div>
        </div>

        <template #footer>
          <div class="flex justify-end gap-2">
            <UButton
              v-if="done"
              icon="lucide:arrow-right"
              :to="`/admin/projects/${done.result.projectId}`"
            >
              Gå til prosjektet
            </UButton>
            <UButton
              v-else
              :color="shown.result.replacedProject ? 'error' : 'primary'"
              icon="lucide:upload"
              :loading="importing"
              @click="runImport"
            >
              {{
                shown.result.replacedProject ? 'Slett og importer' : 'Importer'
              }}
            </UButton>
          </div>
        </template>
      </UCard>
    </div>
  </div>
</template>
