<script setup lang="ts">
import type { AchievementFormData } from '../../../../../components/admin/achievement/AdminAchievementForm.vue'

definePageMeta({
  permission: 'projects:view',
  layout: 'admin',
})

gql(`
  query AdminProjectAchievementPage($achievementId: ID!, $projectId: ID!) {
    # The denominator for the award count.
    participants: users(first: 0, filter: { projectId: $projectId }) {
      totalCount
    }
    achievement(id: $achievementId) {
      __typename
      id
      name
      descriptionPending
      descriptionCompleted
      imagePendingObject {
        ...ImageFields
      }
      imageCompletedObject {
        ...ImageFields
      }
      notificationText
      awardedUserCount
      points
      hidden
      awardableFrom
      ... on ContentAchievement {
        items {
          id
          sortOrder
          externalContent {
            id
            planId
            taskId
            contentId
            contentType
            publishedAt
            source
            syncedAt
            createdAt
            updatedAt
            title
            translations {
              languageCode
              title
            }
          }
        }
      }
      ... on StreakAchievement {
        totalItems
        completedItemCount
        items {
          id
          sortOrder
          externalContent {
            id
            planId
            taskId
            contentType
            title
            source
            publishedAt
          }
        }
      }
      ... on QuizAchievement {
        quiz {
          id
          name
        }
        minScorePercentage
        requireCompletion
      }
      ... on QuizCountAchievement {
        quizzes {
          id
        }
        requiredCount
        quizCountMinScorePercentage: minScorePercentage
      }
      translationStatus {
        ...TranslationStatus
      }
      project {
        id
        name
        branding {
          colors {
            ...BrandingColorsFields
          }
        }
      }
    }
  }
`)

const route = useRoute('admin-projects-projectId-achievements-achievementId')
const toast = useToast()
const { confirm } = useConfirm()

const { isAuthReady } = useAuthReady()
const { data, fetching, error } = useAdminProjectAchievementPageQuery({
  variables: computed(() => ({
    achievementId: route.params.achievementId,
    projectId: route.params.projectId,
  })),
  pause: computed(() => !isAuthReady.value),
})

// Supplies the trailing breadcrumb crumb and the navbar title; everything
// above it is derived from the route.
useAdminPage(() => data.value?.achievement.name)

const { executeMutation: updateSimple } = useUpdateAchievementMutation()
const { executeMutation: updateContent } = useUpdateContentAchievementMutation()
const { executeMutation: updateStreak } = useUpdateStreakAchievementMutation()
const { executeMutation: updateQuiz } = useUpdateQuizAchievementMutation()
const { executeMutation: updateQuizCount } =
  useUpdateQuizCountAchievementMutation()
const { executeMutation: executeDelete } = useDeleteAchievementMutation()

type AchievementType = 'SIMPLE' | 'CONTENT' | 'STREAK' | 'QUIZ' | 'QUIZ_COUNT'

const achievementType = computed<AchievementType>(() => {
  const typename = data.value?.achievement.__typename
  switch (typename) {
    case 'ContentAchievement':
      return 'CONTENT'
    case 'StreakAchievement':
      return 'STREAK'
    case 'QuizAchievement':
      return 'QUIZ'
    case 'QuizCountAchievement':
      return 'QUIZ_COUNT'
    default:
      return 'SIMPLE'
  }
})

const achievementTypeLabels: Record<string, string> = {
  SimpleAchievement: 'Enkel',
  ContentAchievement: 'Innhold',
  StreakAchievement: 'Streak',
  QuizAchievement: 'Quiz',
  QuizCountAchievement: 'Antall quizer',
}

const initialData = computed(() => {
  if (!data.value) return undefined
  const a = data.value.achievement

  const base = {
    name: a.name,
    descriptionPending: a.descriptionPending,
    descriptionCompleted: a.descriptionCompleted,
    notificationText: a.notificationText,
    imagePending: a.imagePendingObject?.url ?? '',
    imageCompleted: a.imageCompletedObject?.url ?? '',
    points: a.points,
    hidden: a.hidden,
    awardableFrom: toLocalDatetimeLocal(a.awardableFrom),
  }

  // Add type-specific fields
  if (a.__typename === 'ContentAchievement') {
    return {
      ...base,
      items: a.items.map((item) => ({
        id: item.id,
        externalContent: {
          id: item.externalContent.id,
          title: item.externalContent.title,
          contentType: item.externalContent.contentType,
          source: item.externalContent.source,
          publishedAt: item.externalContent.publishedAt,
        },
      })),
    }
  }

  if (a.__typename === 'StreakAchievement') {
    return {
      ...base,
      streakItems: a.items.map((item) => ({
        id: item.id,
        externalContent: {
          id: item.externalContent.id,
          title: item.externalContent.title,
          contentType: item.externalContent.contentType,
          source: item.externalContent.source,
          publishedAt: item.externalContent.publishedAt,
        },
      })),
    }
  }

  if (a.__typename === 'QuizAchievement') {
    return {
      ...base,
      quizId: a.quiz?.id,
      minScorePercentage: a.minScorePercentage ?? undefined,
      requireCompletion: a.requireCompletion,
    }
  }

  if (a.__typename === 'QuizCountAchievement') {
    const quizIds = a.quizzes.map((quiz) => quiz.id)
    return {
      ...base,
      quizIds,
      // Deleted quizzes leave the list; the server already caps the count.
      requiredCount: Math.min(a.requiredCount, Math.max(quizIds.length, 1)),
      quizCountMinScorePercentage: a.quizCountMinScorePercentage,
    }
  }

  return base
})

