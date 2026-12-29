import { Avatar, Title } from '@telegram-apps/telegram-ui'
import { Music } from 'lucide-react'
import {
  memo,
  useCallback,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type MouseEventHandler,
} from 'react'
import { Link, useNavigate } from 'react-router'

import type { FeedMovieCard, MovieCardComment, ReactionSummary } from '../../api/profileTypes'
import {
  movieCardPrimaryPoster,
  movieCardPrimaryTitle,
  movieCardReleaseCompactSuffix,
} from '../../lib/movieCardDisplay'
import { MentionProfileLookupProvider } from '../../context/MentionProfileLookupProvider'
import { authorLikeToMentionRow } from '../../lib/mentionProfileLookupUtils'
import { CommentBodyWithReactionTokens } from '../comments/CommentBodyWithReactionTokens'
import { EngagementCommentsChrome } from './EngagementCommentsRow'
import { FeedMovieCardInlineCommentsPanel } from './FeedMovieCardInlineCommentsPanel'
import { hasMeaningfulCardRating } from '../../lib/ratingDisplay'
import { useFeedCardAuthorBadges } from '../../hooks/useFeedCardAuthorBadges'
import { RatingStreakAuthorBadge } from '../streaks/RatingStreakAuthorBadge'
import { FilmGenreChips } from '../films/FilmGenreChips'
import { DirectorChip } from '../films/DirectorChip'
import { FranchiseChip } from '../films/FranchiseChip'
import { CardCategoryChip } from '../cards/CardCategoryChip'
import { ContextTagChip } from '../cards/ContextTagChip'
import { PlannedCardBadge } from '../cards/PlannedCardBadge'
import { ContrarianBadge } from '../gamification/ContrarianBadge'
import { OscarReleaseYearLabel } from '../films/OscarReleaseYearLabel'
import { primaryFilmAwardBadge } from '../../lib/filmAwardBadgeDisplay'
import { FeedRatingRing } from './FeedRatingRing'
import {
  authorLabel,
  COMPANY_SHORT,
  feedCardAuthor,
  MOOD_AFTER_SHORT,
  MOOD_BEFORE_SHORT,
  ratingPalette,
} from './feedCardUtils'
import { FeedExplainabilityChip } from './FeedExplainabilityChip'
import { FeedMetaTagChip } from './FeedMetaTagChip'
import { MovieCardAudioPlayer } from '../cards/MovieCardAudioPlayer'
import { MovieCardRatingAudioVisualizer } from '../cards/MovieCardRatingAudioVisualizer'
import { useFeedCardGlobalAudio } from '../../hooks/useFeedCardGlobalAudio'
import { useFullscreenImageActivator } from '../../hooks/useFullscreenImageActivator'
import { usePosterParallax } from '../../hooks/usePosterParallax'
import { userPhotoSrc } from '../../lib/userPhotoSrc'
import { prefetchFilmDetail, prefetchMovieCardDetail } from '../../lib/detailResourcePrefetch'
import { fromFeedNavigationState } from '../../lib/feedScrollRestore'
import { filmPaletteWash, readFilmPalette } from '../../lib/filmPalette'
import { PosterImage } from '../ui/PosterImage'

export type FeedCardProps = {
  card: FeedMovieCard
  /** Id текущего пользователя из кэша профиля; для подсветки своих карточек */
  viewerUserId?: string | null
  posterFetchPriority?: 'high' | 'low' | 'auto'
  onCommentsState: (
    cardId: number,
    next: { comments_count: number; comments_preview: MovieCardComment[] }
  ) => void
}

