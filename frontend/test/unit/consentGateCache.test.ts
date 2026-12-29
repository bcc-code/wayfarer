import { beforeEach, describe, expect, it, vi } from 'vitest'
import { cacheExchange, Client, fetchExchange } from '@urql/vue'
import {
  AcceptConsentDocument,
  ConsentManagementType,
} from '../../app/api/generated'
import {
  blockingConsentIds,
  unansweredLocalConsents,
} from '../../app/utils/consentGate'

/**
 * The gate against urql's REAL document cache. The cache drops a query when a
 * mutation returns a type the query's result contained, and a user who has
 * rejected nothing has no `UserConsent` in the gate's result.
 */

const state = { accepted: false, required: false }

const fetchStub = vi.fn(async (_url: unknown, init: RequestInit) => {
  const isAccept = String(init.body).includes('mutation AcceptConsent')
  if (isAccept) state.accepted = true
  const data = isAccept
    ? {
        acceptConsent: {
          __typename: 'UserConsent',
          id: 'UC01',
          action: 'ACCEPTED',
          actionDate: '2026-12-29',
        },
      }
    : {
        me: {
          __typename: 'User',
          consentStatus: {
            __typename: 'ConsentStatus',
            pendingConsents: state.accepted
              ? []
              : [
                  {
                    __typename: 'Consent',
                    id: 'CN01',
                    isRequired: state.required,
                    managementType: ConsentManagementType.Local,
                  },
                ],
            rejectedConsents: [],
          },
        },
      }
  return new Response(JSON.stringify({ data }), {
    headers: { 'Content-Type': 'application/json' },
  })
})

const client = () =>
  new Client({
    url: 'http://localhost/graphql',
    preferGetMethod: false,
    exchanges: [cacheExchange, fetchExchange],
    fetch: fetchStub as unknown as typeof fetch,
  })
let current: Client

vi.mock('../../app/plugins/0.urql', () => ({ getUrqlClient: () => current }))

async function loadMiddleware() {
  vi.stubGlobal('defineNuxtRouteMiddleware', (fn: unknown) => fn)
  vi.stubGlobal('navigateTo', (to: unknown) => ({ __redirect: to }))
  vi.stubGlobal('useLocalStorage', () => ({ value: true }))
  vi.stubGlobal('blockingConsentIds', blockingConsentIds)
  vi.stubGlobal('unansweredLocalConsents', unansweredLocalConsents)
  const mod = await import('../../app/middleware/03.consent.global')
  return mod.default as unknown as (to: { path: string }) => Promise<unknown>
}

describe('consent gate cache', () => {
  beforeEach(() => {
    state.accepted = false
    fetchStub.mockClear()
    current = client()
  })

  it.each([true, false])(
    'lets the user in after accepting (required: %s)',
    async (required) => {
      state.required = required
      const middleware = await loadMiddleware()
      const redirect = { __redirect: { name: 'settings-consent' } }
      expect(await middleware({ path: '/' })).toEqual(redirect)

      await current.mutation(AcceptConsentDocument, { consentId: 'CN01' })

      expect(await middleware({ path: '/' })).toBeUndefined()
    },
  )

  it('still answers from the cache when nothing changed', async () => {
    const middleware = await loadMiddleware()
    await middleware({ path: '/' })
    await middleware({ path: '/' })

    expect(fetchStub).toHaveBeenCalledTimes(1)
  })
})
