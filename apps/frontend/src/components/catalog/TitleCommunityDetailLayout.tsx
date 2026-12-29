import { Section, Title } from '@telegram-apps/telegram-ui'
import { useCallback, useRef, type CSSProperties, type ReactNode, type RefObject } from 'react'

import { usePosterParallax } from '../../hooks/usePosterParallax'

import { CatalogPageShell } from '../layout/CatalogPageShell'
import { PageErrorState } from '../ui/PageErrorState'
import { PosterImage } from '../ui/PosterImage'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'

export type TitleCommunityHeroVariant = 'film' | 'catalog'

export type TitleCommunityDetailLayoutProps = {
  headerLabel: string
  backHref?: string
  loading: boolean
  error: string | null
  sectionHeader?: string
  heroVariant: TitleCommunityHeroVariant
  title: string
  posterUrl?: string | null
  posterAlt?: string
  posterViewTransitionName?: string
  titleMeta?: ReactNode
  passportSection?: ReactNode
  shortDescription?: string | null
  longDescription?: string | null
  descExpanded: boolean
  onToggleDescription: () => void
  overlapPlacement?: 'above-section' | 'below-description'
  overlapBanner?: ReactNode
  watchlistActions?: ReactNode
  communityRatings: ReactNode
  ready?: boolean
  /** Film hero: ref on poster container for sticky-bar scroll threshold. */
  posterRef?: RefObject<HTMLDivElement | null>
  /** Shown when scroll passes poster (film detail). */
  stickyBar?: ReactNode
  /** Optional palette wash on film hero root (film detail). */
  filmHeroRootStyle?: CSSProperties
  /** Optional palette wash on poster container (film detail). */
  posterContainerStyle?: CSSProperties
}

function posterSrc(url: string | null | undefined, resolveMedia: boolean): string | undefined {
  const trimmed = url?.trim()
  if (trimmed == null || trimmed === '') return undefined
  if (!resolveMedia) return trimmed
  return resolveApiMediaUrl(trimmed) ?? trimmed
}

