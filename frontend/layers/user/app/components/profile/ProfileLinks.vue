<script setup lang="ts">
import type { ExternalLinkFieldsFragment } from '~/api/generated'

defineProps<{
  links: ExternalLinkFieldsFragment[]
}>()

const { pressListeners } = useButtonPress()
</script>

<template>
  <DesignPanel class="flex flex-col">
    <NuxtLink
      v-for="(link, index) in links"
      :key="link.id"
      :to="link.url"
      external
      target="_blank"
      rel="noopener noreferrer"
      class="flex items-stretch gap-3 px-3"
      v-on="pressListeners"
    >
      <div v-if="link.image" class="flex shrink-0 items-center">
        <DesignImage
          :image="link.image"
          :alt="link.title"
          class="rounded-thumbnail border-border-default size-11 border"
        />
      </div>
      <div
        class="flex min-w-0 grow items-center gap-3 py-4"
        :class="index > 0 && 'border-border-default border-t'"
      >
        <div class="min-w-0 grow">
          <p class="text-label text-text-default">{{ link.title }}</p>
          <p v-if="link.description" class="text-caption text-text-muted mt-1">
            {{ link.description }}
          </p>
        </div>
        <IconExternalLink class="size-5 shrink-0" />
      </div>
    </NuxtLink>
  </DesignPanel>
</template>
