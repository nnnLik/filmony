import type { ProfileCardsSort } from '../../api/profileApi'
import type { ProfileMoviesSegment } from '../../lib/profileMoviesSegment'
import {
  PROFILE_RATED_CARDS_SORT_OPTIONS,
  PROFILE_RATED_FILTERS_NATIVE_CONTROL_CLASS,
} from '../../lib/profileRatedCardsFilterOptions'
import { FilterChipRow } from '../ui/FilterChipRow'

type ProfileLibraryToolbarProps = {
  segment: ProfileMoviesSegment
  onSegmentChange: (segment: ProfileMoviesSegment) => void
  sort: ProfileCardsSort
  onSortChange: (sort: ProfileCardsSort) => void
  showSort: boolean
  className?: string
}

export function ProfileLibraryToolbar({
  segment,
  onSegmentChange,
  sort,
  onSortChange,
  showSort,
  className,
}: ProfileLibraryToolbarProps) {
  return (
    <div className={`flex items-center gap-2 ${className ?? ''}`}>
      <FilterChipRow
        className="min-w-0 flex-1"
        ariaLabel="Библиотека профиля"
        chips={[
          {
            id: 'all',
            label: 'Все',
            selected: segment === 'all',
            onClick: () => onSegmentChange('all'),
          },
          {
            id: 'rated',
            label: 'Оценённые',
            selected: segment === 'rated',
            onClick: () => onSegmentChange('rated'),
          },
          {
            id: 'watchlist',
            label: 'Позже',
            selected: segment === 'watchlist',
            onClick: () => onSegmentChange('watchlist'),
          },
        ]}
      />
      {showSort ? (
        <select
          className={`${PROFILE_RATED_FILTERS_NATIVE_CONTROL_CLASS} w-auto max-w-38 shrink-0 py-1.5 text-xs`}
          value={sort}
          onChange={(e) => onSortChange(e.currentTarget.value as ProfileCardsSort)}
          aria-label="Сортировка карточек"
        >
          {PROFILE_RATED_CARDS_SORT_OPTIONS.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      ) : null}
    </div>
  )
}
