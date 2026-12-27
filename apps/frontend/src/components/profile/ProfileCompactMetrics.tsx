type MetricItem = {
  key: string
  value: number | undefined
  label: string
  onClick?: () => void
}

function shownCount(value: number | undefined): string {
  return typeof value === 'number' ? String(value) : '0'
}

const TILE_CLASS =
  'flex min-h-[4.25rem] flex-col items-start justify-center rounded-xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_90%,transparent)] px-3 py-2.5 text-left outline-none transition-opacity active:opacity-80 focus-visible:ring-2 focus-visible:ring-(--tgui--link_color) disabled:cursor-default'

function MetricTile({ item }: { item: MetricItem }) {
  const body = (
    <>
      <span className="text-lg font-bold text-(--tgui--text_color) tabular-nums">{shownCount(item.value)}</span>
      <span className="mt-0.5 text-[11px] font-medium text-(--tgui--hint_color)">{item.label}</span>
    </>
  )

  if (item.onClick != null) {
    return (
      <button
        type="button"
        className={TILE_CLASS}
        onClick={item.onClick}
        aria-label={`${item.label}: ${shownCount(item.value)}`}
      >
        {body}
      </button>
    )
  }

  return (
    <div className={TILE_CLASS} aria-label={`${item.label}: ${shownCount(item.value)}`}>
      {body}
    </div>
  )
}

export type ProfileCompactMetricsProps = {
  cards_count?: number
  watchlist_count?: number
  favorites_count?: number
  onRatedClick?: () => void
  onWatchlistClick?: () => void
  onFavoritesClick?: () => void
}

export function ProfileCompactMetrics({
  cards_count,
  watchlist_count,
  favorites_count,
  onRatedClick,
  onWatchlistClick,
  onFavoritesClick,
}: ProfileCompactMetricsProps) {
  const libraryItems: MetricItem[] = [
    { key: 'rated', value: cards_count, label: 'Оценено', onClick: onRatedClick },
    { key: 'later', value: watchlist_count, label: 'Позже', onClick: onWatchlistClick },
    { key: 'favorites', value: favorites_count, label: 'Любимые', onClick: onFavoritesClick },
  ]

  return (
    <div className="mt-3 grid grid-cols-3 gap-2" role="list" aria-label="Сводка профиля">
      {libraryItems.map((item) => (
        <div key={item.key} role="listitem">
          <MetricTile item={item} />
        </div>
      ))}
    </div>
  )
}
