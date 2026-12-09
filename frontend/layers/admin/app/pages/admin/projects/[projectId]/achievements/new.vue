<script setup lang="ts">
import type { AchievementFormData } from '../../../../../components/admin/achievement/AdminAchievementForm.vue'

definePageMeta({
  permission: 'projects:view',
  layout: 'admin',
})

// Trailing breadcrumb crumbs; the path above them is derived from the route.
useAdminPage(() => 'Ny')

gql(`
  query AdminProjectAchievementsNewPage($projectId: ID!) {
    project(id: $projectId) {
      id
      name
      branding {
        colors {
          ...BrandingColorsFields
        }
      }
    }
  }
`)

const route = useRoute('admin-projects-projectId-achievements-new')
const toast = useToast()

const { isAuthReady } = useAuthReady()
const { data } = useAdminProjectAchievementsNewPageQuery({
  variables: computed(() => ({
    projectId: route.params.projectId,
  })),
  pause: computed(() => !isAuthReady.value),
})

const { executeMutation: createSimple } = useCreateSimpleAchievementMutation()
const { executeMutation: createContent } = useCreateContentAchievementMutation()
const { executeMutation: createStreak } = useCreateStreakAchievementMutation()
const { executeMutation: createQuiz } = useCreateQuizAchievementMutation()
const { executeMutation: createQuizCount } =
  useCreateQuizCountAchievementMutation()

async function handleSubmit(formData: AchievementFormData) {
  let response

  const baseInput = {
    name: formData.name,
    descriptionPending: formData.descriptionPending,
    descriptionCompleted: formData.descriptionCompleted,
    notificationText: formData.notificationText,
    imagePending: formData.imagePending ?? '',
    imageCompleted: formData.imageCompleted ?? '',
    points: formData.points,
    hidden: formData.hidden,
    awardableFrom: toISOString(formData.awardableFrom),
    projectId: route.params.projectId,
  }

  switch (formData.achievementType) {
    case 'SIMPLE':
      response = await createSimple({
        input: baseInput,
      })
      break

    case 'CONTENT':
      response = await createContent({
        input: {
          ...baseInput,
          items:
            formData.items?.map((item) => ({
              externalContentId: item.externalContent.id,
            })) ?? [],
        },
      })
      break

    case 'STREAK':
      response = await createStreak({
        input: {
          ...baseInput,
          items:
            formData.items?.map((item) => ({
              externalContentId: item.externalContent.id,
            })) ?? [],
        },
      })
      break

    case 'QUIZ':
      response = await createQuiz({
        input: {
          ...baseInput,
          quizId: formData.quizId!,
          minScorePercentage: formData.minScorePercentage,
          requireCompletion: formData.requireCompletion ?? true,
        },
      })
      break

    case 'QUIZ_COUNT':
      response = await createQuizCount({
        input: {
          ...baseInput,
          quizIds: formData.quizIds ?? [],
          requiredCount: formData.requiredCount ?? 1,
          minScorePercentage: formData.quizCountMinScorePercentage ?? 0,
        },
      })
      break
  }

  if (response?.error) {
    toast.add({
      title: response.error.name,
      description: response.error.message,
      color: 'error',
    })
    return
  }

  toast.add({
    title: 'Suksess',
    description: 'Utmerkelse opprettet',
    color: 'success',
  })
  navigateTo({
    name: 'admin-projects-projectId-achievements',
    params: { projectId: route.params.projectId },
  })
}
</script>

<template>
  <div class="space-y-8">
    <h1 class="text-3xl font-bold">Opprett utmerkelse</h1>
    <AdminAchievementForm
      :project-id="route.params.projectId"
      :colors="data?.project.branding.colors"
      submit-label="Opprett utmerkelse"
      @submit="handleSubmit"
    />
  </div>
</template>
