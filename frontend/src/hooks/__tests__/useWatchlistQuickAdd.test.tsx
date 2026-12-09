import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useWatchlistQuickAdd } from '../useWatchlistQuickAdd'

function wrapper({ children }: { children: ReactNode }) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const ENTRY = {
  entry_id: 11,
  card_id: 'kp:1',
  planned_user_card_id: 77,
  provider: 'kinopoisk',
  title: 'Гринч',
  poster_url: null,
  year: 2018,
  watch_tag: 'watch_later',
  watch_with_user_id: null,
  created_at: '2026-12-10T12:00:00Z',
  film_id: 1,
  film_kinopoisk_id: 1,
  film_genres: [],
  catalog_item_id: null,
  external_id: null,
}

describe('useWatchlistQuickAdd', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('posts a minimal payload and returns the created entry', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(ENTRY, 201))
    vi.stubGlobal('fetch', fetchMock)

    const { result } = renderHook(() => useWatchlistQuickAdd(), { wrapper })

    let outcome: Awaited<ReturnType<typeof result.current.add>> | null = null
    await act(async () => {
      outcome = await result.current.add({ kind: 'film', film: { id: 1, title: 'Гринч' } as never })
    })

    expect(outcome).toMatchObject({ ok: true, entry: { entry_id: 11, planned_user_card_id: 77 } })
    expect(fetchMock).toHaveBeenCalledWith('/api/me/watchlist', {
      credentials: 'include',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      method: 'POST',
      body: JSON.stringify({ film_id: 1, watch_tag: 'watch_later', company: 'alone', watch_note: '' }),
    })
    await waitFor(() => expect(result.current.busy).toBe(false))
  })

  it('maps a 409 duplicate to a friendly error', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(jsonResponse({ detail: 'watchlist entry already exists' }, 409)),
    )

    const { result } = renderHook(() => useWatchlistQuickAdd(), { wrapper })

    let outcome: Awaited<ReturnType<typeof result.current.add>> | null = null
    await act(async () => {
      outcome = await result.current.add({ kind: 'film', film: { id: 1, title: 'Гринч' } as never })
    })

    expect(outcome).toEqual({ ok: false, error: 'Эта тема уже в списке «Позже».' })
  })

  it('rejects a binding that cannot produce a payload', async () => {
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)

    const { result } = renderHook(() => useWatchlistQuickAdd(), { wrapper })

    let outcome: Awaited<ReturnType<typeof result.current.add>> | null = null
    await act(async () => {
      outcome = await result.current.add({
        kind: 'manual',
        display_title: '   ',
        display_cover_url: null,
        display_summary: null,
      })
    })

    expect(outcome).toEqual({ ok: false, error: 'Не удалось подготовить запись' })
    expect(fetchMock).not.toHaveBeenCalled()
  })
})
