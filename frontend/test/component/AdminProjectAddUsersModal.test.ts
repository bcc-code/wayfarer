// @vitest-environment nuxt
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountSuspended, mockNuxtImport } from '@nuxt/test-utils/runtime'
import { ref, toValue } from 'vue'
import AdminProjectAddUsersModal from '../../layers/admin/app/components/admin/project/AdminProjectAddUsersModal.vue'

const { addUsers, toastAdd, countQuery } = vi.hoisted(() => ({
  addUsers: vi.fn(),
  toastAdd: vi.fn(),
  countQuery: vi.fn(),
}))
const count = ref<number | undefined>(42)

mockNuxtImport('useAddUsersToProjectMutation', () => () => ({
  executeMutation: addUsers,
  fetching: ref(false),
}))
mockNuxtImport(
  'useAdminUsersToAddToProjectCountQuery',
  () => (options: unknown) => {
    countQuery(options)
    return {
      data: ref({
        get usersToAddToProjectCount() {
          return count.value
        },
      }),
      fetching: ref(false),
      error: ref(undefined),
    }
  },
)
mockNuxtImport('useToast', () => () => ({ add: toastAdd }))
mockNuxtImport('useAuthReady', () => () => ({ isAuthReady: ref(true) }))

const job = {
  id: 'BJ1',
  status: 'COMPLETED',
  totalCount: 42,
  successCount: 42,
  failureCount: 0,
  errorMessage: null,
}

const mount = () =>
  mountSuspended(AdminProjectAddUsersModal, {
    props: { open: true, projectId: 'PR1' },
  })
type Wrapper = Awaited<ReturnType<typeof mount>>

const submitButton = (wrapper: Wrapper) =>
  wrapper
    .findAllComponents({ name: 'UButton' })
    .find((button) => button.text() === 'Legg til brukere')!

async function setAges(wrapper: Wrapper, min?: number, max?: number) {
  const [from, to] = wrapper.findAllComponents({ name: 'UInputNumber' })
  if (min !== undefined) await from!.setValue(min)
  if (max !== undefined) await to!.setValue(max)
}

const chooseAll = (wrapper: Wrapper) =>
  wrapper.findComponent({ name: 'URadioGroup' }).setValue('all')

const isPaused = () => toValue(countQuery.mock.lastCall![0].pause)

describe('AdminProjectAddUsersModal', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    count.value = 42
    addUsers.mockResolvedValue({ data: { addUsersToProjectAsync: job } })
  })

  it('does not count or submit before an age is given', async () => {
    const wrapper = await mount()

    expect(submitButton(wrapper).props('disabled')).toBe(true)
    expect(isPaused()).toBe(true)
  })

  it('rejects a reversed range', async () => {
    const wrapper = await mount()
    await setAges(wrapper, 18, 13)

    expect(submitButton(wrapper).props('disabled')).toBe(true)
    expect(isPaused()).toBe(true)
  })

  it('sends the age range and reports the result', async () => {
    const wrapper = await mount()
    await setAges(wrapper, 13, 17)
    await submitButton(wrapper).trigger('click')

    await vi.waitFor(() => expect(wrapper.emitted('added')).toHaveLength(1))
    expect(addUsers).toHaveBeenCalledWith({
      projectId: 'PR1',
      target: { minAge: 13, maxAge: 17 },
    })
    expect(toastAdd).toHaveBeenCalledWith(
      expect.objectContaining({ color: 'success' }),
    )
  })

  it('sends all without the ages typed earlier', async () => {
    const wrapper = await mount()
    await setAges(wrapper, 13)
    await chooseAll(wrapper)
    await submitButton(wrapper).trigger('click')

    expect(addUsers).toHaveBeenCalledWith({
      projectId: 'PR1',
      target: { all: true },
    })
  })

  it('cannot be submitted when nobody would be added', async () => {
    count.value = 0
    const wrapper = await mount()
    await chooseAll(wrapper)

    expect(submitButton(wrapper).props('disabled')).toBe(true)
  })

  it('reports a job where some users failed as an error', async () => {
    addUsers.mockResolvedValue({
      data: {
        addUsersToProjectAsync: { ...job, successCount: 2, failureCount: 40 },
      },
    })
    const wrapper = await mount()
    await chooseAll(wrapper)
    await submitButton(wrapper).trigger('click')

    await vi.waitFor(() =>
      expect(toastAdd).toHaveBeenCalledWith(
        expect.objectContaining({ color: 'error' }),
      ),
    )
  })

  it('stays open when the request fails', async () => {
    addUsers.mockResolvedValue({ error: { message: 'nope' } })
    const wrapper = await mount()
    await chooseAll(wrapper)
    await submitButton(wrapper).trigger('click')

    await vi.waitFor(() =>
      expect(toastAdd).toHaveBeenCalledWith(
        expect.objectContaining({ color: 'error', description: 'nope' }),
      ),
    )
    expect(wrapper.emitted('update:open')).toBeUndefined()
  })
})
