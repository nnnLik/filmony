import { Button } from '@telegram-apps/telegram-ui'
import { useQuery } from '@tanstack/react-query'
import { useCallback, useMemo, useState } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router'

import { ApiError, formatApiDetail } from '../api/client'
import { getProfileDuel, getPublicProfileById } from '../api/profileApi'
import type { PublicProfile, TasteDuelResult } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { useMyProfileQuery } from '../hooks/useMyProfileQuery'
import { useTelegramBackButton } from '../hooks/useTelegramBackButton'
import { displayNameFromProfile } from '../lib/profileDisplay'
import { formatRating } from '../lib/ratingDisplay'
import { shareTasteprintPng } from '../lib/tasteprint/exportPng'
import { generateTasteprintSvg, type TasteprintInput } from '../lib/tasteprint/generate'

// Share links with expiry are out of scope for this page.

function uniqueTasteprintSvg(input: TasteprintInput, idSuffix: string): string {
  const safe = idSuffix.replace(/[^a-zA-Z0-9_-]/g, '')
  return generateTasteprintSvg(input).replaceAll('tasteprint-bg', `tasteprint-bg-${safe}`)
}

function isTasteDuelDisabled(error: unknown): boolean {
  return error instanceof ApiError && error.status === 403
}

export function ProfileDuelPage() {
  const { userId } = useParams<{ userId?: string }>()
  const resolvedUserId = useMemo(() => decodeURIComponent(userId ?? ''), [userId])
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const location = useLocation()
  const myProfileQuery = useMyProfileQuery()
  const myUserId = myProfileQuery.data?.id ?? null
  const [shareBusy, setShareBusy] = useState(false)

  const targetProfileQuery = useQuery<PublicProfile, Error>({
    queryKey: ['user', resolvedUserId, 'public-profile'],
    queryFn: () => getPublicProfileById(resolvedUserId),
    enabled: resolvedUserId !== '' && auth.kind === 'ready',
    staleTime: 2 * 60_000,
  })

  const duelQuery = useQuery<TasteDuelResult, Error>({
    queryKey: ['profile', 'duel', resolvedUserId],
    queryFn: () => getProfileDuel(resolvedUserId),
    enabled: resolvedUserId !== '' && auth.kind === 'ready',
    staleTime: 60_000,
    retry: false,
  })

  const handleNavigateBack = useCallback(() => {
    if (location.key === 'default') {
      void navigate(resolvedUserId !== '' ? `/u/${encodeURIComponent(resolvedUserId)}` : '/profile')
      return
    }
    void navigate(-1)
  }, [location.key, navigate, resolvedUserId])

  useTelegramBackButton(handleNavigateBack)

  const myNick = myProfileQuery.data != null ? displayNameFromProfile(myProfileQuery.data) : 'Вы'
  const theirNick =
    targetProfileQuery.data != null ? displayNameFromProfile(targetProfileQuery.data) : 'Собеседник'

  const onShare = () => {
    const duel = duelQuery.data
    if (shareBusy || duel == null || myUserId == null) {
      return
    }
    const input: TasteprintInput = {
      seed: myUserId,
      palette: duel.my_palette,
      genreWeights: {},
      watchCount: duel.shared_films_count,
    }
    const nick = `${myNick} × ${theirNick} — ${duel.match_percent}%`
    setShareBusy(true)
    void shareTasteprintPng(input, nick).finally(() => {
      setShareBusy(false)
    })
  }

  if (auth.kind === 'loading') {
    return <PageLoadingState authPending />
  }

  if (auth.kind === 'error') {
    return <PageErrorState message={auth.message} backLabel="На главную" backHref="/" />
  }

  if (resolvedUserId === '') {
    return <PageErrorState message="Не указан пользователь." backLabel="К профилю" backHref="/profile" />
  }

  if (isTasteDuelDisabled(duelQuery.error)) {
    return (
      <div className="min-h-dvh bg-(--tgui--bg_color) text-(--tgui--text_color)">
        <header className="sticky top-0 z-20 flex items-center gap-2 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] p-2 backdrop-blur-md">
          <button
            type="button"
            onClick={handleNavigateBack}
            className="flex min-h-10 min-w-10 items-center justify-center rounded-lg text-lg text-(--tgui--link_color)"
            aria-label="Назад"
          >
            ←
          </button>
          <span className="truncate text-sm font-medium text-(--tgui--hint_color)">Сравнение вкусов</span>
        </header>
        <main className="mx-auto max-w-md px-4 py-10 text-center">
          <p className="text-base font-medium">Этот пользователь закрыл сравнение вкусов</p>
          <Link
            to={`/u/${encodeURIComponent(resolvedUserId)}`}
            className="mt-6 block no-underline"
          >
            <Button stretched mode="gray">
              К профилю
            </Button>
          </Link>
        </main>
      </div>
    )
  }

  const duelError =
    duelQuery.error instanceof ApiError
      ? formatApiDetail(duelQuery.error.detail)
      : duelQuery.error != null
        ? duelQuery.error.message
        : null

  if (duelError != null) {
    return (
      <PageErrorState
        message={duelError}
        backLabel="К профилю"
        backHref={`/u/${encodeURIComponent(resolvedUserId)}`}
      />
    )
  }

  if (duelQuery.data == null || myUserId == null) {
    return <PageLoadingState message="Сравниваем вкусы…" />
  }

  const duel = duelQuery.data
  const myInput: TasteprintInput = {
    seed: myUserId,
    palette: duel.my_palette,
    genreWeights: {},
    watchCount: duel.shared_films_count,
  }
  const theirInput: TasteprintInput = {
    seed: resolvedUserId,
    palette: duel.their_palette,
    genreWeights: {},
    watchCount: duel.shared_films_count,
  }
  const controversial = duel.controversial_film

  return (
    <div className="min-h-dvh bg-(--tgui--bg_color) pb-8 text-(--tgui--text_color)">
      <header className="sticky top-0 z-20 flex items-center gap-2 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] p-2 backdrop-blur-md">
        <button
          type="button"
          onClick={handleNavigateBack}
          className="flex min-h-10 min-w-10 items-center justify-center rounded-lg text-lg text-(--tgui--link_color)"
          aria-label="Назад"
        >
          ←
        </button>
        <span className="truncate text-sm font-medium text-(--tgui--hint_color)">Сравнение вкусов</span>
      </header>

      <main className="mx-auto max-w-md px-4 pt-6">
        <p className="text-center text-sm text-(--tgui--hint_color)">
          {myNick} и {theirNick}
        </p>

        <div className="relative mx-auto mt-4 size-56">
          <div
            className="absolute inset-0 overflow-hidden rounded-2xl opacity-50 [&>svg]:block [&>svg]:size-full"
            aria-hidden
            dangerouslySetInnerHTML={{ __html: uniqueTasteprintSvg(myInput, `me-${myUserId}`) }}
          />
          <div
            className="absolute inset-0 overflow-hidden rounded-2xl opacity-50 [&>svg]:block [&>svg]:size-full"
            aria-hidden
            dangerouslySetInnerHTML={{ __html: uniqueTasteprintSvg(theirInput, `them-${resolvedUserId}`) }}
          />
          <div className="absolute inset-0 flex flex-col items-center justify-center">
            <p className="text-5xl font-bold tracking-tight text-(--tgui--text_color)">
              {duel.match_percent}%
            </p>
            <p className="mt-1 text-xs text-(--tgui--hint_color)">совпадение вкусов</p>
          </div>
        </div>

        <p className="mt-4 text-center text-sm text-(--tgui--hint_color)">
          Общих фильмов: {duel.shared_films_count}
        </p>

        {controversial != null ? (
          <section className="mt-6 rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) p-4">
            <p className="text-sm font-semibold">Спорный фильм</p>
            <div className="mt-3 flex gap-3">
              {controversial.poster_url != null && controversial.poster_url !== '' ? (
                <img
                  src={controversial.poster_url}
                  alt=""
                  className="h-24 w-16 shrink-0 rounded-lg object-cover"
                />
              ) : (
                <div className="h-24 w-16 shrink-0 rounded-lg bg-(--tgui--bg_color)" />
              )}
              <div className="min-w-0 flex-1">
                {controversial.film_id != null ? (
                  <Link
                    to={`/films/${controversial.film_id}`}
                    className="text-sm font-medium text-(--tgui--text_color) no-underline"
                  >
                    {controversial.title}
                  </Link>
                ) : (
                  <p className="text-sm font-medium">{controversial.title}</p>
                )}
                <p className="mt-2 text-sm text-(--tgui--hint_color)">
                  Моя оценка: {formatRating(controversial.my_rating)}
                </p>
                <p className="text-sm text-(--tgui--hint_color)">
                  Их оценка: {formatRating(controversial.their_rating)}
                </p>
              </div>
            </div>
          </section>
        ) : null}

        <div className="mt-6">
          <Button stretched disabled={shareBusy} onClick={onShare}>
            {shareBusy ? 'Готовим…' : 'Поделиться'}
          </Button>
        </div>
      </main>
    </div>
  )
}