async function handleSubmit(formData: AchievementFormData) {
  let response

  const baseInput = {
    name: formData.name,
    descriptionPending: formData.descriptionPending,
    descriptionCompleted: formData.descriptionCompleted,
    notificationText: formData.notificationText,
    imagePending: formData.imagePending,
    imageCompleted: formData.imageCompleted,
    points: formData.points,
    hidden: formData.hidden,
    awardableFrom: toISOString(formData.awardableFrom),
  }

  switch (formData.achievementType) {
    case 'SIMPLE':
      response = await updateSimple({
        id: route.params.achievementId,
        input: baseInput,
      })
      break

    case 'CONTENT':
      console.log(baseInput)
      response = await updateContent({
        id: route.params.achievementId,
        input: {
          ...baseInput,
          items: formData.items?.map((item) => ({
            externalContentId: item.externalContent.id,
          })),
        },
      })
      break

    case 'STREAK':
      response = await updateStreak({
        id: route.params.achievementId,
        input: {
          ...baseInput,
          items: formData.items?.map((item) => ({
            externalContentId: item.externalContent.id,
          })),
        },
      })
      break

    case 'QUIZ':
      response = await updateQuiz({
        id: route.params.achievementId,
        input: {
          ...baseInput,
          quizId: formData.quizId,
          minScorePercentage: formData.minScorePercentage,
          requireCompletion: formData.requireCompletion,
        },
      })
      break

    case 'QUIZ_COUNT':
      response = await updateQuizCount({
        id: route.params.achievementId,
        input: {
          ...baseInput,
          quizIds: formData.quizIds,
          requiredCount: formData.requiredCount,
          minScorePercentage: formData.quizCountMinScorePercentage,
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
    description: 'Utmerkelse oppdatert',
    color: 'success',
  })
  navigateTo({
    name: 'admin-projects-projectId',
    params: { projectId: route.params.projectId },
  })
}

async function handleDelete() {
  const confirmed = await confirm({
    title: `Slette "${data.value?.achievement.name}"?`,
    description: 'Denne handlingen kan ikke angres.',
    icon: 'lucide:triangle-alert',
  })

  if (!confirmed) return

  const response = await executeDelete({ id: route.params.achievementId })
  if (response.error) {
    toast.add({
      title: response.error.name,
      description: response.error.message,
      color: 'error',
    })
    return
  }

  toast.add({
    title: 'Suksess',
    description: 'Utmerkelse slettet',
    color: 'success',
  })
  navigateTo({
    name: 'admin-projects-projectId',
    params: { projectId: route.params.projectId },
  })
}
</script>

<template>
  <AdminQueryState :fetching :error>
    <div v-if="initialData && data" class="space-y-8">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-3">
            <h1 class="text-3xl font-bold">{{ data.achievement.name }}</h1>
            <UBadge variant="subtle">
              {{
                achievementTypeLabels[data.achievement.__typename ?? ''] ??
                'Utmerkelse'
              }}
            </UBadge>
            <UBadge
              v-if="data.achievement.hidden"
              variant="soft"
              color="warning"
            >
              Skjult
            </UBadge>
          </div>
          <!-- Status, so it belongs to the header rather than competing with
               the form. -->
          <p class="text-muted mt-1 text-sm">
            {{ formatNumber(data.achievement.awardedUserCount) }} av
            {{ formatNumber(data.participants.totalCount) }} deltakere har fått
            den
          </p>
        </div>

        <UButton
          icon="lucide:trash-2"
          variant="soft"
          color="error"
          @click="handleDelete"
        >
          Slett
        </UButton>
      </div>

      <AdminAchievementForm
        :project-id="route.params.projectId"
        :initial-data="initialData"
        :translation-status="data.achievement.translationStatus ?? []"
        :achievement-type="achievementType"
        :is-edit-mode="true"
        :colors="data.achievement.project.branding.colors"
        submit-label="Lagre endringer"
        @submit="handleSubmit"
      />
    </div>
  </AdminQueryState>
</template>
