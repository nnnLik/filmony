import { Avatar } from '@telegram-apps/telegram-ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Search } from 'lucide-react'
import { useCallback, useEffect, useMemo, useState, type CSSProperties } from 'react'

function searchListItemEnterStyle(index: number): CSSProperties {
  return { '--motion-enter-delay': `${Math.min(index, 7) * 40}ms` } as CSSProperties
}
import { Link, useLocation, useSearchParams } from 'react-router'

import {
  listCatalogFilms,
  type CatalogFilmItem,
  type CatalogFilmsPeriod,
  type CatalogFilmsSort,
} from '../api/catalogApi'
import { listCommunityMembers, type SearchUserItem } from '../api/searchApi'
import { ApiError, formatApiDetail } from '../api/client'
import { CatalogFilmsSection } from '../components/catalog/CatalogFilmsSection'
import type { CatalogRatedFilm } from '../components/catalog/CatalogRatedFilmRow'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { FilterChipRow } from '../components/ui/FilterChipRow'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/states'
import { copy } from '../lib/copy/ru'
import { useMicroFunLine } from '../lib/microFun'
import { useAuthStatus } from '../auth/useAuthStatus'
import { useCursorInfiniteList } from '../hooks/useCursorInfiniteList'
import { readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { CATALOG_SEARCH_DEBOUNCE_MS } from '../lib/catalogSearchTiming'
import { formatQueryError } from '../lib/formatQueryError'
import { getMyProfile } from '../api/profileApi'
import { profileInitials } from '../lib/profileDisplay'
import {
  applyCatalogSearchFiltersToSearchParams,
  parseCatalogSearchFilters,
  type CatalogSearchFiltersState,
} from '../lib/catalogSearchFilters'
import { scheduleDeferredPepeDancingPrewarm, useHeaderPepeGifSrc } from '../lib/pepeGif'
import { usePullToRefresh } from '../hooks/usePullToRefresh'
import { useNativeBackButton } from '../lib/telegram/nativeControls'
import { MoodPicker } from '../components/mood/MoodPicker'
import type { MoodKey } from '../lib/mood/moodGenres'
import '../components/mood/MoodPicker.css'

import './SearchPage.css'
import { userPhotoSrc } from '../lib/userPhotoSrc'

const PERIOD_LABELS: Record<CatalogFilmsPeriod, string> = {
  all_time: 'За всё время',
  month: 'За месяц',
}

const SORT_LABELS: Record<CatalogFilmsSort, string> = {
  popularity: 'Популярные',
  avg_rating: 'Высший средний',
}

function userListLabel(u: SearchUserItem): string {
  if (u.display_name?.trim()) {
    return u.display_name.trim()
  }
  if (u.username?.trim()) {
    return `@${u.username.trim()}`
  }
  return `@${u.profile_slug}`
}

function toCatalogRatedFilm(item: CatalogFilmItem): CatalogRatedFilm {
  return {
    film_id: item.film_id,
    title: item.title,
    year: item.year,
    poster_url: item.poster_url,
    palette_dominant: item.palette_dominant,
    palette_accent: item.palette_accent,
    palette_muted: item.palette_muted,
    genres: item.genres,
    community_avg_rating: item.community_avg_rating,
    ratings_count: item.ratings_count,
    following_raters_preview: item.following_raters_preview,
  }
}

function CommunityMembersSkeleton() {
  return (
    <div className="flex flex-col" aria-hidden>
      {Array.from({ length: 6 }, (_, i) => (
        <div
          key={i}
          className="flex min-h-14 animate-pulse items-center gap-3 border-b border-(--tgui--divider_color) px-1 py-2.5 last:border-b-0"
        >
          <div className="size-11 shrink-0 rounded-full bg-[color-mix(in_srgb,var(--tgui--hint_color)_14%,transparent)]" />
          <div className="h-4 min-w-0 flex-1 rounded bg-[color-mix(in_srgb,var(--tgui--hint_color)_12%,transparent)]" />
          <div className="h-4 w-14 shrink-0 rounded bg-[color-mix(in_srgb,var(--tgui--hint_color)_10%,transparent)]" />
        </div>
      ))}
    </div>
  )
}

function CommunityMemberRow({ user }: { user: SearchUserItem }) {
  const label = userListLabel(user)
  const initials = profileInitials({
    display_name: user.display_name,
    first_name: null,
    username: user.username,
  })
  const cardsCount = user.movie_cards_count ?? 0
  return (
    <Link
      to={`/u/${encodeURIComponent(user.id)}`}
      className="flex min-h-14 items-center gap-3 border-b border-(--tgui--divider_color) px-1 py-2.5 text-(--tgui--text_color) no-underline last:border-b-0 active:opacity-80"
    >
      <Avatar size={44} src={userPhotoSrc(user.photo_url)} acronym={initials} />
      <div className="min-w-0 flex-1 truncate font-medium">{label}</div>
      <div className="shrink-0 text-right text-sm text-(--tgui--hint_color) tabular-nums">
        <span className="font-semibold text-(--tgui--text_color)">{cardsCount}</span>
        <span className="ml-1">карт.</span>
      </div>
    </Link>
  )
}

function SearchTitleRow() {
  const headerPepeSrc = useHeaderPepeGifSrc()
  return (
    <div className="flex min-w-0 items-center gap-1.5">
      <h1 className="min-w-0 shrink truncate bg-linear-to-r from-(--filmony-mint,#5eead4) via-(--filmony-text,#e8f0f7) to-(--filmony-amber,#e8b86d) bg-clip-text text-lg font-semibold tracking-tight text-transparent">
        Поиск
      </h1>
      <img
        className="search-page__title-pepe"
        src={headerPepeSrc}
        alt=""
        width={28}
        height={28}
        decoding="async"
        aria-hidden
      />
    </div>
  )
}

function SearchField({
  id,
  placeholder,
  value,
  onChange,
}: {
  id: string
  placeholder: string
  value: string
  onChange: (value: string) => void
}) {
  return (
    <div>
      <label htmlFor={id} className="sr-only">
        {placeholder}
      </label>
      <div className="flex items-center gap-2.5 rounded-2xl border border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_24%,var(--tgui--divider_color))] bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] px-3.5 py-2.5 shadow-[inset_0_1px_0_rgba(255,255,255,.05)] transition-[border-color,box-shadow] duration-200 focus-within:border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_45%,transparent)] focus-within:shadow-[0_0_0_3px_color-mix(in_srgb,var(--filmony-mint,#5eead4)_12%,transparent)]">
        <Search
          className="pointer-events-none size-5 shrink-0 text-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_75%,var(--tgui--hint_color))]"
          strokeWidth={2}
          aria-hidden
        />
        <input
          id={id}
          type="search"
          name="q"
          enterKeyHint="search"
          autoComplete="off"
          autoCorrect="off"
          spellCheck={false}
          placeholder={placeholder}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          className="min-w-0 flex-1 border-0 bg-transparent py-0.5 text-[16px] text-(--tgui--text_color) outline-none placeholder:text-(--tgui--hint_color)"
        />
      </div>
    </div>
  )
}

function SearchCardsEmpty({
  viewerId,
  className,
}: {
  viewerId: string | null
  className?: string
}) {
  const line = useMicroFunLine('search_cards_empty', copy.states.empty.search, viewerId)
  return (
    <EmptyState
      title={copy.states.empty.search}
      description={line}
      action={{ label: copy.search.createCard, href: '/cards/new' }}
      className={className}
    />
  )
}

function SearchCardsPanel({
  filters,
  debouncedQ,
  viewerId,
}: {
  filters: CatalogSearchFiltersState
  debouncedQ: string
  viewerId: string | null
}) {
  const catalogQ = debouncedQ.length >= 2 ? debouncedQ : undefined
  const emptyBrowse = catalogQ == null

  const filmsQuery = useCursorInfiniteList({
    queryKey: [
      'catalog-films',
      filters.sort,
      filters.period,
      catalogQ ?? '',
      filters.minFollowingRating ?? '',
      filters.inViewerCollections ? '1' : '0',
    ] as const,
    queryFn: ({ cursor, limit }) =>
      listCatalogFilms({
        sort: filters.sort,
        period: filters.period,
        q: catalogQ,
        cursor,
        limit,
        minFollowingRating: filters.minFollowingRating,
        inViewerCollections: filters.inViewerCollections,
      }),
    enabled: true,
    limit: 20,
  })

  const films = useMemo(
    () => filmsQuery.items.map(toCatalogRatedFilm),
    [filmsQuery.items],
  )

  const filmsErr = formatQueryError(filmsQuery.error, 'Не удалось загрузить каталог фильмов')
  const showFilteredEmpty =
    catalogQ != null && filmsQuery.isSuccess && films.length === 0 && !filmsQuery.isFetching
  const showListLoading = filmsErr == null && filmsQuery.isPending && films.length === 0
  const showCatalogEmpty =
    filmsErr == null &&
    !filmsQuery.isPending &&
    filmsQuery.isSuccess &&
    films.length === 0 &&
    !showFilteredEmpty

  return (
    <div className="flex flex-col gap-4">
      {filters.q.trim().length > 0 && filters.q.trim().length < 2 ? (
        <p className="px-0.5 text-[12px] text-(--tgui--hint_color)">Ещё один символ — и покажем результаты.</p>
      ) : null}

      {filmsErr != null ? (
        <ErrorState
          message={filmsErr}
          onRetry={() => {
            void filmsQuery.refetch()
          }}
        />
      ) : null}

      {showListLoading ? (
        <LoadingState rows={4} layout="list" aria-label={copy.common.loading} />
      ) : null}

      {showFilteredEmpty ? (
        <SearchCardsEmpty
          viewerId={viewerId}
          className="rounded-xl bg-[color-mix(in_srgb,var(--tgui--hint_color)_08%,transparent)] px-3 py-4"
        />
      ) : null}

      {showCatalogEmpty ? <EmptyState title={copy.states.empty.searchCatalog} /> : null}

      {filmsErr == null && !showFilteredEmpty && !showListLoading && !showCatalogEmpty ? (
        <CatalogFilmsSection
          films={films}
          isPending={false}
          emptyMessage={copy.states.empty.searchCatalog}
          sectionHeader={emptyBrowse ? 'Популярно у друзей' : 'Результаты поиска'}
          hasNextPage={filmsQuery.hasNextPage}
          isFetchingNextPage={filmsQuery.isFetchingNextPage}
          enableWatchlistLongPress
          motionEnterList
          onLoadMore={() => {
            void filmsQuery.fetchNextPage()
          }}
        />
      ) : null}
    </div>
  )
}

function SearchPeoplePanel({
  communityHub,
  peopleFilter = '',
}: {
  communityHub?: boolean
  peopleFilter?: string
}) {
  const auth = useAuthStatus()
  const membersQuery = useQuery({
    queryKey: ['community-members'],
    queryFn: listCommunityMembers,
    enabled: auth.kind === 'ready',
    staleTime: 60_000,
  })

  const err =
    membersQuery.isError && membersQuery.error instanceof ApiError
      ? formatApiDetail(membersQuery.error.detail)
      : membersQuery.isError
        ? 'Не удалось загрузить список'
        : null

  const users = useMemo(() => membersQuery.data?.items ?? [], [membersQuery.data?.items])
  const filteredUsers = useMemo(() => {
    if (!communityHub || peopleFilter.trim() === '') {
      return users
    }
    const q = peopleFilter.trim().toLowerCase()
    return users.filter((user) => {
      const label = userListLabel(user).toLowerCase()
      const slug = user.profile_slug.toLowerCase()
      return label.includes(q) || slug.includes(q)
    })
  }, [communityHub, peopleFilter, users])

  if (membersQuery.isPending) {
    return <CommunityMembersSkeleton />
  }

  if (err != null) {
    return (
      <ErrorState
        message={err}
        onRetry={() => {
          void membersQuery.refetch()
        }}
      />
    )
  }

  if (users.length === 0) {
    return <p className="text-sm text-(--tgui--hint_color)">Пока никого нет.</p>
  }

  return (
    <div className="flex flex-col gap-3">
      {communityHub ? (
        <section className="rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] p-3">
          <h2 className="text-sm font-semibold text-(--tgui--text_color)">Участники</h2>
          <p className="mt-1 text-[13px] leading-snug text-(--tgui--hint_color)">
            Все, кто пользуется Filmony — открытое сообщество без подписок: профили и лента общие для
            всех.
          </p>
        </section>
      ) : null}
      {filteredUsers.length === 0 ? (
        <p className="text-sm text-(--tgui--hint_color)">Никого не нашли по этому запросу.</p>
      ) : (
        filteredUsers.map((user, index) => (
          <div key={user.id} className="motion-enter" style={searchListItemEnterStyle(index)}>
            <CommunityMemberRow user={user} />
          </div>
        ))
      )}
    </div>
  )
}

export function SearchPage() {
  useNativeBackButton(undefined, false)
  const auth = useAuthStatus()
  const location = useLocation()
  const [searchParams, setSearchParams] = useSearchParams()
  const filters = useMemo(() => parseCatalogSearchFilters(searchParams), [searchParams])
  const tab = filters.tab
  const communityHub = searchParams.get('hub') === 'community'
  const queryClient = useQueryClient()
  const [mood, setMood] = useState<MoodKey | null>(null)

  const initialCardsQuery =
    typeof location.state === 'object' &&
    location.state != null &&
    'cardsQuery' in location.state &&
    typeof (location.state as { cardsQuery?: unknown }).cardsQuery === 'string'
      ? (location.state as { cardsQuery: string }).cardsQuery.trim()
      : ''

  const [cardsQuery, setCardsQuery] = useState(() =>
    initialCardsQuery !== '' ? initialCardsQuery : filters.q,
  )
  const [debouncedCardsQuery, setDebouncedCardsQuery] = useState('')
  const [peopleFilter, setPeopleFilter] = useState('')
  const [viewerId, setViewerId] = useState<string | null>(() => readMyProfileBundleCache()?.profile.id ?? null)

  const patchFilters = useCallback(
    (patch: Partial<CatalogSearchFiltersState>) => {
      setSearchParams(
        (prev) =>
          applyCatalogSearchFiltersToSearchParams(prev, {
            ...parseCatalogSearchFilters(prev),
            ...patch,
            q: patch.q ?? cardsQuery,
          }),
        { replace: true },
      )
    },
    [cardsQuery, setSearchParams],
  )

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
    scheduleDeferredPepeDancingPrewarm()
  }, [])

  useEffect(() => {
    const id = window.setTimeout(() => setDebouncedCardsQuery(cardsQuery.trim()), CATALOG_SEARCH_DEBOUNCE_MS)
    return () => window.clearTimeout(id)
  }, [cardsQuery])

  const modeChips = useMemo(
    () => [
      {
        id: 'tab-cards',
        label: 'Карточки',
        selected: tab === 'cards',
        onClick: () => patchFilters({ tab: 'cards' }),
      },
      {
        id: 'tab-people',
        label: 'Люди',
        selected: tab === 'people',
        onClick: () => patchFilters({ tab: 'people' }),
      },
    ],
    [patchFilters, tab],
  )

  const catalogFilterChips = useMemo(
    () => [
      ...modeChips,
      {
        id: 'sort-popularity',
        label: SORT_LABELS.popularity,
        selected: filters.sort === 'popularity',
        onClick: () => patchFilters({ sort: 'popularity' }),
      },
      {
        id: 'sort-avg',
        label: SORT_LABELS.avg_rating,
        selected: filters.sort === 'avg_rating',
        onClick: () => patchFilters({ sort: 'avg_rating' }),
      },
      {
        id: 'period-all',
        label: PERIOD_LABELS.all_time,
        selected: filters.period === 'all_time',
        onClick: () => patchFilters({ period: 'all_time' }),
      },
      {
        id: 'period-month',
        label: PERIOD_LABELS.month,
        selected: filters.period === 'month',
        onClick: () => patchFilters({ period: 'month' }),
      },
      {
        id: 'min-following-8',
        label: '8+ у друзей',
        selected: filters.minFollowingRating === 8,
        onClick: () =>
          patchFilters({
            minFollowingRating: filters.minFollowingRating === 8 ? null : 8,
          }),
      },
      {
        id: 'in-collections',
        label: 'В моих списках',
        selected: filters.inViewerCollections,
        onClick: () => patchFilters({ inViewerCollections: !filters.inViewerCollections }),
      },
    ],
    [filters.inViewerCollections, filters.minFollowingRating, filters.period, filters.sort, modeChips, patchFilters],
  )

  const headerSubtitle =
    tab === 'cards'
      ? 'Каталог фильмов сообщества'
      : communityHub
        ? 'Все участники Filmony — открытое сообщество'
        : 'Участники Filmony'

  const handlePullRefresh = useCallback(async () => {
    if (tab === 'people') {
      await queryClient.invalidateQueries({ queryKey: ['community-members'] })
    } else {
      await queryClient.invalidateQueries({ queryKey: ['catalog-films'] })
    }
  }, [queryClient, tab])

  const { setPullTarget, pullDistance, refreshing } = usePullToRefresh({
    onRefresh: handlePullRefresh,
    disabled: auth.kind !== 'ready',
  })

  if (auth.kind === 'loading') {
    return <PageLoadingState authPending className="min-h-full bg-(--tgui--bg_color)" />
  }

  if (auth.kind !== 'ready') {
    return (
      <div className="min-h-full">
        <header className="sticky top-0 z-20 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] backdrop-blur-md">
          <div className="px-4 py-3">
            <SearchTitleRow />
          </div>
        </header>
        <main className="px-4 pt-4">
          <p className="text-sm text-(--tgui--hint_color)">Войдите в приложение, чтобы пользоваться поиском.</p>
        </main>
      </div>
    )
  }

  return (
    <div className="min-h-full">
      <header className="sticky top-0 z-20 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] backdrop-blur-md">
        <div className="px-4 py-3">
          <SearchTitleRow />
          <p className="mt-1 text-[13px] leading-snug text-(--tgui--hint_color)">{headerSubtitle}</p>
        </div>
      </header>

      <main ref={setPullTarget} className="max-w-full min-w-0 overflow-x-hidden p-4">
        {pullDistance > 0 || refreshing ? (
          <p className="pointer-events-none mb-2 text-center text-xs text-(--tgui--hint_color)">
            {refreshing ? 'Обновляем…' : 'Потяните, чтобы обновить'}
          </p>
        ) : null}
        <div className="flex min-w-0 max-w-full flex-col gap-5">
          {tab === 'cards' ? (
            <>
              {cardsQuery.trim() === '' ? <MoodPicker mood={mood} onMoodChange={setMood} /> : null}
              <SearchField
                id="search-cards-input"
                placeholder="Название фильма…"
                value={cardsQuery}
                onChange={(q) => {
                  setCardsQuery(q)
                  patchFilters({ q })
                }}
              />
              <FilterChipRow ariaLabel="Поиск и фильтры каталога" chips={catalogFilterChips} />
              <SearchCardsPanel
                filters={{ ...filters, q: cardsQuery }}
                debouncedQ={debouncedCardsQuery}
                viewerId={viewerId}
              />
            </>
          ) : (
            <>
              {communityHub ? (
                <SearchField
                  id="search-people-filter"
                  placeholder="Имя или @ник…"
                  value={peopleFilter}
                  onChange={setPeopleFilter}
                />
              ) : null}
              <FilterChipRow ariaLabel="Режим поиска" chips={modeChips} />
              <SearchPeoplePanel communityHub={communityHub} peopleFilter={peopleFilter} />
            </>
          )}
        </div>
      </main>
    </div>
  )
}
