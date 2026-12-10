// @vitest-environment nuxt
import { describe, it, expect } from 'vitest'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import { ref } from 'vue'
import AdminQuizCountSelector from '../../layers/admin/app/components/admin/achievement/AdminQuizCountSelector.vue'

const quizzes = ref<
  { quizzes: { edges: { node: { id: string; name: string } }[] } } | undefined
>({
  quizzes: {
    edges: [
      { node: { id: 'QZ1', name: 'Quiz 1' } },
      { node: { id: 'QZ2', name: 'Quiz 2' } },
      { node: { id: 'QZ3', name: 'Quiz 3' } },
    ],
  },
})
const fetching = ref(false)

mockNuxtImport('useAdminProjectQuizzesQuery', () => () => ({
  data: quizzes,
  fetching,
  error: ref(undefined),
}))

mockNuxtImport('useAuthReady', () => () => ({ isAuthReady: ref(true) }))

const mount = (props: Record<string, unknown> = {}) =>
  mountSuspended(AdminQuizCountSelector, {
    props: {
      projectId: 'PR1',
      quizIds: [],
      requiredCount: 1,
      ...props,
    },
  })

const selectMenu = (wrapper: Awaited<ReturnType<typeof mount>>) =>
  wrapper.findComponent({ name: 'USelectMenu' })

describe('AdminQuizCountSelector', () => {
  it('offers the project quizzes as a multi-select', async () => {
    const wrapper = await mount()

    expect(selectMenu(wrapper).props('multiple')).toBe(true)
    expect(selectMenu(wrapper).props('items')).toEqual([
      { value: 'QZ1', label: 'Quiz 1' },
      { value: 'QZ2', label: 'Quiz 2' },
      { value: 'QZ3', label: 'Quiz 3' },
    ])
  })

  it('emits the picked quizzes', async () => {
    const wrapper = await mount({ quizIds: ['QZ1'] })

    await selectMenu(wrapper).vm.$emit('update:modelValue', ['QZ1', 'QZ3'])

    expect(wrapper.emitted('update:quizIds')).toEqual([[['QZ1', 'QZ3']]])
    expect(wrapper.emitted('update:requiredCount')).toBeUndefined()
  })

  // Removing quizzes must not leave a count the list can no longer reach.
  it('lowers the required count to the shorter list', async () => {
    const wrapper = await mount({
      quizIds: ['QZ1', 'QZ2', 'QZ3'],
      requiredCount: 3,
    })

    await selectMenu(wrapper).vm.$emit('update:modelValue', ['QZ2'])

    expect(wrapper.emitted('update:requiredCount')).toEqual([[1]])
  })

  it('caps the count input at the number of picked quizzes', async () => {
    const wrapper = await mount({ quizIds: ['QZ1', 'QZ2'], requiredCount: 2 })

    const count = wrapper.findComponent({ name: 'UInputNumber' })
    expect(count.props('min')).toBe(1)
    expect(count.props('max')).toBe(2)
    expect(wrapper.text()).toContain('av 2 valgte')
  })

  it('explains an empty project instead of offering an empty select', async () => {
    quizzes.value = { quizzes: { edges: [] } }
    const wrapper = await mount()

    expect(selectMenu(wrapper).props('placeholder')).toBe(
      'Ingen quizer i dette prosjektet',
    )
    expect(selectMenu(wrapper).props('disabled')).toBe(true)
    expect(wrapper.text()).toContain('Opprett en quiz-utfordring')

    quizzes.value = {
      quizzes: { edges: [{ node: { id: 'QZ1', name: 'Quiz 1' } }] },
    }
  })
})