function FeedCardComponent({
  card,
  viewerUserId = null,
  posterFetchPriority = 'auto',
  onCommentsState,
}: FeedCardProps) {
  const navigate = useNavigate()
  const primaryPoster = movieCardPrimaryPoster(card)
  const posterParallaxRef = useRef<HTMLDivElement>(null)
  usePosterParallax(posterParallaxRef, Boolean(primaryPoster))
  const [commentsPreviewOpen, setCommentsPreviewOpen] = useState(false)
  const [panelMentionComments, setPanelMentionComments] = useState<MovieCardComment[]>([])
  const [reactionSync, setReactionSync] = useState(() => ({
    cardId: card.id,
    reactions: card.reactions,
  }))
  const [cardReaction, setCardReaction] = useState<ReactionSummary | undefined>(() => card.reactions)
  if (card.id !== reactionSync.cardId || card.reactions !== reactionSync.reactions) {
    setReactionSync({ cardId: card.id, reactions: card.reactions })
    setCardReaction(card.reactions)
  }

  const [previewSync, setPreviewSync] = useState(() => ({
    cardId: card.id,
    comments_preview: card.comments_preview,
  }))
  if (card.id !== previewSync.cardId || card.comments_preview !== previewSync.comments_preview) {
    setPreviewSync({ cardId: card.id, comments_preview: card.comments_preview })
    setPanelMentionComments([])
  }

  const [commentsCountSync, setCommentsCountSync] = useState(() => ({
    cardId: card.id,
    comments_count: card.comments_count,
  }))
  if (
    card.id !== commentsCountSync.cardId ||
    card.comments_count !== commentsCountSync.comments_count
  ) {
    setCommentsCountSync({ cardId: card.id, comments_count: card.comments_count })
  }
  const displayCommentsCount = commentsCountSync.comments_count

  const handleCommentsState = useCallback(
    (
      cardId: number,
      next: { comments_count: number; comments_preview: MovieCardComment[] },
    ) => {
      setCommentsCountSync({ cardId, comments_count: next.comments_count })
      onCommentsState(cardId, next)
    },
    [onCommentsState],
  )

  const isOwnCard =
    viewerUserId != null && viewerUserId !== '' && card.user_id === viewerUserId
  const isPlannedCard = card.is_planned === true
  /** Карточка с `is_favorite`: второй бейдж «Особая карточка» в шапке (свои и чужие в ленте). */
  const authorFavoriteRibbon = Boolean(card.is_favorite)
  const hasAttachedAudio = card.audio_url != null && card.audio_url.trim() !== ''
  const feedAudio = useFeedCardGlobalAudio()
  const audioUrlTrimmed = (card.audio_url ?? '').trim()
  const ratingRingPalette = useMemo(() => ratingPalette(card.rating), [card.rating])
  const filmPalette = useMemo(
    () =>
      readFilmPalette({
        palette_dominant: card.palette_dominant,
        palette_accent: card.palette_accent,
        palette_muted: card.palette_muted,
      }),
    [card.palette_dominant, card.palette_accent, card.palette_muted],
  )
  const posterPalette = useMemo(
    () =>
      filmPalette != null
        ? { dominant: filmPalette.dominant, muted: filmPalette.muted, primary: filmPalette.dominant }
        : null,
    [filmPalette],
  )
  const articleSurfaceStyle = useMemo((): CSSProperties | undefined => {
    if (filmPalette == null) {
      return undefined
    }
    const style: CSSProperties = { background: filmPaletteWash(filmPalette) }
    if (!isOwnCard) {
      style.borderColor = `color-mix(in srgb, ${filmPalette.accent} 42%, transparent)`
    }
    return style
  }, [filmPalette, isOwnCard])
  const isThisCardActive = feedAudio.playingCardId === card.id
  const playerPaused = !isThisCardActive || feedAudio.paused
  const profileHref = `/u/${encodeURIComponent(card.user_id)}`
  const cardHref = `/cards/${card.id}`
  const cardAuthor = feedCardAuthor(card)
  const name = authorLabel(card)
  const primaryTitle = movieCardPrimaryTitle(card)
  const releaseSuffix = movieCardReleaseCompactSuffix(card)
  const oscarBadge = useMemo(
    () => primaryFilmAwardBadge(card.award_badges),
    [card.award_badges],
  )
  const navigateToCard = useCallback(() => {
    void navigate(cardHref, { state: fromFeedNavigationState() })
  }, [navigate, cardHref])

  const warmDetailRoutes = useCallback(() => {
    prefetchMovieCardDetail(card.id)
    const filmId = card.film_id
    if (typeof filmId === 'number' && filmId >= 1) {
      prefetchFilmDetail(filmId)
    }
  }, [card.film_id, card.id])
  const posterFullscreen = useFullscreenImageActivator({
    enabled: true,
    imageSrc: primaryPoster ?? '',
    imageAlt: primaryTitle ? `Постер: ${primaryTitle}` : 'Постер карточки',
    onSingleNavigate: navigateToCard,
  })

  const panelCommentAuthorIds = useMemo(
    () =>
      commentsPreviewOpen
        ? panelMentionComments.map((comment) => comment.author.id)
        : [],
    [commentsPreviewOpen, panelMentionComments],
  )
  const { streakByUserId } = useFeedCardAuthorBadges({
    scopeKey: `movie_card:${card.id}`,
    streakUserIds: [card.user_id],
    panelCommentAuthorIds,
  })

  const remainder =
    !isPlannedCard && card.custom_tags.length > 2 ? card.custom_tags.length - 2 : 0
  const shownTags = isPlannedCard ? [] : card.custom_tags.slice(0, 2)
  const mentionProfileRows = useMemo(() => {
    const rows = [authorLikeToMentionRow(cardAuthor)]
    for (const c of card.comments_preview) {
      if (c.author != null) {
        rows.push(authorLikeToMentionRow(c.author))
      }
    }
    for (const c of panelMentionComments) {
      if (c.author != null) {
        rows.push(authorLikeToMentionRow(c.author))
      }
    }
    return rows
  }, [cardAuthor, card.comments_preview, panelMentionComments])

  const stopCardNav: MouseEventHandler = (e) => {
    e.preventDefault()
    e.stopPropagation()
  }

  const stopCardNavKeepFocus: MouseEventHandler = (e) => {
    e.stopPropagation()
  }

  const stopCardNavClick: MouseEventHandler = (e) => {
    e.stopPropagation()
  }

  return (
    <MentionProfileLookupProvider value={mentionProfileRows}>
    <article
      data-testid={`feed-card-${card.id}`}
      onPointerEnter={warmDetailRoutes}
      onClick={() => {
        void navigate(cardHref, { state: fromFeedNavigationState() })
      }}
      style={articleSurfaceStyle}
      className={`hover:opacity-0.97 flex max-w-full cursor-pointer flex-col gap-2 overflow-hidden rounded-2xl p-2.5 shadow-[0_10px_40px_-14px_rgba(0,0,0,0.45)] transition-opacity ${
        isOwnCard
          ? `border-2 border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_42%,transparent)]${
              filmPalette == null
                ? ' bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_96%,transparent)]'
                : ''
            }`
          : filmPalette == null
            ? 'border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_96%,transparent)]'
            : 'border'
      }`}
    >
      <div className="mb-0.5 flex flex-wrap items-center gap-2 px-0.5">
        <FeedExplainabilityChip variant="card" card={card} viewerUserId={viewerUserId} />
        {authorFavoriteRibbon ? (
          <span
            className="shrink-0 rounded-md border border-[color-mix(in_srgb,#ec4899_48%,transparent)] bg-[color-mix(in_srgb,#ec4899_16%,transparent)] px-1.5 py-0.5 text-[10px] font-semibold tracking-wide text-pink-600 dark:text-pink-300"
            title={
              isOwnCard
                ? 'Вы отметили эту карточку как особую'
                : 'Автор отметил эту карточку как особую'
            }
          >
            Особая карточка
          </span>
        ) : null}
        {isPlannedCard ? <PlannedCardBadge variant="ribbon" /> : null}
        {hasAttachedAudio ? (
          <span
            role="img"
            aria-label="К карточке прикреплено аудио"
            title="К карточке прикреплено аудио"
            className="inline-flex shrink-0 items-center justify-center rounded-md border border-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_48%,transparent)] bg-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_16%,transparent)] px-1.5 py-0.5 text-(--tgui--text_color)"
          >
            <Music className="block size-3.5" strokeWidth={2.25} aria-hidden />
          </span>
        ) : null}
        <CardCategoryChip category={card.category} className="max-w-[min(100%,10rem)] shrink-0" />
      </div>
      {/* Главная зона: постер — кликом открываем карточку; аудио-кнопки вне ссылки */}
      <div className="group relative isolate block w-full shrink-0 overflow-hidden rounded-xl bg-(--tgui--divider_color) ring-1 ring-(--tgui--divider_color) transition-shadow group-hover:ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_35%,transparent)] active:opacity-95">
        <div
          {...posterFullscreen.bindings}
          role="link"
          tabIndex={0}
          className="block w-full cursor-pointer rounded-xl no-underline outline-offset-4 outline-(--tgui--link_color) focus-visible:outline-2"
          aria-label={`Открыть карточку «${primaryTitle}»`}
        >
          <div
            ref={posterParallaxRef}
            className="relative w-full overflow-hidden rounded-xl bg-(--tgui--divider_color)"
          >
            {primaryPoster ? (
              <PosterImage
                src={primaryPoster}
                alt=""
                palette={posterPalette}
                priority={posterFetchPriority === 'high'}
                className="filmony-poster-parallax motion-safe:group-hover:scale-1.02 pointer-events-none w-full max-w-none bg-(--tgui--divider_color) transition-transform duration-300 motion-safe:origin-top"
              />
            ) : (
              <div className="flex min-h-40 w-full items-center justify-center px-4 py-8 text-center text-sm text-(--tgui--hint_color)">
                Нет постера
              </div>
            )}
            <div className="pointer-events-none absolute inset-x-0 bottom-0 z-3 bg-linear-to-t from-black/82 via-black/35 to-transparent pt-14 pr-22 pb-2.5 pl-3">
              <Title
                level="3"
                weight="2"
                className="line-clamp-2 text-[16px]! leading-tight text-white drop-shadow-sm"
              >
                {primaryTitle}
                {releaseSuffix != null ? (
                  <span className="font-normal text-white/72">
                    {' · '}
                    <OscarReleaseYearLabel
                      label={releaseSuffix}
                      badge={oscarBadge}
                      releaseYear={card.release_year ?? card.film_year}
                      variant="overlay"
                    />
                  </span>
                ) : null}
              </Title>
            </div>
            {hasMeaningfulCardRating(card) ? (
              <div className="pointer-events-none absolute top-2.5 right-2.5 z-3">
                <div className="relative flex size-16 items-center justify-center">
                  {hasAttachedAudio && isThisCardActive ? (
                    <MovieCardRatingAudioVisualizer
                      audio={feedAudio.audioRef.current}
                      audioUrl={audioUrlTrimmed}
                      ringColor={ratingRingPalette.ring}
                      compact
                    />
                  ) : null}
                  <FeedRatingRing
                    rating={card.rating}
                    positionClassName="relative z-10"
                    glowColor={filmPalette?.accent}
                  />
                </div>
              </div>
            ) : null}
            {isOwnCard ? (
              <div className="pointer-events-none absolute top-2.5 left-2.5 z-3">
                <ContrarianBadge
                  rating={card.rating}
                  communityAvgRating={card.community_avg_rating}
                  isContrarian={card.is_contrarian}
                />
              </div>
            ) : null}
          </div>
        </div>
        {posterFullscreen.overlay}
        {hasAttachedAudio ? (
          <div
            className="pointer-events-auto absolute right-3 bottom-3 z-10"
            onClick={stopCardNavClick}
            onMouseDown={stopCardNav}
          >
            <MovieCardAudioPlayer
              cardId={card.id}
              audioUrl={audioUrlTrimmed}
              variant="compact"
              feedGlobal={{
                paused: playerPaused,
                onToggle: () => {
                  feedAudio.toggleCardAudio(card.id, audioUrlTrimmed)
                },
              }}
            />
          </div>
        ) : null}
      </div>

      {/* Мета: профиль (только аватар, имя в title) + теги — не накрываем overlay-ссылкой */}
      <div className="flex min-w-0 flex-col gap-1.5">
        <div className="flex min-w-0 items-center justify-between gap-1.5">
          <div className="flex min-w-0 flex-1 flex-wrap items-center gap-1.5">
            <Link
              to={profileHref}
              onClick={stopCardNavClick}
              className="relative z-10 flex shrink-0 rounded-full p-0.5 no-underline ring-1 ring-transparent transition-[box-shadow,ring-color] hover:ring-(--tgui--link_color) focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-(--tgui--link_color)"
              title={name}
              aria-label={`Профиль: ${name}`}
            >
              <Avatar
                size={22}
                src={userPhotoSrc(cardAuthor.photo_url)}
                acronym={(name.slice(0, 1) || '?').toUpperCase()}
              />
            </Link>
            <RatingStreakAuthorBadge streakByUserId={streakByUserId} authorId={card.user_id} />
            {card.film_primary_director_kinopoisk_id != null &&
            card.film_primary_director_name != null &&
            card.film_primary_director_name.trim() !== '' ? (
              <DirectorChip
                kinopoiskId={card.film_primary_director_kinopoisk_id}
                name={card.film_primary_director_name}
                className="max-w-[min(100%,11rem)] min-w-0"
              />
            ) : null}
          </div>
          <div className="flex min-w-0 shrink-0 flex-wrap justify-end gap-1">
            <ContextTagChip
              kind="company"
              label={COMPANY_SHORT[card.company]}
              size="sm"
            />
            {!isPlannedCard ? (
              <>
                <ContextTagChip
                  kind="mood_before"
                  label={MOOD_BEFORE_SHORT[card.mood_before]}
                  size="sm"
                />
                <ContextTagChip
                  kind="mood_after"
                  label={MOOD_AFTER_SHORT[card.mood_after]}
                  size="sm"
                />
              </>
            ) : null}
          </div>
        </div>

        {card.film_franchise_key != null &&
        card.film_franchise_label != null &&
        card.film_franchise_label.trim() !== '' ? (
          <FranchiseChip
            franchiseKey={card.film_franchise_key}
            label={card.film_franchise_label}
            className="mt-0.5"
          />
        ) : null}

        <FilmGenreChips genres={card.film_genres} maxVisible={3} className="mt-0.5" />

        {card.watch_note != null && card.watch_note.trim() !== '' ? (
          <p className="line-clamp-4 text-[12px] leading-snug text-(--tgui--text_color)">
            <CommentBodyWithReactionTokens text={card.watch_note} className="text-[12px] leading-snug" />
          </p>
        ) : null}

        {(shownTags.length > 0 || remainder > 0) && (
          <div className="flex max-w-full flex-wrap items-center gap-0.5">
            {shownTags.map((tag) => (
              <FeedMetaTagChip key={tag} variant="card">
                {tag}
              </FeedMetaTagChip>
            ))}
            {remainder > 0 ? (
              <span className="text-[10px] font-semibold text-(--tgui--hint_color)">+{remainder}</span>
            ) : null}
          </div>
        )}

        <div
          className="relative z-10 flex min-w-0 flex-col gap-1.5"
          onMouseDown={stopCardNavKeepFocus}
          onClick={stopCardNavClick}
        >
          <EngagementCommentsChrome
            commentsCount={displayCommentsCount}
            commentsPreviewOpen={commentsPreviewOpen}
            onTogglePreview={() => setCommentsPreviewOpen((open) => !open)}
            reactionTargetKind="movie_card"
            reactionTargetId={card.id}
            reactionSummary={cardReaction}
            onReactionChange={setCardReaction}
            linkToDetail
            stopNav={stopCardNav}
            stopNavClick={stopCardNavClick}
          />
          {commentsPreviewOpen ? (
            <FeedMovieCardInlineCommentsPanel
              card={card}
              commentsCount={displayCommentsCount}
              viewerUserId={viewerUserId}
              onCommentsState={handleCommentsState}
              onPanelCommentsChange={setPanelMentionComments}
              cardHref={cardHref}
              stopNav={stopCardNav}
              stopNavKeepFocus={stopCardNavKeepFocus}
            />
          ) : null}
        </div>
      </div>
    </article>
    </MentionProfileLookupProvider>
  )
}

export const FeedCard = memo(FeedCardComponent)