function DescriptionBlock({
  shortDescription,
  longDescription,
  descExpanded,
  onToggleDescription,
  expandThreshold,
  expandLabel,
  collapseLabel,
}: {
  shortDescription?: string | null
  longDescription?: string | null
  descExpanded: boolean
  onToggleDescription: () => void
  expandThreshold: number
  expandLabel: string
  collapseLabel: string
}) {
  const shortText = shortDescription?.trim() ?? ''
  const longText = longDescription?.trim() ?? ''
  if (shortText === '' && longText === '') return null

  return (
    <div className="mt-4 border-t border-(--tgui--divider_color) pt-4">
      {shortText !== '' ? (
        <p className="text-[14px] leading-relaxed text-(--tgui--text_color)">{shortText}</p>
      ) : null}
      {longText !== '' && longText !== shortText ? (
        <div className={shortText !== '' ? 'mt-3' : ''}>
          <p
            className={`text-[14px] leading-relaxed text-(--tgui--text_color) ${
              !descExpanded ? 'line-clamp-6' : ''
            }`}
          >
            {longText}
          </p>
          {longText.length > expandThreshold ? (
            <button
              type="button"
              className="mt-2 text-sm font-medium text-(--tgui--link_color)"
              onClick={onToggleDescription}
            >
              {descExpanded ? collapseLabel : expandLabel}
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}

function FilmHero({
  title,
  posterUrl,
  posterAlt,
  posterViewTransitionName,
  titleMeta,
  passportSection,
  shortDescription,
  longDescription,
  descExpanded,
  onToggleDescription,
  overlapBanner,
  watchlistActions,
  posterRef,
  filmHeroRootStyle,
  posterContainerStyle,
}: Pick<
  TitleCommunityDetailLayoutProps,
  | 'title'
  | 'posterUrl'
  | 'posterAlt'
  | 'posterViewTransitionName'
  | 'titleMeta'
  | 'passportSection'
  | 'posterRef'
  | 'shortDescription'
  | 'longDescription'
  | 'descExpanded'
  | 'onToggleDescription'
  | 'overlapBanner'
  | 'watchlistActions'
  | 'filmHeroRootStyle'
  | 'posterContainerStyle'
>) {
  const src = posterSrc(posterUrl, false)
  const posterParallaxRef = useRef<HTMLDivElement>(null)
  usePosterParallax(posterParallaxRef, src != null)

  const setPosterContainerRef = useCallback(
    (node: HTMLDivElement | null) => {
      posterParallaxRef.current = node
      if (posterRef != null) {
        posterRef.current = node
      }
    },
    [posterRef],
  )

  return (
    <div className="space-y-3 p-3" style={filmHeroRootStyle}>
      <div className="flex gap-3">
        <div
          ref={setPosterContainerRef}
          className="h-40 w-28 shrink-0 overflow-hidden rounded-xl bg-(--tgui--secondary_bg_color)"
          style={posterContainerStyle}
        >
          {src != null ? (
            <PosterImage
              src={src}
              alt={posterAlt ?? title}
              className="filmony-poster-parallax size-full h-full"
              style={
                posterViewTransitionName != null && posterViewTransitionName !== ''
                  ? { viewTransitionName: posterViewTransitionName }
                  : undefined
              }
            />
          ) : null}
        </div>
        <div className="min-w-0 flex-1">
          <Title level="3" weight="2">
            {title}
          </Title>
          {titleMeta}
        </div>
      </div>

      {passportSection}

      <DescriptionBlock
        shortDescription={shortDescription}
        longDescription={longDescription}
        descExpanded={descExpanded}
        onToggleDescription={onToggleDescription}
        expandThreshold={320}
        expandLabel="Полное описание"
        collapseLabel="Свернуть описание"
      />

      {overlapBanner != null || watchlistActions != null ? (
        <div className="mt-6 flex flex-col gap-2">
          {overlapBanner}
          {watchlistActions}
        </div>
      ) : null}
    </div>
  )
}

function CatalogHero({
  title,
  posterUrl,
  shortDescription,
  longDescription,
  descExpanded,
  onToggleDescription,
  watchlistActions,
}: Pick<
  TitleCommunityDetailLayoutProps,
  | 'title'
  | 'posterUrl'
  | 'shortDescription'
  | 'longDescription'
  | 'descExpanded'
  | 'onToggleDescription'
  | 'watchlistActions'
>) {
  const src = posterSrc(posterUrl, true)
  const longText = longDescription?.trim() ?? ''

  return (
    <div className="flex flex-col gap-4 p-3">
      {src != null ? (
        <div className="mx-auto max-h-72 w-48 max-w-full">
          <PosterImage src={src} alt="" className="size-full rounded-xl" />
        </div>
      ) : null}
      <div>
        <Title level="2" weight="2">
          {title}
        </Title>
        {shortDescription?.trim() ? (
          <p className="mt-2 text-[14px] leading-relaxed text-(--tgui--hint_color)">
            {shortDescription.trim()}
          </p>
        ) : null}
        {longText !== '' && longText !== (shortDescription?.trim() ?? '') ? (
          <div className="mt-2">
            <p
              className={
                descExpanded
                  ? 'text-[14px] leading-relaxed text-(--tgui--text_color)'
                  : 'line-clamp-4 text-[14px] leading-relaxed text-(--tgui--text_color)'
              }
            >
              {longText}
            </p>
            {longText.length > 200 ? (
              <button
                type="button"
                className="mt-1 text-xs font-medium text-(--tgui--link_color)"
                onClick={onToggleDescription}
              >
                {descExpanded ? 'Свернуть' : 'Показать полностью'}
              </button>
            ) : null}
          </div>
        ) : null}
      </div>

      {watchlistActions != null ? <div className="flex flex-col gap-2">{watchlistActions}</div> : null}
    </div>
  )
}

export function TitleCommunityDetailLayout({
  headerLabel,
  backHref,
  loading,
  error,
  sectionHeader,
  heroVariant,
  title,
  posterUrl,
  posterAlt,
  posterViewTransitionName,
  titleMeta,
  passportSection,
  shortDescription,
  longDescription,
  descExpanded,
  onToggleDescription,
  overlapPlacement = 'below-description',
  overlapBanner,
  watchlistActions,
  communityRatings,
  ready = true,
  posterRef,
  stickyBar,
  filmHeroRootStyle,
  posterContainerStyle,
}: TitleCommunityDetailLayoutProps) {
  const showContent = !loading && error == null && ready

  return (
    <CatalogPageShell
      headerTitle={headerLabel}
      backHref={backHref}
      mainClassName="mx-auto max-w-md space-y-4 px-4 pt-4"
    >
      {!loading && error != null ? (
        <PageErrorState message={error} backHref="/" backLabel="На главную" className="min-h-0 py-6" />
      ) : null}
      {showContent ? (
        <>
          {overlapPlacement === 'above-section' && overlapBanner != null ? overlapBanner : null}
          {heroVariant === 'film' && stickyBar != null ? stickyBar : null}

          <Section header={sectionHeader}>
            {heroVariant === 'film' ? (
              <FilmHero
                title={title}
                posterUrl={posterUrl}
                posterAlt={posterAlt}
                posterViewTransitionName={posterViewTransitionName}
                titleMeta={titleMeta}
                passportSection={passportSection}
                posterRef={posterRef}
                shortDescription={shortDescription}
                longDescription={longDescription}
                descExpanded={descExpanded}
                onToggleDescription={onToggleDescription}
                overlapBanner={overlapPlacement === 'below-description' ? overlapBanner : undefined}
                watchlistActions={watchlistActions}
                filmHeroRootStyle={filmHeroRootStyle}
                posterContainerStyle={posterContainerStyle}
              />
            ) : (
              <CatalogHero
                title={title}
                posterUrl={posterUrl}
                shortDescription={shortDescription}
                longDescription={longDescription}
                descExpanded={descExpanded}
                onToggleDescription={onToggleDescription}
                watchlistActions={watchlistActions}
              />
            )}
          </Section>

          <Section header="Друзья оценили">{communityRatings}</Section>
        </>
      ) : null}
    </CatalogPageShell>
  )
}
