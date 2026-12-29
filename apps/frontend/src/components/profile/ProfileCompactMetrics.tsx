type MetricItem = {
  key: string
  value: number | undefined
  label: string
  onClick?: () => void
}

function shownCount(value: number | undefined): string {
  return typeof value === 'number' ? String(value) : '0'
}

function MetricCell({ item }: { item: MetricItem }) {
  const body = (
    <>
      <span className="text-base font-bold text-(--tgui--text_color) tabular-nums">{shownCount(item.value)}</span>
      <span className="text-[11px] font-medium text-(--filmony-muted,#a8bdd0)">{item.label}</span>
    </>
  )

  if (item.onClick != null) {
    return (
      <button
        type="button"
        className="flex flex-col items-center justify-center gap-0.5 px-1 py-2.5 text-center transition-opacity outline-none focus-visible:ring-2 focus-visible:ring-(--tgui--link_color) focus-visible:ring-inset active:opacity-80"
        onClick={item.onClick}
        aria-label={`${item.label}: ${shownCount(item.value)}`}
      >
        {body}
      </button>
    )
  }

  return (
    <div
      className="flex flex-col items-center justify-center gap-0.5 px-1 py-2.5 text-center"
      aria-label={`${item.label}: ${shownCount(item.value)}`}
    >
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
  className?: string
}

export function ProfileCompactMetrics({
  cards_count,
  watchlist_count,
  favorites_count,
  onRatedClick,
  onWatchlistClick,
  onFavoritesClick,
  className = '',
}: ProfileCompactMetricsProps) {
  const libraryItems: MetricItem[] = [
    { key: 'rated', value: cards_count, label: 'Оценено', onClick: onRatedClick },
    { key: 'later', value: watchlist_count, label: 'Позже', onClick: onWatchlistClick },
    { key: 'favorites', value: favorites_count, label: 'Любимые', onClick: onFavoritesClick },
  ]

  return (
    <div
      className={`grid grid-cols-3 divide-x divide-(--tgui--divider_color) overflow-hidden rounded-xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_90%,transparent)] ${className}`.trim()}
      role="list"
      aria-label="Сводка профиля"
    >
      {libraryItems.map((item) => (
        <div key={item.key} role="listitem" className="min-w-0">
          <MetricCell item={item} />
        </div>
      ))}
    </div>
  )
}
