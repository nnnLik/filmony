import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { AppBootstrapPayload } from '../lib/appBootstrapHydration'
import type * as ProfileApiModule from '../api/profileApi'
import { runAuthBootstrap } from './authBootstrap'
import type { AuthStatus } from './auth-context'

const sampleBootstrap = (profileSlug = 'u1'): AppBootstrapPayload =>
  ({
    profile: { id: '00000000-0000-0000-0000-000000000001', profile_slug: profileSlug },
    feedForYou: { items: [], next_cursor: null, feed_head_version: 0 },
  }) as unknown as AppBootstrapPayload

const mocks = vi.hoisted(() => ({
  writeAuthSessionFlag: vi.fn<(value: boolean) => void>(),
  writeAccessToken: vi.fn<(value: string | null) => void>(),
  readAccessToken: vi.fn<() => string | null>(),
  apiFetch: vi.fn<(path: string, init?: RequestInit) => Promise<Response>>(),
  apiFetchCredentialsOnly: vi.fn<(path: string, init?: RequestInit) => Promise<Response>>(),
  authTelegram: vi.fn<(raw: string) => Promise<Response>>(),
  fetchAppBootstrap: vi.fn<() => Promise<AppBootstrapPayload>>(() =>
    Promise.resolve(sampleBootstrap()),
  ),
  fetchAppBootstrapWithCredentials: vi.fn<() => Promise<AppBootstrapPayload | null>>(() =>
    Promise.resolve(null),
  ),
}))

vi.mock('../api/client', () => ({
  apiFetch: mocks.apiFetch,
  apiFetchCredentialsOnly: mocks.apiFetchCredentialsOnly,
}))

vi.mock('../api/profileApi', async (importOriginal) => {
  const actual = await importOriginal<typeof ProfileApiModule>()
  return {
    ...actual,
    authTelegram: mocks.authTelegram,
    fetchAppBootstrap: mocks.fetchAppBootstrap,
    fetchAppBootstrapWithCredentials: mocks.fetchAppBootstrapWithCredentials,
  }
})

vi.mock('../lib/filmonySession', () => ({
  readAccessToken: mocks.readAccessToken,
  writeAccessToken: mocks.writeAccessToken,
  writeAuthSessionFlag: mocks.writeAuthSessionFlag,
}))

vi.mock('../lib/myProfileBundleCache', () => ({
  clearMyProfileBundleCache: vi.fn(),
}))

vi.mock('../lib/activityHeatmapCache', () => ({
  clearActivityHeatmapSessionCaches: vi.fn(),
}))

vi.mock('../lib/movieCardTagStatsStorage', () => ({
  clearMovieCardTagStatsSessionCaches: vi.fn(),
}))

vi.mock('../lib/userCardCategoriesStorage', () => ({
  clearUserCardCategoriesSessionCaches: vi.fn(),
}))

vi.mock('../lib/appBootstrapHydration', () => ({
  parseAppBootstrapJson: (body: {
    profile: { id: string; profile_slug: string }
    feed_for_you: { items: unknown[]; next_cursor: string | null }
  }) => ({
    profile: body.profile,
    feedForYou: {
      items: body.feed_for_you.items,
      next_cursor: body.feed_for_you.next_cursor,
      feed_head_version: 0,
    },
  }),
  storeAppBootstrap: vi.fn(),
}))

function mockBootstrapResponse(ok: boolean, status = ok ? 200 : 401): Response {
  return {
    ok,
    status,
    text: () => Promise.resolve(''),
    json: () =>
      Promise.resolve({
        profile: { id: '00000000-0000-0000-0000-000000000001', profile_slug: 'u1' },
        feed_for_you: { items: [], next_cursor: null },
      }),
  } as Response
}

describe('runAuthBootstrap', () => {
  let states: AuthStatus[]

  beforeEach(() => {
    states = []
    mocks.readAccessToken.mockReturnValue(null)
    mocks.apiFetch.mockReset()
    mocks.apiFetchCredentialsOnly.mockReset()
    mocks.authTelegram.mockReset()
    mocks.fetchAppBootstrap.mockReset()
    mocks.fetchAppBootstrapWithCredentials.mockReset()
    mocks.fetchAppBootstrap.mockImplementation(() => Promise.resolve(sampleBootstrap()))
    mocks.fetchAppBootstrapWithCredentials.mockResolvedValue(null)
    mocks.writeAuthSessionFlag.mockReset()
    mocks.writeAccessToken.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('resumes with stored bearer when probe succeeds', async () => {
    mocks.readAccessToken.mockReturnValue('valid-token')
    mocks.apiFetch.mockResolvedValueOnce(mockBootstrapResponse(true))
    mocks.fetchAppBootstrapWithCredentials.mockResolvedValue(null)

    await runAuthBootstrap({
      runId: 1,
      isCurrent: () => true,
      setState: (status) => {
        states.push(status)
      },
      waitForInitDataRaw: () => Promise.resolve('init-data'),
      environment: 'tma',
    })

    expect(states).toEqual([{ kind: 'ready' }])
    expect(mocks.writeAuthSessionFlag).toHaveBeenCalledWith(true)
    expect(mocks.authTelegram).not.toHaveBeenCalled()
  })

  it('resumes from cookie when bearer is stale but HttpOnly session is valid', async () => {
    mocks.readAccessToken.mockReturnValue('stale-token')
    mocks.apiFetch
      .mockResolvedValueOnce(mockBootstrapResponse(false, 401))
      .mockResolvedValueOnce({ ok: false, status: 401, json: () => Promise.resolve({}) } as Response)
    mocks.fetchAppBootstrapWithCredentials.mockResolvedValueOnce(sampleBootstrap('u2'))

    await runAuthBootstrap({
      runId: 1,
      isCurrent: () => true,
      setState: (status) => {
        states.push(status)
      },
      waitForInitDataRaw: () => Promise.resolve(''),
      environment: 'tma',
    })

    expect(states).toEqual([{ kind: 'ready' }])
    expect(mocks.authTelegram).not.toHaveBeenCalled()
  })

  it('falls back to authTelegram when resume probes fail', async () => {
    mocks.readAccessToken.mockReturnValue(null)
    mocks.fetchAppBootstrapWithCredentials.mockResolvedValue(null)
    mocks.authTelegram.mockResolvedValueOnce({
      ok: true,
      json: () =>
        Promise.resolve({ access_token: 'fresh-token', account_kind: 'member', telegram_user_id: 1 }),
    } as Response)

    await runAuthBootstrap({
      runId: 1,
      isCurrent: () => true,
      setState: (status) => {
        states.push(status)
      },
      waitForInitDataRaw: () => Promise.resolve('telegram-init'),
      environment: 'tma',
    })

    expect(mocks.authTelegram).toHaveBeenCalledWith('telegram-init')
    expect(states).toEqual([{ kind: 'ready' }])
    expect(mocks.writeAccessToken).toHaveBeenCalledWith('fresh-token')
  })

  it('sets unauthenticated in browser when resume probes fail', async () => {
    mocks.readAccessToken.mockReturnValue(null)
    mocks.fetchAppBootstrapWithCredentials.mockResolvedValue(null)
    const waitForInitDataRaw = vi.fn(() => Promise.resolve(''))

    await runAuthBootstrap({
      runId: 1,
      isCurrent: () => true,
      setState: (status) => {
        states.push(status)
      },
      waitForInitDataRaw,
      environment: 'browser',
    })

    expect(states).toEqual([{ kind: 'unauthenticated' }])
    expect(waitForInitDataRaw).not.toHaveBeenCalled()
    expect(mocks.authTelegram).not.toHaveBeenCalled()
  })
})
