import { apiFetch } from '../api/client'
import type { MyProfile } from '../api/profileTypes'
import { authTelegram, fetchAppBootstrap, fetchAppBootstrapWithCredentials } from '../api/profileApi'
import { clearActivityHeatmapSessionCaches } from '../lib/activityHeatmapCache'
import { parseAppBootstrapJson, storeAppBootstrap } from '../lib/appBootstrapHydration'
import { clearMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { clearGlobalFeedCache } from '../lib/globalFeedCacheStorage'
import { clearMovieCardTagStatsSessionCaches } from '../lib/movieCardTagStatsStorage'
import { clearUserCardCategoriesSessionCaches } from '../lib/userCardCategoriesStorage'
import {
  readAccessToken,
  writeAccessToken,
  writeAuthSessionFlag,
} from '../lib/filmonySession'
import type { AuthStatus } from './auth-context'

export type AuthBootstrapDeps = {
  runId: number
  isCurrent: () => boolean
  setState: (status: AuthStatus) => void
  waitForInitDataRaw: (maxWaitMs: number, isCurrent: () => boolean) => Promise<string>
  environment: 'tma' | 'browser'
}

async function hydrateSessionFromBootstrap(
  isCurrent: () => boolean,
  setState: (status: AuthStatus) => void,
): Promise<boolean> {
  try {
    const payload = await fetchAppBootstrap()
    if (!isCurrent()) {
      return false
    }
    storeAppBootstrap(payload)
    writeAuthSessionFlag(true)
    setState({ kind: 'ready' })
    return true
  } catch {
    return false
  }
}

export async function runAuthBootstrap(deps: AuthBootstrapDeps): Promise<void> {
  const { isCurrent, setState, waitForInitDataRaw, environment } = deps

  const resumeWithStoredBearer = async (): Promise<boolean> => {
    const token = readAccessToken()
    if (!token) {
      return false
    }
    try {
      const probe = await apiFetch('/api/me/bootstrap', {
        method: 'GET',
        headers: {
          Accept: 'application/json',
          Authorization: `Bearer ${token}`,
        },
      })
      if (!isCurrent()) {
        return false
      }
      if (!probe.ok) {
        writeAuthSessionFlag(false)
        writeAccessToken(null)
        return false
      }
      const body = (await probe.json()) as {
        profile: MyProfile
        feed_for_you: {
          items: Record<string, unknown>[]
          next_cursor: string | null
          feed_head_version?: number
        }
      }
      storeAppBootstrap(parseAppBootstrapJson(body))
      writeAuthSessionFlag(true)
      setState({ kind: 'ready' })
      return true
    } catch {
      return false
    }
  }

  const tryResumeFromCookie = async (): Promise<boolean> => {
    try {
      const payload = await fetchAppBootstrapWithCredentials()
      if (!isCurrent()) {
        return false
      }
      if (payload == null) {
        return false
      }
      storeAppBootstrap(payload)
      writeAuthSessionFlag(true)
      setState({ kind: 'ready' })
      return true
    } catch {
      return false
    }
  }

  const bearerPromise = resumeWithStoredBearer()
  const cookiePromise = tryResumeFromCookie()
  const initDataPromise =
    environment === 'tma' ? waitForInitDataRaw(4000, isCurrent) : null

  if (await bearerPromise) {
    return
  }
  if (await cookiePromise) {
    return
  }

  if (environment === 'browser') {
    setState({ kind: 'unauthenticated' })
    return
  }

  const raw = await initDataPromise!
  if (!isCurrent()) {
    return
  }

  if (!raw) {
    if (await tryResumeFromCookie()) {
      return
    }
    writeAuthSessionFlag(false)
    writeAccessToken(null)
    clearMyProfileBundleCache()
    clearMovieCardTagStatsSessionCaches()
    clearActivityHeatmapSessionCaches()
    clearUserCardCategoriesSessionCaches()
    void clearGlobalFeedCache()
    setState({
      kind: 'error',
      message: 'Пустой initData — откройте приложение из Telegram.',
    })
    return
  }

  try {
    const res = await authTelegram(raw)
    if (!isCurrent()) {
      return
    }
    if (!res.ok) {
      const t = await res.text()
      writeAuthSessionFlag(false)
      writeAccessToken(null)
      clearMyProfileBundleCache()
      clearMovieCardTagStatsSessionCaches()
      clearActivityHeatmapSessionCaches()
      clearUserCardCategoriesSessionCaches()
      void clearGlobalFeedCache()
      setState({
        kind: 'error',
        message: t.trim() || `Ошибка входа (HTTP ${res.status})`,
      })
      return
    }
    let accessToken: string | null = null
    try {
      const data = (await res.json()) as { access_token?: string }
      accessToken =
        typeof data.access_token === 'string' && data.access_token.trim()
          ? data.access_token.trim()
          : null
    } catch {
      accessToken = null
    }
    if (!accessToken) {
      writeAuthSessionFlag(false)
      writeAccessToken(null)
      clearMyProfileBundleCache()
      clearMovieCardTagStatsSessionCaches()
      clearActivityHeatmapSessionCaches()
      clearUserCardCategoriesSessionCaches()
      void clearGlobalFeedCache()
      setState({
        kind: 'error',
        message: 'Ответ входа без access_token',
      })
      return
    }
    writeAccessToken(accessToken)
    if (await hydrateSessionFromBootstrap(isCurrent, setState)) {
      return
    }
    writeAuthSessionFlag(true)
    setState({ kind: 'ready' })
  } catch (e) {
    if (!isCurrent()) {
      return
    }
    writeAuthSessionFlag(false)
    writeAccessToken(null)
    clearMyProfileBundleCache()
    clearMovieCardTagStatsSessionCaches()
    clearActivityHeatmapSessionCaches()
    clearUserCardCategoriesSessionCaches()
    void clearGlobalFeedCache()
    setState({
      kind: 'error',
      message: e instanceof Error ? e.message : 'Сеть недоступна',
    })
  }
}