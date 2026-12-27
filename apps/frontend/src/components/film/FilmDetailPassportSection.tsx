import { DirectorChip } from '../films/DirectorChip'
import { FranchiseChip } from '../films/FranchiseChip'
import { FilmGenreChips } from '../films/FilmGenreChips'
import {
  FilmCatalogMetadata,
  type FilmMetadataFields,
} from '../films/FilmCatalogMetadata'
import { FilmPassportInline } from '../films/FilmPassportInline'
import type { FilmCatalogMetadataSize, FilmCatalogMetadataVariant } from '../../lib/filmCatalogMetadataDisplay'
import { hasFilmPassportData } from '../../lib/filmPassportDisplay'

export type FilmDetailPassportSectionProps = {
  genres?: string[] | null
  directorKinopoiskId?: number | null
  directorName?: string | null
  franchiseKey?: string | null
  franchiseLabel?: string | null
  film: FilmMetadataFields
  size?: FilmCatalogMetadataSize
  catalogVariant?: FilmCatalogMetadataVariant
  onTrailerReminder?: () => void
  trailerReminderBusy?: boolean
  trailerReminderDone?: boolean
  className?: string
}

export function FilmDetailPassportSection({
  genres,
  directorKinopoiskId,
  directorName,
  franchiseKey,
  franchiseLabel,
  film,
  size = 'md',
  catalogVariant = 'full',
  onTrailerReminder,
  trailerReminderBusy = false,
  trailerReminderDone = false,
  className = '',
}: FilmDetailPassportSectionProps) {
  const directorVisible =
    directorKinopoiskId != null && directorName != null && directorName.trim() !== ''
  const franchiseVisible =
    franchiseKey != null && franchiseLabel != null && franchiseLabel.trim() !== ''
  const showCollapsedPreview =
    hasFilmPassportData(film) || (film.trailer_youtube_url?.trim() ?? '') !== ''

  return (
    <details
      className={`group/passport w-full rounded-xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_55%,transparent)] px-3 py-2 ${className}`.trim()}
    >
      <summary className="cursor-pointer list-none marker:content-none [&::-webkit-details-marker]:hidden">
        <span className="block text-[11px] font-semibold text-(--tgui--link_color) group-open/passport:hidden">
          {showCollapsedPreview ? (
            <FilmPassportInline
              filmLength={film.film_length}
              ratingAgeLimits={film.rating_age_limits}
              ratingKinopoisk={film.rating_kinopoisk}
              ratingImdb={film.rating_imdb}
              trailerYoutubeUrl={film.trailer_youtube_url}
              showTrailerPlaceholder={false}
              size={size}
              variant={catalogVariant}
              className="pointer-events-none font-normal"
            />
          ) : (
            'Жанры и паспорт'
          )}
        </span>
        <span className="hidden text-[11px] font-semibold text-(--tgui--link_color) group-open/passport:block">
          Жанры и паспорт
        </span>
      </summary>
      <div className="mt-2 space-y-2 border-t border-(--tgui--divider_color) pt-2">
        {directorVisible ? (
          <DirectorChip
            kinopoiskId={directorKinopoiskId}
            name={directorName}
            size={size}
            className="max-w-full min-w-0"
          />
        ) : null}
        {franchiseVisible ? (
          <FranchiseChip
            franchiseKey={franchiseKey}
            label={franchiseLabel}
            size={size}
            className="max-w-full min-w-0"
          />
        ) : null}
        <FilmGenreChips genres={genres ?? []} size={size} />
        <FilmCatalogMetadata
          film={film}
          size={size}
          variant={catalogVariant}
          onTrailerReminder={onTrailerReminder}
          trailerReminderBusy={trailerReminderBusy}
          trailerReminderDone={trailerReminderDone}
        />
      </div>
    </details>
  )
}
