<script setup lang="ts">
const props = defineProps<{
  projectId: string
  quizIds: string[]
  requiredCount: number
}>()

const emit = defineEmits<{
  'update:quizIds': [ids: string[]]
  'update:requiredCount': [count: number]
}>()

const { isAuthReady } = useAuthReady()
const { data, fetching } = useAdminProjectQuizzesQuery({
  variables: computed(() => ({
    projectId: props.projectId,
  })),
  pause: computed(() => !isAuthReady.value),
})

const quizOptions = computed(
  () =>
    data.value?.quizzes?.edges.map((edge) => ({
      value: edge.node.id,
      label: edge.node.name,
    })) ?? [],
)

const hasQuizzes = computed(() => quizOptions.value.length > 0)

function updateQuizIds(ids: string[]) {
  emit('update:quizIds', ids)
  // Picking quizzes one by one should not leave the count behind or above the list.
  if (props.requiredCount > ids.length || props.requiredCount < 1) {
    emit('update:requiredCount', Math.max(ids.length, 1))
  }
}
</script>

<template>
  <div class="flex flex-col gap-4">
    <p class="text-muted text-sm">
      Utmerkelsen gis når deltakeren har levert det valgte antallet av quizene
      under. En quiz teller én gang, uansett hvor mange ganger den tas.
      Deltakere som allerede oppfyller kravet, får den når du lagrer.
    </p>

    <UFormField name="quizIds" label="Quizer" required>
      <USelectMenu
        :model-value="quizIds"
        :items="quizOptions"
        value-key="value"
        multiple
        :placeholder="
          fetching
            ? 'Laster quizer...'
            : hasQuizzes
              ? 'Velg quizer...'
              : 'Ingen quizer i dette prosjektet'
        "
        :loading="fetching"
        :disabled="!hasQuizzes"
        class="w-full"
        @update:model-value="(v) => updateQuizIds(v as string[])"
      />
      <template v-if="!fetching && !hasQuizzes" #help>
        Opprett en quiz-utfordring i prosjektet først.
      </template>
    </UFormField>

    <UFormField name="requiredCount" label="Antall quizer som kreves" required>
      <div class="flex items-center gap-2">
        <UInputNumber
          :model-value="requiredCount"
          :min="1"
          :max="Math.max(quizIds.length, 1)"
          :disabled="quizIds.length === 0"
          class="w-28"
          @update:model-value="(v) => emit('update:requiredCount', Number(v))"
        />
        <span class="text-muted text-sm">av {{ quizIds.length }} valgte</span>
      </div>
    </UFormField>
  </div>
</template>
