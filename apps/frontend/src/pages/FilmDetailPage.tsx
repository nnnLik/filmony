import { Button } from '@telegram-apps/telegram-ui'
import { useQuery } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'

import { getFilmById, getFilmCommunityCardsPage } from '../api/cardApi'
import { getMyWeeklyControversy } from '../api/controversyApi'
import { ApiError, formatApiDetail } from '../api/client'
import {
  deleteMyWatchlistFilm,
  getMyPlannedCard,
  getMyProfile,
  getMyWatchlistPresence,
} from '../api/profileApi'
import type { Film, FilmCommunityCardItem } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import { CommunityRatingsList } from '../components/catalog/CommunityRatingsList'
import { TitleCommunityDetailLayout } from '../components/catalog/TitleCommunityDetailLayout'
import { PageErrorState } from '../components/ui/PageErrorState'
import { FilmGenreChips } from '../components/films/FilmGenreChips'
import { FilmCatalogMetadata } from '../components/films/FilmCatalogMetadata'
import { OscarReleaseYearRow } from '../components/films/OscarReleaseYearLabel'
import { releaseYearLabel } from '../lib/filmAwardBadgeDisplay'
import { DirectorChip } from '../components/films/DirectorChip'
import { FranchiseChip } from '../components/films/FranchiseChip'
import { WatchlistOverlapAnchorBanner } from '../components/watchlist/WatchlistOverlapSection'
import { MicroFunToast } from '../components/ui/MicroFunToast'
import { useWatchlistQuickAdd } from '../hooks/useWatchlistQuickAdd'
import { useRatingStreaksOfUsers } from '../hooks/useRatingStreaksOfUsers'
import { clearMyProfileBundleCache, readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { formatRating } from '../components/feed/feedCardUtils'
import { filmRateCardPath } from '../lib/filmRateCardPath'
import { sanitizeReturnTo } from '../lib/sanitizeReturnTo'
import { watchlistBindingFromFilmId } from '../lib/watchlistBinding'
import { peekPrefetchedFilm, storePrefetchedFilm } from '../lib/detailResourcePrefetch'
import { getFilmCollections } from '../api/collectionsApi'
import { FilmCollectionsStrip } from '../components/collections/FilmCollectionsStrip'
import { filmCollectionsQueryKey } from '../lib/collectionQueryKeys'
import { FilmDetailStickyBar } from '../components/film/FilmDetailStickyBar'
import { FilmDetailActionBar } from '../components/film/FilmDetailActionBar'
import { shouldShowStickyBar } from '../lib/filmDetailSticky'
import { putTrailerReminder } from '../api/feedPreferencesApi'
import { copyTextToClipboard } from '../lib/copyTextToClipboard'
import { buildMiniAppFilmDeepLink } from '../lib/miniAppCardDeepLink'
import { safeHapticSuccess } from '../lib/safeHaptic'

export function FilmDetailPage() {
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { filmId: filmIdRaw } = useParams<{ filmId: string }>()
  const sanitizedReturnTo = useMemo(
    () => sanitizeReturnTo(searchParams.get('returnTo')),
    [searchParams],
  )
  const collectionReturnTo = sanitizedReturnTo.startsWith('/collections/')
    ? sanitizedReturnTo
    : null
  const parsedId = Number(filmIdRaw)
  const filmId = Number.isInteger(parsedId) && parsedId >= 1 ? parsedId : 0

  const [film, setFilm] = useState<Film | null>(() =>
    filmId >= 1 ? peekPrefetchedFilm(filmId) ?? null : null,
  )
  const [loading, setLoading] = useState(() =>
    filmId >= 1 ? peekPrefetchedFilm(filmId) == null : true,
  )
  const [error, setError] = useState<string | null>(null)
  const [inWatchlist, setInWatchlist] = useState<boolean | null>(null)
  const [plannedUserCardId, setPlannedUserCardId] = useState<number | null>(null)
  const [removeBusy, setRemoveBusy] = useState(false)
  const [watchlistActionErr, setWatchlistActionErr] = useState<string | null>(null)
  const [watchlistToast, setWatchlistToast] = useState<string | null>(null)
  const [watchlistToastActions, setWatchlistToastActions] = useState<
    Array<{ label: string; onClick: () => void }> | undefined
  >(undefined)
  const quickAdd = useWatchlistQuickAdd()

  const [community, setCommunity] = useState<FilmCommunityCardItem[]>([])
  const [communityNext, setCommunityNext] = useState<string | null>(null)
  const [communityLoading, setCommunityLoading] = useState(false)
  const [communityErr, setCommunityErr] = useState<string | null>(null)
  const [communityMoreBusy, setCommunityMoreBusy] = useState(false)
  const [viewerId, setViewerId] = useState<string | null>(() => readMyProfileBundleCache()?.profile.id ?? null)

  const communityAuthorIds = useMemo(
    () => community.map((row) => row.author.id),
    [community],
  )
  const { streakByUserId } = useRatingStreaksOfUsers(communityAuthorIds, {
    enabled: auth.kind === 'ready' && communityAuthorIds.length > 0,
  })
  const [descExpanded, setDescExpanded] = useState(false)
  const posterRef = useRef<HTMLDivElement>(null)
  const [stickyVisible, setStickyVisible] = useState(false)
  const [trailerReminderBusy, setTrailerReminderBusy] = useState(false)
  const [trailerReminderDone, setTrailerReminderDone] = useState(false)

  const filmCollectionsQuery = useQuery({
    queryKey: filmCollectionsQueryKey(filmId),
    queryFn: async () => (await getFilmCollections(filmId)).items,
    enabled: auth.kind === 'ready' && filmId >= 1,
    staleTime: 60_000,
  })

  const controversyQuery = useQuery({
    queryKey: ['weeklyControversy'],
    queryFn: getMyWeeklyControversy,
    enabled: auth.kind === 'ready' && filmId >= 1,
    staleTime: 5 * 60_000,
    gcTime: 10 * 60_000,
  })

  const weeklyControversyForFilm = useMemo(() => {
    const controversy = controversyQuery.data?.controversy
    if (controversy == null || film == null) return null
    if (controversy.anchor_film_id != null && controversy.anchor_film_id === film.id) {
      return controversy
    }
    return null
  }, [controversyQuery.data, film])

  useEffect(() => {
    let alive = true
    void (async () => {
      await Promise.resolve()
      if (!alive) return
      setWatchlistActionErr(null)
      if (filmId < 1) {
        setError('Некорректный id в каталоге')
        setLoading(false)
        setFilm(null)
        return
      }
      const cached = peekPrefetchedFilm(filmId)
      if (cached != null) {
        setFilm(cached)
        setLoading(false)
        return
      }
      setLoading(true)
      setError(null)
      try {
        const f = await getFilmById(filmId)
        if (!alive) return
        storePrefetchedFilm(f)
        setFilm(f)
      } catch (e) {
        if (!alive) return
        if (e instanceof ApiError && e.status === 404) {
          setError('Запись в каталоге не найдена.')
        } else if (e instanceof ApiError) {
          setError(formatApiDetail(e.detail))
        } else {
          setError('Не удалось загрузить запись каталога')
        }
        setFilm(null)
      } finally {
        if (alive) setLoading(false)
      }
    })()
    return () => {
      alive = false
    }
  }, [filmId])

  useEffect(() => {
    if (film == null || filmId < 1) {
      queueMicrotask(() => {
        setCommunity([])
        setCommunityNext(null)
        setCommunityErr(null)
        setCommunityLoading(false)
      })
      return
    }
    let alive = true
    queueMicrotask(() => {
      if (!alive) return
      setCommunityLoading(true)
      setCommunityErr(null)
      void getFilmCommunityCardsPage(filmId, { limit: 25 })
        .then((page) => {
          if (!alive) return
          setCommunity(page.items)
          setCommunityNext(page.next_cursor)
        })
        .catch((e: unknown) => {
          if (!alive) return
          setCommunity([])
          setCommunityNext(null)
          setCommunityErr(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось загрузить оценки')
        })
        .finally(() => {
          if (alive) setCommunityLoading(false)
        })
    })
    return () => {
      alive = false
    }
  }, [film, filmId])

  useEffect(() => {
    let alive = true
    void (async () => {
      if (auth.kind !== 'ready' || film == null || film.kinopoisk_id < 1) {
        queueMicrotask(() => {
          if (auth.kind !== 'ready') setInWatchlist(null)
        })
        return
      }
      try {
        const cardId = `kp:${film.kinopoisk_id}`
        const m = await getMyWatchlistPresence(cardId)
        if (!alive) return
        setInWatchlist(m.in_watchlist)
        if (m.in_watchlist) {
          try {
            const planned = await getMyPlannedCard({ film_id: film.id })
            if (!alive) return
            setPlannedUserCardId(planned.user_card_id)
          } catch {
            if (!alive) return
            setPlannedUserCardId(null)
          }
        } else {
          setPlannedUserCardId(null)
        }
      } catch {
        if (!alive) return
        setInWatchlist(false)
        setPlannedUserCardId(null)
      }
    })()
    return () => {
      alive = false
    }
  }, [auth.kind, film])

  const filmOverlapAnchor = useMemo(
    () =>
      film != null
        ? {
            card_id: film.kinopoisk_id > 0 ? `kp:${film.kinopoisk_id}` : null,
            film_id: film.id,
          }
        : null,
    [film],
  )

  const hasMyRatedCard =
    film != null &&
    film.my_card_id != null &&
    film.my_card_id > 0 &&
    (plannedUserCardId == null || plannedUserCardId !== film.my_card_id)

  const onAddToWatchlist = useCallback(async () => {
    if (filmId < 1 || film == null) return
    const result = await quickAdd.add(await watchlistBindingFromFilmId(film.id))
    if (!result.ok) {
      setWatchlistActionErr(result.error)
      return
    }
    setWatchlistActionErr(null)
    setInWatchlist(true)
    const plannedId = result.entry.planned_user_card_id ?? null
    setPlannedUserCardId(plannedId)
    setWatchlistToast('Добавлено в «Позже»')
    setWatchlistToastActions([
      ...(plannedId != null
        ? [
            {
              label: 'Настроить',
              onClick: () => {
                setWatchlistToast(null)
                setWatchlistToastActions(undefined)
                void navigate(`/cards/${plannedId}/edit-planned`)
              },
            },
          ]
        : []),
      {
        label: 'Отменить',
        onClick: () => {
          setWatchlistToast(null)
          setWatchlistToastActions(undefined)
          void (async () => {
            try {
              await deleteMyWatchlistFilm(film.id)
              setInWatchlist(false)
              setPlannedUserCardId(null)
              clearMyProfileBundleCache()
            } catch {
              setWatchlistActionErr('Не удалось убрать из списка')
            }
          })()
        },
      },
    ])
  }, [film, filmId, navigate, quickAdd])

  const onRemoveFromWatchlist = useCallback(async () => {
    if (filmId < 1) return
    setRemoveBusy(true)
    setWatchlistActionErr(null)
    try {
      await deleteMyWatchlistFilm(filmId)
      setInWatchlist(false)
      clearMyProfileBundleCache()
    } catch (e) {
      if (e instanceof ApiError) {
        setWatchlistActionErr(formatApiDetail(e.detail))
      } else {
        setWatchlistActionErr('Не удалось убрать из списка')
      }
    } finally {
      setRemoveBusy(false)
    }
  }, [filmId])

  useEffect(() => {
    if (viewerId != null) return
    let alive = true
    void (async () => {
      try {
        const profile = await getMyProfile()
        if (!alive) return
        setViewerId(profile.id)
      } catch {
        void 0
      }
    })()
    return () => {
      alive = false
    }
  }, [viewerId])

  useEffect(() => {
    const onScroll = () => {
      const posterHeight = posterRef.current?.offsetHeight ?? 0
      setStickyVisible(shouldShowStickyBar(window.scrollY, posterHeight))
    }
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [film?.poster_url])

  const handleTrailerReminder = useCallback(async () => {
    if (filmId < 1 || trailerReminderBusy || trailerReminderDone) return
    setTrailerReminderBusy(true)
    try {
      await putTrailerReminder(filmId)
      setTrailerReminderDone(true)
      safeHapticSuccess()
    } catch {
      setWatchlistActionErr('Не удалось сохранить напоминание')
    } finally {
      setTrailerReminderBusy(false)
    }
  }, [filmId, trailerReminderBusy, trailerReminderDone])

  const handleShareFilm = useCallback(() => {
    if (filmId < 1) return
    void (async () => {
      const url = buildMiniAppFilmDeepLink(filmId) ?? window.location.href
      const ok = await copyTextToClipboard(url)
      if (ok) safeHapticSuccess()
    })()
  }, [filmId])

  const loadMoreCommunity = useCallback(async () => {
    if (filmId < 1 || communityNext == null) return
    setCommunityMoreBusy(true)
    try {
      const page = await getFilmCommunityCardsPage(filmId, { cursor: communityNext, limit: 25 })
      setCommunity((prev) => [...prev, ...page.items])
      setCommunityNext(page.next_cursor)
    } catch (e) {
      setCommunityErr(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось подгрузить оценки')
    } finally {
      setCommunityMoreBusy(false)
    }
  }, [filmId, communityNext])

  if (auth.kind === 'error') {
    return (
      <PageErrorState
        message={auth.message}
        backHref="/"
        backLabel="На главную"
        className="bg-(--tgui--bg_color)"
      />
    )
  }

  const titleMeta = film != null ? (
    <>
      <OscarReleaseYearRow
        label={releaseYearLabel(film.year)}
        badges={film.award_badges ?? []}
        releaseYear={film.year}
        variant="inline"
        className="mt-1"
      />
      {weeklyControversyForFilm != null ? (
        <span
          className="mt-2 inline-flex max-w-full items-center rounded-md border border-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_42%,transparent)] bg-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_12%,transparent)] px-2 py-1 text-[11px] font-semibold text-(--tgui--text_color)"
          title={`Недельный спор: ${weeklyControversyForFilm.title}`}
        >
          Разброс {formatRating(weeklyControversyForFilm.spread)} · {weeklyControversyForFilm.rater_count} друзей
        </span>
      ) : null}
      <details className="group/meta mt-2 rounded-xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_55%,transparent)] px-2.5 py-2">
        <summary className="cursor-pointer text-xs font-semibold text-(--tgui--link_color) marker:content-none">
          <span className="inline-flex items-center gap-1">
            КП · IMDb · жанры · длительность
            <span className="text-(--tgui--hint_color) group-open/meta:hidden">▼</span>
            <span className="hidden text-(--tgui--hint_color) group-open/meta:inline">▲</span>
          </span>
        </summary>
        <div className="mt-2 space-y-2 border-t border-(--tgui--divider_color) pt-2">
          {film.primary_director_kinopoisk_id != null &&
          film.primary_director_name != null &&
          film.primary_director_name.trim() !== '' ? (
            <DirectorChip
              kinopoiskId={film.primary_director_kinopoisk_id}
              name={film.primary_director_name}
              size="md"
            />
          ) : null}
          {film.franchise_key != null && film.franchise_label != null && film.franchise_label.trim() !== '' ? (
            <FranchiseChip franchiseKey={film.franchise_key} label={film.franchise_label} size="md" />
          ) : null}
          <FilmGenreChips genres={film.genres} size="md" />
          <FilmCatalogMetadata
            film={film}
            size="md"
            onTrailerReminder={
              auth.kind === 'ready' && (film.trailer_youtube_url?.trim() ?? '') === ''
                ? () => void handleTrailerReminder()
                : undefined
            }
            trailerReminderBusy={trailerReminderBusy}
            trailerReminderDone={trailerReminderDone}
          />
        </div>
      </details>
    </>
  ) : null

  const watchlistActions =
    auth.kind === 'ready' && film != null ? (
      <>
        {hasMyRatedCard ? (
          <p className="text-sm text-(--tgui--hint_color)">Эта тема уже в ваших оценённых карточках.</p>
        ) : null}
        <FilmDetailActionBar
          primary={
            hasMyRatedCard ? (
              <Link to={`/cards/${encodeURIComponent(String(film.my_card_id))}/edit`} className="no-underline">
                <Button stretched>Изменить оценку</Button>
              </Link>
            ) : (
              <Link
                to={filmRateCardPath(film.id, {
                  myCardId: film.my_card_id,
                  plannedCardId: plannedUserCardId,
                  returnTo: collectionReturnTo,
                })}
                className="no-underline"
              >
                <Button stretched>Оценка и теги</Button>
              </Link>
            )
          }
          onWatchLater={
            hasMyRatedCard
              ? undefined
              : inWatchlist === true
                ? () => void onRemoveFromWatchlist()
                : () => void onAddToWatchlist()
          }
          watchLaterLabel={
            inWatchlist === true ? (removeBusy ? 'Убираем…' : 'Убрать из «Позже»') : quickAdd.busy ? 'Добавляем…' : 'В позже'
          }
          watchLaterDisabled={hasMyRatedCard || quickAdd.busy || removeBusy}
          onShare={() => handleShareFilm()}
        />
        {!hasMyRatedCard && inWatchlist === false && collectionReturnTo == null ? (
          <Link to={`/watchlist/new?filmId=${encodeURIComponent(String(film.id))}`} className="no-underline">
            <Button mode="plain" stretched>
              Добавить с деталями
            </Button>
          </Link>
        ) : null}
        {!hasMyRatedCard && inWatchlist === true && plannedUserCardId != null && plannedUserCardId > 0 ? (
          <Link to={`/cards/${encodeURIComponent(String(plannedUserCardId))}`} className="no-underline">
            <Button mode="plain" stretched>
              Открыть запланированную карточку
            </Button>
          </Link>
        ) : null}
        {hasMyRatedCard ? (
          <Link to={`/cards/${encodeURIComponent(String(film.my_card_id))}`} className="no-underline">
            <Button mode="plain" stretched>
              Открыть мою карточку
            </Button>
          </Link>
        ) : null}
        {watchlistActionErr != null ? (
          <p className="text-sm text-(--tgui--destructive_text_color)">{watchlistActionErr}</p>
        ) : null}
      </>
    ) : null

  return (
    <>
      <TitleCommunityDetailLayout
      headerLabel="Тема в каталоге"
      backHref={collectionReturnTo ?? undefined}
      posterRef={posterRef}
      stickyBar={
        film != null ? (
          <FilmDetailStickyBar
            visible={stickyVisible}
            title={film.title}
            onShare={() => handleShareFilm()}
          />
        ) : null
      }
      loading={loading}
      error={error}
      sectionHeader={film?.title}
      heroVariant="film"
      title={film?.title ?? ''}
      posterUrl={film?.poster_url}
      posterAlt={film?.title}
      titleMeta={titleMeta}
      shortDescription={film?.short_description}
      longDescription={film?.description}
      descExpanded={descExpanded}
      onToggleDescription={() => setDescExpanded((v) => !v)}
      overlapBanner={
        auth.kind === 'ready' && film != null ? (
          <WatchlistOverlapAnchorBanner
            anchor={filmOverlapAnchor}
            enabled={!hasMyRatedCard}
            inViewerWatchlist={inWatchlist}
          />
        ) : null
      }
      watchlistActions={watchlistActions}
      communityRatings={
        <CommunityRatingsList
          items={community}
          loading={communityLoading}
          error={communityErr}
          nextCursor={communityNext}
          moreBusy={communityMoreBusy}
          streakByUserId={streakByUserId}
          onLoadMore={() => void loadMoreCommunity()}
        />
      }
      ready={film != null}
    />

      {film != null ? (
        <div className="mx-auto max-w-md px-4 pb-4">
          <FilmCollectionsStrip items={filmCollectionsQuery.data ?? null} />
        </div>
      ) : null}

      <MicroFunToast
        message={watchlistToast}
        onDismiss={() => {
          setWatchlistToast(null)
          setWatchlistToastActions(undefined)
        }}
        durationMs={watchlistToastActions != null ? 6000 : 3000}
        actions={watchlistToastActions}
      />
    </>
  )
}
