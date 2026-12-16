import { Avatar } from '@telegram-apps/telegram-ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Search } from 'lucide-react'
import { useCallback, useEffect, useMemo, useState } from 'react'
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
import { ListErrorState } from '../components/ui/ListErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { SegmentedControl } from '../components/ui/SegmentedControl'
import { TabEmptyState } from '../components/ui/TabEmptyState'
import { useAuthStatus } from '../auth/useAuthStatus'
import { useCursorInfiniteList } from '../hooks/useCursorInfiniteList'
import { readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { CATALOG_SEARCH_DEBOUNCE_MS } from '../lib/catalogSearchTiming'
import { formatQueryError } from '../lib/formatQueryError'
import { getMyProfile } from '../api/profileApi'
import { profileInitials } from '../lib/profileDisplay'
import { PROFILE_RATED_FILTERS_NATIVE_CONTROL_CLASS } from '../lib/profileRatedCardsFilterOptions'
import { scheduleDeferredPepeDancingPrewarm, useHeaderPepeGifSrc } from '../lib/pepeGif'
import { usePullToRefresh } from '../hooks/usePullToRefresh'

import './SearchPage.css'
import { userPhotoSrc } from '../lib/userPhotoSrc'

type SearchTab = 'cards' | 'people'

const SELECT_CLASS = PROFILE_RATED_FILTERS_NATIVE_CONTROL_CLASS

const TAB_SEGMENTS: Array<{ value: SearchTab; label: string }> = [
  { value: 'cards', label: 'Карточки' },
  { value: 'people', label: 'Люди' },
]

const PERIOD_SEGMENTS: Array<{ value: CatalogFilmsPeriod; label: string }> = [
  { value: 'all_time', label: 'За всё время' },
  { value: 'month', label: 'За месяц' },
]

const SORT_OPTIONS: Array<{ value: CatalogFilmsSort; label: string }> = [
  { value: 'popularity', label: 'Популярные' },
  { value: 'avg_rating', label: 'Высший средний' },
]

function tabFromSearch(searchParams: URLSearchParams): SearchTab {
  const tab = searchParams.get('tab')
  return tab === 'people' ? 'people' : 'cards'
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
    genres: item.genres,
    community_avg_rating: item.community_avg_rating,
    ratings_count: item.ratings_count,
  }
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
      className="flex min-h-[56px] items-center gap-3 border-b border-(--tgui--divider_color) px-1 py-2.5 no-underline text-(--tgui--text_color) last:border-b-0 active:opacity-80"
    >
      <Avatar size={44} src={userPhotoSrc(user.photo_url)} acronym={initials} />
      <div className="min-w-0 flex-1 truncate font-medium">{label}</div>
      <div className="shrink-0 text-right text-sm tabular-nums text-(--tgui--hint_color)">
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

function SearchCardsPanel({
  sort,
  period,
  cardsQuery,
  debouncedCardsQuery,
  onSortChange,
  onPeriodChange,
  onCardsQueryChange,
  viewerId,
}: {
  sort: CatalogFilmsSort
  period: CatalogFilmsPeriod
  cardsQuery: string
  debouncedCardsQuery: string
  onSortChange: (sort: CatalogFilmsSort) => void
  onPeriodChange: (period: CatalogFilmsPeriod) => void
  onCardsQueryChange: (query: string) => void
  viewerId: string | null
}) {
  const catalogQ = debouncedCardsQuery.length >= 2 ? debouncedCardsQuery : undefined

  const filmsQuery = useCursorInfiniteList({
    queryKey: ['catalog-films', sort, period, catalogQ ?? ''] as const,
    queryFn: ({ cursor, limit }) =>
      listCatalogFilms({ sort, period, q: catalogQ, cursor, limit }),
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

  return (
    <div className="flex flex-col gap-4">
      <SegmentedControl
        value={period}
        onChange={onPeriodChange}
        segments={PERIOD_SEGMENTS}
        ariaLabel="Период каталога"
        layout="grid"
        gridColsClassName="grid-cols-2"
        size="sm"
      />

      <label className="block text-xs font-medium text-(--tgui--hint_color)">
        Сортировка
        <select
          className={`${SELECT_CLASS} mt-1`}
          value={sort}
          onChange={(e) => onSortChange(e.currentTarget.value as CatalogFilmsSort)}
          aria-label="Сортировка каталога"
        >
          {SORT_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      </label>

      <SearchField
        id="search-cards-input"
        placeholder="Название фильма…"
        value={cardsQuery}
        onChange={onCardsQueryChange}
      />

      {cardsQuery.trim().length > 0 && cardsQuery.trim().length < 2 ? (
        <p className="px-0.5 text-[12px] text-(--tgui--hint_color)">Ещё один символ — и покажем результаты.</p>
      ) : null}

      {filmsErr != null ? (
        <ListErrorState
          message={filmsErr}
          onRetry={() => {
            void filmsQuery.refetch()
          }}
        />
      ) : null}

      {showFilteredEmpty ? (
        <TabEmptyState
          fallback="Фильмов по этому запросу не нашли — попробуйте другое название."
          userId={viewerId}
          className="rounded-xl bg-[color-mix(in_srgb,var(--tgui--hint_color)_08%,transparent)] px-3 py-4"
        />
      ) : null}

      {filmsErr == null && !showFilteredEmpty ? (
        <CatalogFilmsSection
          films={films}
          isPending={filmsQuery.isPending}
          emptyMessage="Пока нет оценённых фильмов в каталоге"
          hasNextPage={filmsQuery.hasNextPage}
          isFetchingNextPage={filmsQuery.isFetchingNextPage}
          onLoadMore={() => {
            void filmsQuery.fetchNextPage()
          }}
        />
      ) : null}
    </div>
  )
}

function SearchPeoplePanel({ communityHub }: { communityHub?: boolean }) {
  const auth = useAuthStatus()
  const [peopleFilter, setPeopleFilter] = useState('')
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
    return <PageLoadingState className="min-h-[40vh] bg-transparent" />
  }

  if (err != null) {
    return (
      <ListErrorState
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
        <section className="rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] px-3 py-3">
          <h2 className="text-sm font-semibold text-(--tgui--text_color)">Участники</h2>
          <p className="mt-1 text-[13px] leading-snug text-(--tgui--hint_color)">
            Все, кто пользуется Filmony — открытое сообщество без подписок: профили и лента общие для
            всех.
          </p>
        </section>
      ) : null}
      {communityHub ? (
        <SearchField
          id="search-people-filter"
          placeholder="Имя или @ник…"
          value={peopleFilter}
          onChange={setPeopleFilter}
        />
      ) : null}
      {filteredUsers.length === 0 ? (
        <p className="text-sm text-(--tgui--hint_color)">Никого не нашли по этому запросу.</p>
      ) : (
        filteredUsers.map((user) => <CommunityMemberRow key={user.id} user={user} />)
      )}
    </div>
  )
}

export function SearchPage() {
  const auth = useAuthStatus()
  const location = useLocation()
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = tabFromSearch(searchParams)
  const communityHub = searchParams.get('hub') === 'community'
  const queryClient = useQueryClient()

  const initialCardsQuery =
    typeof location.state === 'object' &&
    location.state != null &&
    'cardsQuery' in location.state &&
    typeof (location.state as { cardsQuery?: unknown }).cardsQuery === 'string'
      ? (location.state as { cardsQuery: string }).cardsQuery.trim()
      : ''

  const [cardsQuery, setCardsQuery] = useState(initialCardsQuery)
  const [debouncedCardsQuery, setDebouncedCardsQuery] = useState('')
  const [sort, setSort] = useState<CatalogFilmsSort>('popularity')
  const [period, setPeriod] = useState<CatalogFilmsPeriod>('all_time')
  const [viewerId, setViewerId] = useState<string | null>(() => readMyProfileBundleCache()?.profile.id ?? null)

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

  const setTab = (next: SearchTab) => {
    const nextParams = new URLSearchParams(searchParams)
    if (next === 'cards') {
      nextParams.delete('tab')
    } else {
      nextParams.set('tab', next)
    }
    setSearchParams(nextParams, { replace: true })
  }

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

      <main ref={setPullTarget} className="max-w-full overflow-x-hidden px-4 pb-10 pt-4">
        {pullDistance > 0 || refreshing ? (
          <p className="pointer-events-none mb-2 text-center text-xs text-(--tgui--hint_color)">
            {refreshing ? 'Обновляем…' : 'Потяните, чтобы обновить'}
          </p>
        ) : null}
        <div className="flex flex-col gap-5">
          <SegmentedControl
            value={tab}
            onChange={setTab}
            segments={TAB_SEGMENTS}
            ariaLabel="Раздел поиска"
            layout="grid"
            gridColsClassName="grid-cols-2"
          />

          {tab === 'cards' ? (
            <SearchCardsPanel
              sort={sort}
              period={period}
              cardsQuery={cardsQuery}
              debouncedCardsQuery={debouncedCardsQuery}
              onSortChange={setSort}
              onPeriodChange={setPeriod}
              onCardsQueryChange={setCardsQuery}
              viewerId={viewerId}
            />
          ) : (
            <SearchPeoplePanel communityHub={communityHub} />
          )}
        </div>
      </main>
    </div>
  )
}
