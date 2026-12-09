<script setup lang="ts">
interface QuestionImage {
  url: string
  width?: number | null
  height?: number | null
  blurhash?: string | null
}

defineProps<{
  questionText: string
  /** An explanation or the rules for the question; absent for most. */
  description?: string | null
  /** Zero-based, as the quiz counts internally. */
  index: number
  total: number
  image?: QuestionImage | null
}>()
</script>

<template>
  <div
    class="flex flex-col items-center justify-center py-3 px-medium gap-1 text-center"
  >
    <p v-if="total > 1" class="text-caption text-text-muted">
      {{ $t('quiz.questionNumber', { current: index + 1, total }) }}
    </p>
    <DesignImage
      v-if="image?.url"
      :image="image"
      :alt="questionText"
      class="w-full mb-6"
    />
    <h1
      class="text-heading limitedHeight:text-label text-text-default text-balance"
    >
      {{ questionText }}
    </h1>
    <p
      v-if="description"
      class="text-caption text-text-muted mt-small whitespace-pre-line text-pretty"
    >
      {{ description }}
    </p>
  </div>
</template>
