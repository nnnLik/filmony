import { Avatar, Button, IconButton, Title } from '@telegram-apps/telegram-ui'
import { BookmarkPlus, Link2, Share2 } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ChangeEvent,
  type Dispatch,
  type RefObject,
  type SetStateAction,
} from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router'

import './movieCardDetailAnimations.css'

import {
  createMovieCardComment as submitMovieCardCommentApi,
  deleteMovieCardComment,
  getFilmById,
  getFollowingRatingsForCard,
  getMovieCardById,
  getMovieCardComments,
  updateMovieCardComment,
} from '../api/cardApi'
import { uploadMovieCardCommentImage } from '../api/movieCardCommentImageApi'
import type { WatchedInlinePickerItem } from '../api/watchedInlinePickerTypes'
import { communityMembersQueryKey, loadCommunityMembers } from '../lib/communityMembers'
import { deleteMyWatchlistEntry, getMyWatchlistPresence, getUserWatchlist } from '../api/profileApi'
import type { ReactionCatalogItem, SubscriptionListItem } from '../api/profileTypes'
import { ApiError, formatApiDetail } from '../api/client'
import { useAuthStatus } from '../auth/useAuthStatus'
import { getMyProfile } from '../api/profileApi'
import type {
  CardCompany,
  CardMoodAfter,
  CardMoodBefore,
  MovieCard,
  MovieCardComment,
  MovieCardCommentAuthor,
  ReactionSummary,
} from '../api/profileTypes'
import { displayNameFromProfile, profileInitials } from '../lib/profileDisplay'
import { formatRating, hasMeaningfulCardRating, ratingPalette } from '../lib/ratingDisplay'
import { copyTextToClipboard } from '../lib/copyTextToClipboard'
import { safeHapticSuccess } from '../lib/safeHaptic'
import { RatingStreakAuthorBadge } from '../components/streaks/RatingStreakAuthorBadge'
import type { StreakBatchItem } from '../api/streaksTypes'
import { useRatingStreaksOfUsers } from '../hooks/useRatingStreaksOfUsers'
import { MentionProfileLookupProvider } from '../context/MentionProfileLookupProvider'
import { COMMENT_BODY_MAX_LEN } from '../lib/commentReactionTokens'
import {
  authorLikeToMentionRow,
  mentionProfileKeyFromSlug,
  type MentionProfileRowInput,
} from '../lib/mentionProfileLookupUtils'
import { subscriptionToMentionRow } from '../lib/subscriptionToMentionRow'
import type { ActiveMentionQuery } from '../lib/feedMentionCompose'
import type { ActiveShortcodeQuery } from '../lib/commentShortcodeCompose'
import { buildMiniAppCardDeepLink } from '../lib/miniAppCardDeepLink'
import {
  movieCardHasKinopoiskLink,
  movieCardPrimaryPoster,
  movieCardPrimarySummary,
  movieCardPrimaryTitle,
  movieCardReleasePrimaryLabel,
} from '../lib/movieCardDisplay'
import { kinopoiskTitleUrlFromCard, openExternalUrl } from '../lib/openExternalUrl'
import { markGlobalFeedCardDetailOpened } from '../lib/globalFeedViewedIds'
import { recordRecentCardView } from '../lib/recentCardViews'
import { watchlistOverlapAnchorFromMovieCard } from '../lib/watchlistOverlapUtils'
import { DeleteConfirmSheet } from '../components/ui/DeleteConfirmSheet'
import { ListErrorState } from '../components/ui/ListErrorState'
import { useTelegramBackButton } from '../hooks/useTelegramBackButton'
import { CommentBodyWithReactionTokens } from '../components/comments/CommentBodyWithReactionTokens'
import { CommentThreadSection } from '../components/comments/CommentThreadSection'
import { ReactionStrip } from '../components/reactions/ReactionStrip'
import { FavoriteCardHeartButton } from '../components/cards/FavoriteCardHeartButton'
import { CardSaveIntentSheet } from '../components/cards/CardSaveIntentSheet'
import { PlannedCardBadge } from '../components/cards/PlannedCardBadge'
import { PlannedWatchPartnersList } from '../components/cards/PlannedWatchPartnersList'
import { ContrarianBadge } from '../components/gamification/ContrarianBadge'
import { WatchlistOverlapAnchorBanner } from '../components/watchlist/WatchlistOverlapSection'
import { MovieCardAudioPlayer } from '../components/cards/MovieCardAudioPlayer'
import { MovieCardRatingAudioVisualizer } from '../components/cards/MovieCardRatingAudioVisualizer'
import { CardCategoryChip } from '../components/cards/CardCategoryChip'
import { FilmGenreChips } from '../components/films/FilmGenreChips'
import { FilmCatalogMetadata } from '../components/films/FilmCatalogMetadata'
import { FilmTrailerIconButton } from '../components/films/FilmPassportInline'
import { DirectorChip } from '../components/films/DirectorChip'
import { FranchiseChip } from '../components/films/FranchiseChip'
import { OscarReleaseYearLabel } from '../components/films/OscarReleaseYearLabel'
import { primaryFilmAwardBadge } from '../lib/filmAwardBadgeDisplay'
import { FollowingRatingsPanel } from '../components/social/FollowingRatingsPanel'
import { FilmCollectionsStrip } from '../components/collections/FilmCollectionsStrip'
import { FilmDetailStickyBar } from '../components/film/FilmDetailStickyBar'
import { FilmDetailActionBar } from '../components/film/FilmDetailActionBar'
import { putTrailerReminder } from '../api/feedPreferencesApi'
import { filterCommentsWithoutSpoilerTokens } from '../lib/commentSpoilerFilter'
import { shouldShowStickyBar } from '../lib/filmDetailSticky'
import { getFilmCollections } from '../api/collectionsApi'
import type { CollectionSummary } from '../api/collectionsTypes'
import { filmCollectionsQueryKey } from '../lib/collectionQueryKeys'
import {
  buildFollowingRatingDisplayRows,
  type FollowingRatingRow,
} from '../lib/followingRatingsDisplay'
import { FilmSynopsisBlock } from '../components/films/FilmSynopsisBlock'
import { useRemoveMovieCard } from '../hooks/useRemoveMovieCard'
import { useWatchlistQuickAdd } from '../hooks/useWatchlistQuickAdd'
import { usePaginatedComments } from '../hooks/usePaginatedComments'
import { useCommentScrollHighlight } from '../hooks/useCommentScrollHighlight'
import { useCommentJumpToParent } from '../hooks/useCommentJumpToParent'
import { useCommentDraftEditor } from '../hooks/useCommentDraftEditor'
import { commentAuthorLabel } from '../lib/commentDisplay'
import { clearMyProfileBundleCache, readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import {
  peekPrefetchedMovieCard,
  storePrefetchedMovieCard,
} from '../lib/detailResourcePrefetch'
import { movieCardCommentDerivedFields } from '../lib/movieCardCommentDerivedFields'
import type { OpenComposeFeedPostPayload } from '../compose/feedComposeTypes'
import { useComposeFeedPost } from '../compose/useComposeFeedPost'
import { useFullscreenImageActivator } from '../hooks/useFullscreenImageActivator'
import { userPhotoSrc } from '../lib/userPhotoSrc'
import { watchlistBindingFromMovieCard } from '../lib/watchlistBinding'
import { MicroFunToast } from '../components/ui/MicroFunToast'

const COMPANY_LABELS: Record<CardCompany, string> = {
  alone: 'Один',
  partner: 'С партнером',
  friends: 'С друзьями',
  family: 'С семьей',
}

const MOOD_BEFORE_LABELS: Record<CardMoodBefore, string> = {
  relax: 'Расслабиться',
  laugh: 'Поржать',
  sad: 'Погрустить',
  thrill: 'Напряжение',
}

const MOOD_AFTER_LABELS: Record<CardMoodAfter, string> = {
  laughed: 'Веселый',
  cried: 'Плакал',
  enjoyed: 'Кайфанул',
  tense: 'Уставший',
  wasted_time: 'Зря потратил время',
}

function plannedCardRateHref(card: MovieCard): string {
  return `/cards/new?fromCard=${encodeURIComponent(String(card.id))}&intent=rate`
}

async function findWatchlistEntryId(cardId: string): Promise<number | null> {
  const me = await getMyProfile()
  const page = await getUserWatchlist(me.id, { limit: 50 })
  return page.items.find((row) => row.card_id === cardId)?.entry_id ?? null
}

function movieCardAuthorOrNull(value: MovieCard): MovieCardCommentAuthor | null {
  const v = value as unknown as { card_author?: MovieCardCommentAuthor }
  return v.card_author ?? null
}

function movieCardWatchNotePlainText(value: MovieCard): string {
  const v = value as unknown as { watch_note?: unknown }
  const raw = v.watch_note
  return typeof raw === 'string' ? raw : ''
}

function CardAuthorAvatarLink({ author }: { author: MovieCardCommentAuthor }) {
  return (
    <Link
      to={`/u/${encodeURIComponent(author.id)}`}
      className="shrink-0 no-underline transition-opacity motion-safe:hover:opacity-90"
      aria-label={displayNameFromProfile(author)}
    >
      <Avatar src={userPhotoSrc(author.photo_url)} acronym={profileInitials(author)} size={28} />
    </Link>
  )
}

type MovieCardLocationState = { cardEntry?: string; fromFeed?: boolean } | null | undefined

export function MovieCardDetailPage() {
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const location = useLocation()
  const removeMovieCardRequest = useRemoveMovieCard()
  const { cardId } = useParams<{ cardId?: string }>()
  const parsedCardId = useMemo(() => {
    if (cardId == null) return null
    const value = Number(cardId)
    return Number.isInteger(value) && value > 0 ? value : null
  }, [cardId])

  const [viewerId, setViewerId] = useState<string | null>(() => {
    const id = readMyProfileBundleCache()?.profile.id
    return typeof id === 'string' && id.trim() !== '' ? id.trim() : null
  })
  const [card, setCard] = useState<MovieCard | null>(() =>
    parsedCardId != null ? peekPrefetchedMovieCard(parsedCardId) ?? null : null,
  )
  const [loading, setLoading] = useState(() =>
    parsedCardId != null ? peekPrefetchedMovieCard(parsedCardId) == null : false,
  )
  const [error, setError] = useState<string | null>(null)
  const [commentImageUrl, setCommentImageUrl] = useState<string | null>(null)
  const [commentImageUploadBusy, setCommentImageUploadBusy] = useState(false)
  const [replyTo, setReplyTo] = useState<{ id: number; label: string } | null>(null)
  const [submitBusy, setSubmitBusy] = useState(false)
  const [editingCommentId, setEditingCommentId] = useState<number | null>(null)
  const [editText, setEditText] = useState('')
  const [editBusy, setEditBusy] = useState(false)
  const [deleteCommentBusyId, setDeleteCommentBusyId] = useState<number | null>(null)
  const [deleteBusy, setDeleteBusy] = useState(false)
  const [deleteConfirm, setDeleteConfirm] = useState<
    { kind: 'card' } | { kind: 'comment'; commentId: number } | null
  >(null)
  const [actionMenuOpen, setActionMenuOpen] = useState(false)
  const [followingRatings, setFollowingRatings] = useState<FollowingRatingRow[] | null>(null)
  const commentImageFileInputRef = useRef<HTMLInputElement>(null)

  const commentsEnabled = parsedCardId != null && error == null

  const {
    comments,
    setComments,
    commentsNextCursor,
    setCommentsNextCursor,
    commentsById,
    commentsLoading,
    commentsError,
    setCommentsError,
    loadComments,
  } = usePaginatedComments<MovieCardComment>({
    enabled: commentsEnabled,
    mode: 'page',
    fetchPage: useCallback(
      ({ cursor, limit }) => {
        if (parsedCardId == null) {
          return Promise.reject(new Error('missing card id'))
        }
        return getMovieCardComments(parsedCardId, { cursor, limit })
      },
      [parsedCardId],
    ),
  })

  const { highlightCommentId, setCommentRef, scrollToComment } = useCommentScrollHighlight()

  const { jumpBusy, handleJumpToParent } = useCommentJumpToParent({
    comments,
    commentsById,
    commentsNextCursor,
    setComments,
    setCommentsNextCursor,
    setCommentsError,
    fetchPage: useCallback(
      ({ cursor, limit }) => {
        if (parsedCardId == null) {
          return Promise.reject(new Error('missing card id'))
        }
        return getMovieCardComments(parsedCardId, { cursor, limit })
      },
      [parsedCardId],
    ),
    scrollToComment,
  })

  const followingForMentionsQuery = useQuery({
    queryKey: communityMembersQueryKey,
    queryFn: () => loadCommunityMembers(),
    enabled: viewerId != null,
    staleTime: 60_000,
  })
  const followingMentionItems = useMemo(
    () => followingForMentionsQuery.data ?? [],
    [followingForMentionsQuery.data],
  )

  const {
    commentText,
    commentDraftInlineCardRefs,
    commentTextAreaRef,
    commentMentionAnchorRef,
    commentMentionPicker,
    commentMentionHighlightIdx,
    commentMentionFiltered,
    commentMentionPopoverLayout,
    commentShortcodeAnchorRef,
    commentShortcodePicker,
    commentShortcodeHighlightIdx,
    commentShortcodeFiltered,
    commentShortcodePopoverLayout,
    commentShortcodeCatalogPending,
    charsLeft,
    handleCommentTextChange,
    handleCommentDraftKeyDown,
    syncCommentMentionFromValue,
    syncCommentShortcodeFromValue,
    pickCommentMention,
    pickCommentShortcode,
    dismissCommentMention,
    dismissCommentShortcode,
    insertReactionIntoComment,
    insertMovieCardIntoComment,
    toggleSpoilerInComment,
    resetDraft,
  } = useCommentDraftEditor({
    followingMentionItems,
    disabled: submitBusy || commentImageUploadBusy,
  })

  const streakUserIds = useMemo(() => {
    const ids = new Set<string>()
    if (card?.user_id != null) {
      ids.add(card.user_id)
    }
    for (const comment of comments) {
      ids.add(comment.author.id)
    }
    return [...ids]
  }, [card, comments])
  const { streakByUserId } = useRatingStreaksOfUsers(streakUserIds, {
    enabled: streakUserIds.length > 0,
  })
  const palette = useMemo(() => ratingPalette(card?.rating ?? 1), [card?.rating])
  const isOwner =
    card != null && card.user_id != null && viewerId != null && card.user_id === viewerId
  const cardDeepLinkUrl = useMemo(
    () => (card != null ? buildMiniAppCardDeepLink(card.id) : null),
    [card],
  )
  const invalidCardId = parsedCardId == null

  const mentionRowsForCardDetail = useMemo((): MentionProfileRowInput[] => {
    const seen = new Set<string>()
    const out: MentionProfileRowInput[] = []
    const push = (r: MentionProfileRowInput) => {
      const k = mentionProfileKeyFromSlug(r.profile_slug)
      if (k.length === 0 || seen.has(k)) return
      seen.add(k)
      out.push(r)
    }
    if (card != null) {
      const author = movieCardAuthorOrNull(card)
      if (author != null) push(authorLikeToMentionRow(author))
    }
    for (const c of comments) push(authorLikeToMentionRow(c.author))
    for (const it of followingMentionItems) push(subscriptionToMentionRow(it))
    return out
  }, [card, comments, followingMentionItems])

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

  const reloadCard = useCallback(async () => {
    if (parsedCardId == null) return
    setLoading(true)
    setError(null)
    try {
      const item = await getMovieCardById(parsedCardId)
      storePrefetchedMovieCard(item)
      setCard(item)
      setActionMenuOpen(false)
    } catch (e) {
      if (e instanceof ApiError) {
        setError(formatApiDetail(e.detail))
      } else {
        setError('Не удалось загрузить карточку')
      }
    } finally {
      setLoading(false)
    }
  }, [parsedCardId])

  useEffect(() => {
    if (parsedCardId == null) return
    const cached = peekPrefetchedMovieCard(parsedCardId)
    if (cached != null) {
      queueMicrotask(() => {
        setCard(cached)
        setLoading(false)
        setError(null)
      })
    }
    let alive = true
    void (async () => {
      if (cached == null) {
        await reloadCard()
        return
      }
      try {
        const item = await getMovieCardById(parsedCardId)
        if (!alive) return
        storePrefetchedMovieCard(item)
        setCard(item)
        setActionMenuOpen(false)
        setError(null)
      } catch {
        void 0
      }
    })()
    return () => {
      alive = false
    }
  }, [parsedCardId, reloadCard])

  useEffect(() => {
    if (auth.kind !== 'ready') {
      queueMicrotask(() => setFollowingRatings(null))
      return
    }
    if (parsedCardId == null || card?.is_planned === true) {
      queueMicrotask(() => {
        setFollowingRatings(card?.is_planned === true ? [] : null)
      })
      return
    }
    let alive = true
    queueMicrotask(() => {
      if (alive) setFollowingRatings(null)
    })
    void (async () => {
      try {
        const data = await getFollowingRatingsForCard(parsedCardId)
        if (!alive) return
        const hideViewerOnOwnCard =
          card?.user_id != null && viewerId != null && card.user_id === viewerId
        setFollowingRatings(
          buildFollowingRatingDisplayRows(data.viewer_rating ?? null, data.items, {
            includeViewerInList: !hideViewerOnOwnCard,
          }),
        )
      } catch {
        if (!alive) return
        setFollowingRatings([])
      }
    })()
    return () => {
      alive = false
    }
  }, [auth.kind, parsedCardId, card?.is_planned, card?.user_id, viewerId])

  useEffect(() => {
    if (card == null || viewerId == null) return
    recordRecentCardView(viewerId, {
      id: card.id,
      film_title: movieCardPrimaryTitle(card),
      film_poster_url: movieCardPrimaryPoster(card),
    })
    markGlobalFeedCardDetailOpened(card.id)
  }, [card, viewerId])

  async function handleCreateComment() {
    if (parsedCardId == null || submitBusy) return
    const text = commentText.trim()
    const img = (commentImageUrl ?? '').trim()
    if (text === '' && img === '') return
    setSubmitBusy(true)
    setCommentsError(null)
    try {
      const created = await submitMovieCardCommentApi(parsedCardId, {
        text,
        parent_comment_id: replyTo?.id ?? null,
        image_url: img === '' ? null : img,
      })
      setComments((prev) => {
        if (prev.some((c) => c.id === created.id)) return prev
        return [...prev, created].sort((a, b) => a.id - b.id)
      })
      resetDraft()
      setCommentImageUrl(null)
      setReplyTo(null)
      safeHapticSuccess()
    } catch (e) {
      if (e instanceof ApiError) {
        setCommentsError(formatApiDetail(e.detail))
      } else {
        setCommentsError('Не удалось отправить комментарий')
      }
    } finally {
      setSubmitBusy(false)
    }
  }

  function handleCancelEdit() {
    setEditingCommentId(null)
    setEditText('')
  }

  async function handleSaveEdit(commentId: number, imageUrl: string | null) {
    if (parsedCardId == null || editBusy) return
    const text = editText.trim()
    if (text === '' && (imageUrl == null || imageUrl.trim() === '')) return
    setEditBusy(true)
    setCommentsError(null)
    try {
      const updated = await updateMovieCardComment(parsedCardId, commentId, {
        text,
        image_url: imageUrl,
      })
      setComments((prev) => prev.map((c) => (c.id === commentId ? updated : c)))
      handleCancelEdit()
      safeHapticSuccess()
    } catch (e) {
      if (e instanceof ApiError) {
        setCommentsError(formatApiDetail(e.detail))
      } else {
        setCommentsError('Не удалось сохранить комментарий')
      }
    } finally {
      setEditBusy(false)
    }
  }

  function handleDeleteComment(commentId: number) {
    if (parsedCardId == null || deleteCommentBusyId != null) return
    setDeleteConfirm({ kind: 'comment', commentId })
  }

  async function runDeleteComment(commentId: number) {
    if (parsedCardId == null || deleteCommentBusyId != null) return
    setDeleteCommentBusyId(commentId)
    setCommentsError(null)
    try {
      await deleteMovieCardComment(parsedCardId, commentId)
      if (editingCommentId === commentId) handleCancelEdit()
      await loadComments(false)
      safeHapticSuccess()
      setDeleteConfirm(null)
    } catch (e) {
      if (e instanceof ApiError) {
        setCommentsError(formatApiDetail(e.detail))
      } else {
        setCommentsError('Не удалось удалить комментарий')
      }
    } finally {
      setDeleteCommentBusyId(null)
    }
  }

  const handlePickCommentImage = useCallback(() => {
    commentImageFileInputRef.current?.click()
  }, [])

  const handleCommentImageFileChange = useCallback(async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (file == null) return
    setCommentImageUploadBusy(true)
    setCommentsError(null)
    try {
      const url = await uploadMovieCardCommentImage(file)
      setCommentImageUrl(url)
      safeHapticSuccess()
    } catch (e) {
      if (e instanceof ApiError) {
        setCommentsError(formatApiDetail(e.detail))
      } else {
        setCommentsError('Не удалось загрузить изображение')
      }
    } finally {
      setCommentImageUploadBusy(false)
    }
  }, [setCommentsError])

  function requestDeleteCard() {
    if (parsedCardId == null || deleteBusy) return
    setActionMenuOpen(false)
    setDeleteConfirm({ kind: 'card' })
  }

  async function runDeleteCard() {
    if (parsedCardId == null || deleteBusy) return

    setDeleteBusy(true)
    setError(null)
    setActionMenuOpen(false)
    try {
      await removeMovieCardRequest(parsedCardId)
      clearMyProfileBundleCache()
      setDeleteConfirm(null)
      void navigate('/profile')
    } catch (e) {
      if (e instanceof ApiError) {
        setError(formatApiDetail(e.detail))
      } else {
        setError('Не удалось удалить карточку')
      }
    } finally {
      setDeleteBusy(false)
    }
  }

  const handleNavigateBack = useCallback(() => {
    const st = location.state as MovieCardLocationState
    if (st?.cardEntry === 'telegram_start_param') {
      void navigate('/')
      return
    }
    if (location.key === 'default') {
      void navigate(
        '/',
        st?.fromFeed ? { state: { restoreFeedScroll: true } } : undefined,
      )
      return
    }
    void navigate(-1)
  }, [location.key, location.state, navigate])

  useTelegramBackButton(handleNavigateBack)

  const deleteConfirmBusy =
    deleteConfirm?.kind === 'card' ? deleteBusy : deleteCommentBusyId != null

  return (
    <div className="min-h-dvh bg-(--tgui--bg_color) text-(--tgui--text_color)">
      <header className="sticky top-0 z-20 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] shadow-[0_1px_0_rgba(0,0,0,0.12)] backdrop-blur-md">
        <div className="flex items-center gap-2 px-3 py-2">
          <button
            type="button"
            onClick={handleNavigateBack}
            className="flex min-h-10 min-w-10 items-center justify-center rounded-xl text-lg text-(--tgui--link_color) transition-transform duration-200 active:scale-90 motion-safe:hover:bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_08%,transparent)]"
            aria-label="Назад"
          >
            ←
          </button>
          <span className="truncate text-sm font-medium tracking-tight text-(--tgui--hint_color)">
            {card != null ? movieCardPrimaryTitle(card) : 'Карточка'}
          </span>
          <span className="ml-auto" />
          {isOwner ? (
            <div className="relative">
              <button
                type="button"
                onClick={() => setActionMenuOpen((prev) => !prev)}
                className="flex size-10 items-center justify-center rounded-full border border-(--tgui--divider_color) text-xl text-(--tgui--text_color)"
                aria-label="Действия с карточкой"
              >
                ⋯
              </button>
              {actionMenuOpen ? (
                <div className="filmony-detail-menu-pop absolute top-12 right-0 z-30 w-48 rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) p-2 shadow-xl ring-1 ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_12%,transparent)]">
                  <button
                    type="button"
                    onClick={() => {
                      setActionMenuOpen(false)
                      if (parsedCardId != null) {
                        void navigate(
                          `/cards/${parsedCardId}/${card?.is_planned === true ? 'edit-planned' : 'edit'}`,
                        )
                      }
                    }}
                    className="flex w-full items-center rounded-xl px-3 py-2 text-left text-base hover:bg-(--tgui--secondary_bg_color)"
                  >
                    Редактировать
                  </button>
                  <button
                    type="button"
                    onClick={requestDeleteCard}
                    disabled={deleteBusy}
                    className="mt-1 flex w-full items-center rounded-xl px-3 py-2 text-left text-base text-(--tgui--destructive_text_color) hover:bg-(--tgui--secondary_bg_color)"
                  >
                    {deleteBusy ? 'Удаление...' : 'Удалить'}
                  </button>
                </div>
              ) : null}
            </div>
          ) : null}
        </div>
      </header>

      <main className="mx-auto max-w-md px-3 pt-3 pb-8 sm:px-4">
        {null}

        {invalidCardId ? (
          <div className="py-10 text-center">
            <p className="filmony-text-panel text-sm text-(--tgui--destructive_text_color)">Некорректный id карточки</p>
            <Link to="/profile" className="mt-3 inline-block text-sm text-(--tgui--link_color)">
              Вернуться в профиль
            </Link>
          </div>
        ) : null}

        {error != null && !invalidCardId ? (
          <div className="py-4">
            <ListErrorState
              message={error}
              onRetry={() => {
                void reloadCard()
              }}
            />
            <Button stretched mode="gray" className="mt-3" onClick={() => void navigate(-1)}>
              Назад
            </Button>
          </div>
        ) : null}

        {!invalidCardId && !loading && error == null && card != null ? (
          <MentionProfileLookupProvider value={mentionRowsForCardDetail}>
          <MovieCardDetailLoadedBody
            card={card}
            palette={palette}
            cardDeepLinkUrl={cardDeepLinkUrl}
            isOwner={isOwner}
            viewerId={viewerId}
            followingRatings={followingRatings}
            comments={comments}
            commentsById={commentsById}
            commentsLoading={commentsLoading}
            commentsError={commentsError}
            commentsNextCursor={commentsNextCursor}
            commentText={commentText}
            replyTo={replyTo}
            submitBusy={submitBusy}
            jumpBusy={jumpBusy}
            charsLeft={charsLeft}
            highlightCommentId={highlightCommentId}
            setCommentRef={setCommentRef}
            commentTextAreaRef={commentTextAreaRef}
            commentMentionAnchorRef={commentMentionAnchorRef}
            commentMentionPopoverLayout={commentMentionPopoverLayout}
            insertReactionIntoComment={insertReactionIntoComment}
            toggleSpoilerInComment={toggleSpoilerInComment}
            insertMovieCardIntoComment={insertMovieCardIntoComment}
            commentDraftInlineCardRefs={commentDraftInlineCardRefs}
            loadComments={loadComments}
            handleCreateComment={handleCreateComment}
            handleJumpToParent={handleJumpToParent}
            onCommentTextChange={handleCommentTextChange}
            onCommentKeyDown={handleCommentDraftKeyDown}
            onCommentKeyUp={() => {
              const el = commentTextAreaRef.current
              if (el == null) return
              const next = el.value.slice(0, COMMENT_BODY_MAX_LEN)
              const caret = el.selectionStart ?? el.value.length
              syncCommentMentionFromValue(next, caret)
              syncCommentShortcodeFromValue(next, caret)
            }}
            onCommentSelect={() => {
              const el = commentTextAreaRef.current
              if (el == null) return
              const next = el.value.slice(0, COMMENT_BODY_MAX_LEN)
              const caret = el.selectionStart ?? el.value.length
              syncCommentMentionFromValue(next, caret)
              syncCommentShortcodeFromValue(next, caret)
            }}
            commentMentionPicker={commentMentionPicker}
            commentMentionHighlightIdx={commentMentionHighlightIdx}
            commentMentionFiltered={commentMentionFiltered}
            followingMentionItems={followingMentionItems}
            followingMentionQueryPending={followingForMentionsQuery.isPending}
            followingMentionQueryError={followingForMentionsQuery.isError}
            onPickCommentMention={pickCommentMention}
            onDismissCommentMention={dismissCommentMention}
            commentShortcodeAnchorRef={commentShortcodeAnchorRef}
            commentShortcodePicker={commentShortcodePicker}
            commentShortcodeHighlightIdx={commentShortcodeHighlightIdx}
            commentShortcodeFiltered={commentShortcodeFiltered}
            commentShortcodePopoverLayout={commentShortcodePopoverLayout}
            commentShortcodeCatalogPending={commentShortcodeCatalogPending}
            onPickCommentShortcode={pickCommentShortcode}
            onDismissCommentShortcode={dismissCommentShortcode}
            setReplyTo={setReplyTo}
            setCard={setCard}
            setComments={setComments}
            commentImageUrl={commentImageUrl}
            setCommentImageUrl={setCommentImageUrl}
            commentImageUploadBusy={commentImageUploadBusy}
            commentImageFileInputRef={commentImageFileInputRef}
            handlePickCommentImage={handlePickCommentImage}
            handleCommentImageFileChange={(event) => {
              void handleCommentImageFileChange(event)
            }}
            editingCommentId={editingCommentId}
            editText={editText}
            setEditText={setEditText}
            editBusy={editBusy}
            deleteCommentBusyId={deleteCommentBusyId}
            onStartEditComment={(comment) => {
              setEditingCommentId(comment.id)
              setEditText(comment.text)
              setReplyTo(null)
            }}
            onCancelEditComment={handleCancelEdit}
            onSaveEditComment={handleSaveEdit}
            onDeleteComment={handleDeleteComment}
            streakByUserId={streakByUserId}
          />
          </MentionProfileLookupProvider>
        ) : null}
      </main>
      <DeleteConfirmSheet
        open={deleteConfirm != null}
        title={deleteConfirm?.kind === 'card' ? 'Удалить карточку?' : 'Удалить комментарий?'}
        body={
          deleteConfirm?.kind === 'card'
            ? 'Карточку и связанные данные нельзя будет восстановить.'
            : 'Ответы на этот комментарий тоже будут удалены.'
        }
        busy={deleteConfirmBusy}
        onClose={() => setDeleteConfirm(null)}
        onConfirm={() => {
          if (deleteConfirm?.kind === 'card') {
            void runDeleteCard()
          } else if (deleteConfirm?.kind === 'comment') {
            void runDeleteComment(deleteConfirm.commentId)
          }
        }}
      />
    </div>
  )
}

type MovieCardDetailLoadedBodyProps = {
  card: MovieCard
  palette: { ring: string; glow: string; text: string }
  cardDeepLinkUrl: string | null
  isOwner: boolean
  viewerId: string | null
  followingRatings: FollowingRatingRow[] | null
  comments: MovieCardComment[]
  commentsById: Map<number, MovieCardComment>
  commentsLoading: boolean
  commentsError: string | null
  commentsNextCursor: string | null
  commentText: string
  replyTo: { id: number; label: string } | null
  submitBusy: boolean
  jumpBusy: boolean
  charsLeft: number
  highlightCommentId: number | null
  setCommentRef: (commentId: number, element: HTMLDivElement | null) => void
  commentTextAreaRef: RefObject<HTMLTextAreaElement | null>
  commentMentionAnchorRef: RefObject<HTMLDivElement | null>
  commentMentionPopoverLayout: { top: number; left: number; width: number; maxHeight: number } | null
  insertReactionIntoComment: (reactionTypeId: number, shortcode: string) => void
  toggleSpoilerInComment: () => void
  insertMovieCardIntoComment: (row: WatchedInlinePickerItem) => void
  commentDraftInlineCardRefs: ReadonlyMap<number, { film_title: string; film_year: number | null }>
  loadComments: (append: boolean) => Promise<void>
  handleCreateComment: () => Promise<void>
  handleJumpToParent: (parentCommentId: number) => Promise<void>
  onCommentTextChange: (v: string) => void
  onCommentKeyDown: React.KeyboardEventHandler<HTMLTextAreaElement>
  onCommentKeyUp: () => void
  onCommentSelect: () => void
  commentMentionPicker: ActiveMentionQuery | null
  commentMentionHighlightIdx: number
  commentMentionFiltered: SubscriptionListItem[]
  followingMentionItems: SubscriptionListItem[]
  followingMentionQueryPending: boolean
  followingMentionQueryError: boolean
  onPickCommentMention: (slug: string) => void
  onDismissCommentMention: () => void
  commentShortcodeAnchorRef: RefObject<HTMLDivElement | null>
  commentShortcodePicker: ActiveShortcodeQuery | null
  commentShortcodeHighlightIdx: number
  commentShortcodeFiltered: ReactionCatalogItem[]
  commentShortcodePopoverLayout: { top: number; left: number; width: number; maxHeight: number } | null
  commentShortcodeCatalogPending: boolean
  onPickCommentShortcode: (item: ReactionCatalogItem) => void
  onDismissCommentShortcode: () => void
  setReplyTo: Dispatch<SetStateAction<{ id: number; label: string } | null>>
  setCard: Dispatch<SetStateAction<MovieCard | null>>
  setComments: Dispatch<SetStateAction<MovieCardComment[]>>
  commentImageUrl: string | null
  setCommentImageUrl: Dispatch<SetStateAction<string | null>>
  commentImageUploadBusy: boolean
  commentImageFileInputRef: RefObject<HTMLInputElement | null>
  handlePickCommentImage: () => void
  handleCommentImageFileChange: (event: ChangeEvent<HTMLInputElement>) => void
  editingCommentId: number | null
  editText: string
  setEditText: Dispatch<SetStateAction<string>>
  editBusy: boolean
  deleteCommentBusyId: number | null
  onStartEditComment: (comment: MovieCardComment) => void
  onCancelEditComment: () => void
  onSaveEditComment: (commentId: number, imageUrl: string | null) => Promise<void>
  onDeleteComment: (commentId: number) => void
  streakByUserId: Record<string, StreakBatchItem>
}

function MovieCardDetailLoadedBody({
  card,
  palette,
  cardDeepLinkUrl,
  isOwner,
  viewerId,
  followingRatings,
  comments,
  commentsById,
  commentsLoading,
  commentsError,
  commentsNextCursor,
  commentText,
  replyTo,
  submitBusy,
  jumpBusy,
  charsLeft,
  highlightCommentId,
  setCommentRef,
  commentTextAreaRef,
  commentMentionAnchorRef,
  commentMentionPopoverLayout,
  insertReactionIntoComment,
  toggleSpoilerInComment,
  insertMovieCardIntoComment,
  commentDraftInlineCardRefs,
  loadComments,
  handleCreateComment,
  handleJumpToParent,
  onCommentTextChange,
  onCommentKeyDown,
  onCommentKeyUp,
  onCommentSelect,
  commentMentionPicker,
  commentMentionHighlightIdx,
  commentMentionFiltered,
  followingMentionItems,
  followingMentionQueryPending,
  followingMentionQueryError,
  onPickCommentMention,
  onDismissCommentMention,
  commentShortcodeAnchorRef,
  commentShortcodePicker,
  commentShortcodeHighlightIdx,
  commentShortcodeFiltered,
  commentShortcodePopoverLayout,
  commentShortcodeCatalogPending,
  onPickCommentShortcode,
  onDismissCommentShortcode,
  setReplyTo,
  setCard,
  setComments,
  commentImageUrl,
  setCommentImageUrl,
  commentImageUploadBusy,
  commentImageFileInputRef,
  handlePickCommentImage,
  handleCommentImageFileChange,
  editingCommentId,
  editText,
  setEditText,
  editBusy,
  deleteCommentBusyId,
  onStartEditComment,
  onCancelEditComment,
  onSaveEditComment,
  onDeleteComment,
  streakByUserId,
}: MovieCardDetailLoadedBodyProps) {
  const auth = useAuthStatus()
  const [cardAttachedAudio, setCardAttachedAudio] = useState<HTMLAudioElement | null>(null)
  const onCardAttachedAudio = useCallback((el: HTMLAudioElement | null) => {
    setCardAttachedAudio(el)
  }, [])
  const { openCompose } = useComposeFeedPost()
  const navigate = useNavigate()
  const primaryTitle = movieCardPrimaryTitle(card)
  const primaryPoster = movieCardPrimaryPoster(card)
  const synopsisShort = movieCardPrimarySummary(card)
  const showKinopoiskLink = movieCardHasKinopoiskLink(card)
  const detailCardAuthor = movieCardAuthorOrNull(card)
  const oscarBadge = useMemo(
    () => primaryFilmAwardBadge(card.award_badges),
    [card.award_badges],
  )
  const watchNoteText = movieCardWatchNotePlainText(card)
  const showWatchNote = watchNoteText.trim().length > 0
  const isPlannedCard = card.is_planned === true
  const cardOverlapAnchor = useMemo(() => watchlistOverlapAnchorFromMovieCard(card), [card])
  const showCardRating = hasMeaningfulCardRating(card)
  const hasCardAudio = card.audio_url != null && card.audio_url.trim() !== ''
  const cardAudioUrlTrimmed = (card.audio_url ?? '').trim()
  const posterRef = useRef<HTMLDivElement>(null)
  const [stickyVisible, setStickyVisible] = useState(false)
  const [hideCommentSpoilers, setHideCommentSpoilers] = useState(false)
  const [trailerReminderBusy, setTrailerReminderBusy] = useState(false)
  const [trailerReminderDone, setTrailerReminderDone] = useState(false)

  useEffect(() => {
    const onScroll = () => {
      const posterHeight = posterRef.current?.offsetHeight ?? 0
      setStickyVisible(shouldShowStickyBar(window.scrollY, posterHeight))
    }
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [primaryPoster])

  const visibleComments = useMemo(
    () => (hideCommentSpoilers ? filterCommentsWithoutSpoilerTokens(comments) : comments),
    [comments, hideCommentSpoilers],
  )

  const filmIdForCollections =
    card.film_id != null && card.film_id > 0 ? card.film_id : null
  const filmIdForFollowingCommunity =
    filmIdForCollections ?? (card.film_id != null && card.film_id > 0 ? card.film_id : null)
  const filmCollectionsQuery = useQuery<CollectionSummary[], Error>({
    queryKey: filmCollectionsQueryKey(filmIdForCollections ?? 0),
    queryFn: async () => {
      const data = await getFilmCollections(filmIdForCollections as number)
      return data.items
    },
    enabled: auth.kind === 'ready' && filmIdForCollections != null,
    staleTime: 60_000,
  })
  const filmCollectionsItems: CollectionSummary[] | null =
    filmIdForCollections == null
      ? []
      : filmCollectionsQuery.isError
        ? []
        : (filmCollectionsQuery.data ?? null)

  const filmPassportQuery = useQuery({
    queryKey: ['film-passport', filmIdForCollections],
    queryFn: () => getFilmById(filmIdForCollections as number),
    enabled: auth.kind === 'ready' && filmIdForCollections != null,
    staleTime: 300_000,
  })
  const filmPassport = filmPassportQuery.data ?? null

  const quickAdd = useWatchlistQuickAdd()
  const [saveSheetOpen, setSaveSheetOpen] = useState(false)
  const [inWatchlist, setInWatchlist] = useState(false)
  const [plannedCardId, setPlannedCardId] = useState<number | null>(null)
  const [saveBusy, setSaveBusy] = useState(false)
  const [saveToast, setSaveToast] = useState<string | null>(null)
  const [saveToastActions, setSaveToastActions] = useState<
    Array<{ label: string; onClick: () => void }> | undefined
  >(undefined)

  const watchlistCardId = useMemo(() => {
    if (card.film_kinopoisk_id != null && card.film_kinopoisk_id > 0) {
      return `kp:${card.film_kinopoisk_id}`
    }
    if (card.external_id != null && card.external_id.trim() !== '') {
      return `${card.provider}:${card.external_id.trim()}`
    }
    return null
  }, [card.external_id, card.film_kinopoisk_id, card.provider])

  useEffect(() => {
    if (auth.kind !== 'ready' || watchlistCardId == null) {
      queueMicrotask(() => {
        setInWatchlist(false)
        setPlannedCardId(null)
      })
      return
    }
    let alive = true
    void getMyWatchlistPresence(watchlistCardId)
      .then((m) => {
        if (!alive) return
        setInWatchlist(m.in_watchlist)
      })
      .catch(() => {
        if (!alive) return
        setInWatchlist(false)
      })
    return () => {
      alive = false
    }
  }, [auth.kind, watchlistCardId])

  const dismissSaveToast = useCallback(() => {
    setSaveToast(null)
    setSaveToastActions(undefined)
  }, [])

  const handleWatchLater = useCallback(async () => {
    const binding = await watchlistBindingFromMovieCard(card)
    if (binding == null) {
      setSaveToast('Не удалось подготовить запись')
      setSaveToastActions(undefined)
      return
    }
    const result = await quickAdd.add(binding)
    if (!result.ok) {
      setSaveToast(result.error)
      setSaveToastActions(undefined)
      return
    }
    setInWatchlist(true)
    const plannedId = result.entry.planned_user_card_id ?? null
    setPlannedCardId(plannedId)
    setSaveSheetOpen(false)
    setSaveToast('Добавлено в «Позже»')
    setSaveToastActions([
      ...(plannedId != null
        ? [
            {
              label: 'Настроить',
              onClick: () => {
                dismissSaveToast()
                void navigate(`/cards/${plannedId}/edit-planned`)
              },
            },
          ]
        : []),
      {
        label: 'Отменить',
        onClick: () => {
          dismissSaveToast()
          void (async () => {
            try {
              await deleteMyWatchlistEntry(result.entry.entry_id)
              setInWatchlist(false)
              setPlannedCardId(null)
            } catch {
              setSaveToast('Не удалось убрать из «Позже»')
              setSaveToastActions(undefined)
            }
          })()
        },
      },
    ])
  }, [card, dismissSaveToast, navigate, quickAdd])

  const handleRemoveFromWatchlist = useCallback(async () => {
    if (watchlistCardId == null) return
    setSaveBusy(true)
    try {
      const presence = await getMyWatchlistPresence(watchlistCardId)
      if (presence.in_watchlist) {
        const entryId = await findWatchlistEntryId(watchlistCardId)
        if (entryId != null) {
          await deleteMyWatchlistEntry(entryId)
        }
      }
      setInWatchlist(false)
      setPlannedCardId(null)
      setSaveSheetOpen(false)
      setSaveToast('Убрано из «Позже»')
      setSaveToastActions(undefined)
    } catch {
      setSaveToast('Не удалось убрать из «Позже»')
      setSaveToastActions(undefined)
    } finally {
      setSaveBusy(false)
    }
  }, [watchlistCardId])

  const handleTrailerReminder = useCallback(async () => {
    if (filmIdForCollections == null || trailerReminderBusy || trailerReminderDone) return
    setTrailerReminderBusy(true)
    try {
      await putTrailerReminder(filmIdForCollections)
      setTrailerReminderDone(true)
      safeHapticSuccess()
    } catch {
      setSaveToast('Не удалось сохранить напоминание')
      setSaveToastActions(undefined)
    } finally {
      setTrailerReminderBusy(false)
    }
  }, [filmIdForCollections, trailerReminderBusy, trailerReminderDone])

  const primaryRateHref = isOwner
    ? `/cards/${card.id}/${isPlannedCard ? 'edit-planned' : 'edit'}`
    : null

  const posterFs = useFullscreenImageActivator({
    enabled: Boolean(primaryPoster),
    imageSrc: primaryPoster ?? '',
    imageAlt: primaryTitle,
    onSingleNavigate: null,
  })

  return (
    <>
      {saveSheetOpen ? (
        <CardSaveIntentSheet
          title={primaryTitle}
          posterUrl={primaryPoster}
          hasRatedCard={showCardRating}
          inWatchlist={inWatchlist}
          busy={quickAdd.busy || saveBusy}
          onClose={() => setSaveSheetOpen(false)}
          onRate={() => {
            setSaveSheetOpen(false)
            void navigate(plannedCardRateHref(card))
          }}
          onWatchLater={() => {
            void handleWatchLater()
          }}
          onOpenPlanned={
            plannedCardId != null
              ? () => {
                  setSaveSheetOpen(false)
                  void navigate(`/cards/${plannedCardId}`)
                }
              : undefined
          }
          onRemoveFromWatchlist={() => {
            void handleRemoveFromWatchlist()
          }}
        />
      ) : null}

      <MicroFunToast
        message={saveToast}
        onDismiss={dismissSaveToast}
        durationMs={saveToastActions != null ? 6000 : 3000}
        actions={saveToastActions}
      />

      <FilmDetailStickyBar
        visible={stickyVisible}
        title={primaryTitle}
        rating={showCardRating ? card.rating : null}
        onShare={
          cardDeepLinkUrl != null
            ? () => {
                void navigate(`/cards/${card.id}/share`, {
                  state: { shareOpenedFromCardDetail: true },
                })
              }
            : undefined
        }
      />
      <div className="space-y-3">
            <div className="filmony-card-detail-panel-enter group/poster overflow-hidden rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_94%,transparent)] shadow-[inset_0_1px_0_rgba(255,255,255,0.045)] contain-[paint]">
              {isPlannedCard ? (
                <div className="flex flex-wrap items-center gap-2 border-b border-[color-mix(in_srgb,var(--tgui--divider_color)_55%,transparent)] px-3.5 py-2 sm:px-4">
                  <PlannedCardBadge variant="ribbon" />
                </div>
              ) : null}
              <div ref={posterRef} className="relative w-full overflow-hidden bg-(--tgui--bg_color)">
                <div
                  {...posterFs.bindings}
                  aria-hidden
                  tabIndex={-1}
                  className="relative isolate w-full outline-none!"
                >
                {primaryPoster ? (
                  <img
                    src={primaryPoster}
                    alt={primaryTitle}
                    className="filmony-detail-poster-img motion-safe:group-hover/poster:scale-1.02 pointer-events-none relative z-0 block h-auto w-full max-w-none bg-(--tgui--divider_color) motion-safe:origin-top motion-safe:transition-transform motion-safe:duration-1100 motion-safe:ease-out"
                  />
                ) : (
                  <div className="flex min-h-40 w-full items-center justify-center px-4 py-12 text-sm text-(--tgui--hint_color)">
                    Нет постера
                  </div>
                )}
                <div
                  className="pointer-events-none absolute inset-x-0 bottom-0 h-28 bg-linear-to-t from-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_96%,transparent)] via-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_35%,transparent)] to-transparent"
                  aria-hidden
                />
                {showCardRating ? (
                  <div className="pointer-events-none absolute top-2.5 left-2.5 z-10 sm:top-3.5 sm:left-3.5">
                    <div className="relative flex size-21 items-center justify-center sm:size-21.5">
                      {hasCardAudio ? (
                        <MovieCardRatingAudioVisualizer
                          audio={cardAttachedAudio}
                          audioUrl={cardAudioUrlTrimmed}
                          ringColor={palette.ring}
                          compact
                        />
                      ) : null}
                      <div
                        className="filmony-detail-rating-ring relative z-10 flex size-14.5 shrink-0 flex-col items-center justify-center gap-px rounded-full border-2 bg-[color-mix(in_srgb,var(--filmony-void,#0a1018)_88%,transparent)] shadow-[0_8px_18px_rgba(0,0,0,0.3)] backdrop-blur-sm sm:size-15"
                        style={{
                          borderColor: palette.ring,
                          color: palette.text,
                        }}
                      >
                        <span className="text-[7px] leading-none font-semibold tracking-[0.12em] text-(--tgui--hint_color) uppercase sm:text-[7.5px]">
                          Оценка
                        </span>
                        <span className="text-[1.05rem] leading-none font-extrabold tracking-tight tabular-nums sm:text-[1.1rem]">
                          {formatRating(card.rating)}
                        </span>
                      </div>
                    </div>
                  </div>
                ) : null}
                {isOwner && showCardRating ? (
                  <div className="pointer-events-none absolute top-3 left-19 z-10 sm:top-3.5 sm:left-21">
                    <ContrarianBadge
                      rating={card.rating}
                      communityAvgRating={card.community_avg_rating}
                      isContrarian={card.is_contrarian}
                    />
                  </div>
                ) : null}
                {hasCardAudio ? (
                  <div className="absolute right-3 bottom-3 z-10 sm:right-4 sm:bottom-4">
                    <div className="filmony-detail-poster-audio-pill pointer-events-auto flex flex-col items-stretch">
                      <MovieCardAudioPlayer
                        cardId={card.id}
                        variant="compact"
                        audioUrl={cardAudioUrlTrimmed}
                        onAttachedAudioElement={onCardAttachedAudio}
                        className="items-center"
                      />
                    </div>
                  </div>
                ) : null}
                </div>
                {posterFs.overlay}
              </div>
              <div className="px-3.5 pt-4 pb-3 sm:px-4">
                <div className="flex items-start gap-2">
                  <div className="min-w-0 flex-1 pr-1">
                    <Title level="2" weight="2" className="text-[1.15rem]! leading-snug! sm:text-[1.2rem]!">
                      {primaryTitle}
                    </Title>
                    {isPlannedCard ? (
                      <p className="mt-1 text-sm leading-snug text-(--tgui--hint_color)">
                        Ещё не посмотрел — в списке «Позже»
                      </p>
                    ) : null}
                    <div className="mt-2">
                      <WatchlistOverlapAnchorBanner
                        anchor={cardOverlapAnchor}
                        enabled={!showCardRating || isPlannedCard}
                        inViewerWatchlist={isPlannedCard && isOwner ? true : false}
                      />
                    </div>
                    <div className="mt-2 flex min-w-0 flex-wrap items-center gap-1.5">
                      {detailCardAuthor != null ? (
                        <>
                          <CardAuthorAvatarLink author={detailCardAuthor} />
                          <RatingStreakAuthorBadge
                            streakByUserId={streakByUserId}
                            authorId={detailCardAuthor.id}
                          />
                        </>
                      ) : null}
                      <OscarReleaseYearLabel
                        label={movieCardReleasePrimaryLabel(card)}
                        badge={oscarBadge}
                        releaseYear={card.release_year ?? card.film_year}
                        variant="inline"
                      />
                      <CardCategoryChip category={card.category} />
                    </div>
                    <details className="group/meta mt-2 rounded-xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_55%,transparent)] px-2.5 py-2">
                      <summary className="cursor-pointer text-[11px] font-semibold text-(--tgui--link_color) marker:content-none">
                        КП · жанры · паспорт фильма
                      </summary>
                      <div className="mt-2 space-y-2 border-t border-(--tgui--divider_color) pt-2">
                        {card.film_primary_director_kinopoisk_id != null &&
                        card.film_primary_director_name != null &&
                        card.film_primary_director_name.trim() !== '' ? (
                          <DirectorChip
                            kinopoiskId={card.film_primary_director_kinopoisk_id}
                            name={card.film_primary_director_name}
                            size="sm"
                            className="max-w-full min-w-0"
                          />
                        ) : null}
                        {card.film_franchise_key != null &&
                        card.film_franchise_label != null &&
                        card.film_franchise_label.trim() !== '' ? (
                          <FranchiseChip
                            franchiseKey={card.film_franchise_key}
                            label={card.film_franchise_label}
                            size="sm"
                            className="max-w-full min-w-0"
                          />
                        ) : null}
                        <FilmGenreChips genres={card.film_genres} size="sm" />
                        {filmPassport ? (
                          <FilmCatalogMetadata
                            film={filmPassport}
                            size="sm"
                            variant="compact"
                            onTrailerReminder={
                              filmIdForCollections != null &&
                              (filmPassport.trailer_youtube_url?.trim() ?? '') === ''
                                ? () => void handleTrailerReminder()
                                : undefined
                            }
                            trailerReminderBusy={trailerReminderBusy}
                            trailerReminderDone={trailerReminderDone}
                          />
                        ) : null}
                      </div>
                    </details>
                    <FilmSynopsisBlock
                      shortDescription={synopsisShort}
                      description={card.film_description ?? null}
                      maxLines={2}
                      className="mt-2"
                    />
                  </div>
                  <div className="flex shrink-0 items-center gap-0.5 pt-0.5">
                    {filmPassport?.trailer_youtube_url ? (
                      <FilmTrailerIconButton trailerYoutubeUrl={filmPassport.trailer_youtube_url} />
                    ) : null}
                    {showKinopoiskLink ? (
                      <IconButton
                        type="button"
                        size="s"
                        mode="gray"
                        aria-label="Открыть страницу темы на Кинопоиске"
                        onClick={() => {
                          const url = kinopoiskTitleUrlFromCard(
                            card.film_kinopoisk_id,
                            card.provider,
                            card.external_id,
                          )
                          if (url != null) openExternalUrl(url)
                        }}
                      >
                        <span className="relative z-1 flex h-[18px] min-w-[18px] items-center justify-center rounded-[4px] bg-[#ff6600] px-[3px] text-[8px] leading-none font-black tracking-tight text-white">
                          КП
                        </span>
                      </IconButton>
                    ) : null}
                    {cardDeepLinkUrl != null ? (
                      <IconButton
                        type="button"
                        size="s"
                        mode="gray"
                        aria-label="Скопировать ссылку на карточку"
                        onClick={() => {
                          void (async () => {
                            const ok = await copyTextToClipboard(cardDeepLinkUrl)
                            if (ok) {
                              safeHapticSuccess()
                            }
                          })()
                        }}
                      >
                        <Link2 className="relative z-1 block size-[18px]" strokeWidth={1.75} aria-hidden />
                      </IconButton>
                    ) : null}
                    {isOwner ? (
                      <FavoriteCardHeartButton
                        cardId={card.id}
                        isFavorite={card.is_favorite ?? false}
                        onFavoriteChange={(next) =>
                          setCard((prev) => (prev ? { ...prev, is_favorite: next } : prev))
                        }
                      />
                    ) : null}
                    {isOwner ? (
                      <IconButton
                        type="button"
                        size="s"
                        mode="gray"
                        aria-label="Поделиться карточкой"
                        onClick={() =>
                          void navigate(`/cards/${card.id}/share`, {
                            state: { shareOpenedFromCardDetail: true },
                          })
                        }
                      >
                        <Share2 className="relative z-1 block size-4.5" strokeWidth={1.75} aria-hidden />
                      </IconButton>
                    ) : viewerId != null ? (
                      <IconButton
                        type="button"
                        size="s"
                        mode="gray"
                        aria-label="Оценить или сохранить в «Позже»"
                        onClick={() => setSaveSheetOpen(true)}
                      >
                        <BookmarkPlus className="relative z-1 block size-4.5" strokeWidth={1.75} aria-hidden />
                      </IconButton>
                    ) : null}
                  </div>
                </div>
                {auth.kind === 'ready' ? (
                <div className="mt-3">
                  <FilmDetailActionBar
                    primary={
                      isOwner && primaryRateHref != null ? (
                        <Link to={primaryRateHref} className="no-underline">
                          <Button stretched>
                            {showCardRating && !isPlannedCard ? 'Изменить оценку' : 'Оценка и теги'}
                          </Button>
                        </Link>
                      ) : (
                        <Button stretched onClick={() => setSaveSheetOpen(true)}>
                          Оценка и теги
                        </Button>
                      )
                    }
                    onWatchLater={
                      auth.kind === 'ready' && watchlistCardId != null && !isPlannedCard
                        ? inWatchlist
                          ? () => void handleRemoveFromWatchlist()
                          : () => void handleWatchLater()
                        : auth.kind === 'ready' && !isOwner
                          ? () => setSaveSheetOpen(true)
                          : undefined
                    }
                    watchLaterLabel={
                      inWatchlist
                        ? saveBusy
                          ? 'Убираем…'
                          : 'Убрать из «Позже»'
                        : quickAdd.busy
                          ? 'Добавляем…'
                          : 'В позже'
                    }
                    watchLaterDisabled={quickAdd.busy || saveBusy}
                    onShare={
                      cardDeepLinkUrl != null
                        ? () => {
                            void navigate(`/cards/${card.id}/share`, {
                              state: { shareOpenedFromCardDetail: true },
                            })
                          }
                        : undefined
                    }
                  />
                </div>
                ) : null}
                {card.user_id != null ? (
                  <div className="mt-3 min-w-0 border-t border-[color-mix(in_srgb,var(--tgui--divider_color)_55%,transparent)] pt-2.5">
                    <ReactionStrip
                      compact
                      compactTight
                      targetKind="movie_card"
                      targetId={card.id}
                      summary={card.reactions}
                      onSummaryChange={(next: ReactionSummary) =>
                        setCard((prev) => (prev ? { ...prev, reactions: next } : prev))
                      }
                    />
                  </div>
                ) : null}
              </div>
            </div>

            {!isPlannedCard ? (
              <FollowingRatingsPanel
                compact
                className="filmony-card-detail-panel-enter filmony-card-detail-panel-enter--delay-1"
                rows={followingRatings}
                viewerRating={isOwner && showCardRating ? card.rating : undefined}
                communityLink={
                  card.provider === 'rawg' && card.catalog_item_id != null && card.catalog_item_id > 0
                    ? {
                        to: `/catalog/${encodeURIComponent(String(card.catalog_item_id))}`,
                      }
                    : filmIdForFollowingCommunity != null
                      ? {
                          to: `/films/${encodeURIComponent(String(filmIdForFollowingCommunity))}`,
                          label: 'Все оценки →',
                        }
                      : null
                }
              />
            ) : null}

            <section className="filmony-card-detail-panel-enter filmony-card-detail-panel-enter--delay-1 rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_94%,transparent)] p-3.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.04)] sm:p-4">
              <p className="text-[10px] font-semibold tracking-[0.2em] text-(--tgui--hint_color) uppercase">Теги</p>
              <div className="mt-2.5 flex flex-wrap gap-2">
                <span className="motion-safe:active:scale-0.97 rounded-full bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,var(--filmony-surface,#111b27))] px-3 py-1.5 text-xs font-medium text-(--tgui--text_color) shadow-[inset_0_1px_0_rgba(255,255,255,0.06)] transition duration-200">
                  {COMPANY_LABELS[card.company]}
                </span>
                {!isPlannedCard ? (
                  <>
                    <span className="motion-safe:active:scale-0.97 rounded-full border border-[color-mix(in_srgb,var(--tgui--divider_color)_80%,transparent)] bg-transparent px-3 py-1.5 text-xs font-medium text-(--tgui--text_color) transition duration-200">
                      {MOOD_BEFORE_LABELS[card.mood_before]}
                    </span>
                    <span className="motion-safe:active:scale-0.97 rounded-full bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_32%,var(--filmony-elevated,#182433))] px-3 py-1.5 text-xs font-semibold text-(--filmony-ink,#06090d) shadow-[0_1px_0_rgba(255,255,255,0.12)] transition duration-200">
                      {MOOD_AFTER_LABELS[card.mood_after]}
                    </span>
                  </>
                ) : null}
              </div>
              {!isPlannedCard ? (
                <>
                  <p className="mt-3.5 text-[10px] font-semibold tracking-[0.2em] text-(--tgui--hint_color) uppercase">Свои теги</p>
                  <div className="mt-2 flex flex-wrap gap-2">
                    {card.custom_tags.length > 0 ? (
                      card.custom_tags.map((tag) => (
                        <span
                          key={tag}
                          className="motion-safe:active:scale-0.98 rounded-lg border border-[color-mix(in_srgb,var(--tgui--divider_color)_90%,transparent)] bg-(--tgui--bg_color) px-2.5 py-1 text-xs transition duration-200 motion-safe:hover:border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_35%,transparent)] motion-safe:hover:shadow-[0_0_0_1px_color-mix(in_srgb,var(--filmony-mint,#5eead4)_18%,transparent)]"
                        >
                          {tag}
                        </span>
                      ))
                    ) : (
                      <span className="text-xs text-(--tgui--hint_color)">Пока нет собственных тегов</span>
                    )}
                  </div>
                </>
              ) : null}
              {showWatchNote ? (
                <>
                  <p className="mt-3.5 text-[10px] font-semibold tracking-[0.2em] text-(--tgui--hint_color) uppercase">Заметка к карточке</p>
                  <p className="mt-2 text-sm leading-relaxed wrap-break-word whitespace-pre-wrap text-(--tgui--text_color)">
                    <CommentBodyWithReactionTokens text={watchNoteText} />
                  </p>
                </>
              ) : null}
              {isPlannedCard ? (
                <PlannedWatchPartnersList
                  partners={card.planned_watch_partners ?? []}
                  className="mt-3.5"
                />
              ) : null}
              {isPlannedCard && isOwner ? (
                <Button
                  type="button"
                  size="m"
                  stretched
                  className="mt-4!"
                  onClick={() => {
                    void navigate(plannedCardRateHref(card))
                  }}
                >
                  Поставить оценку
                </Button>
              ) : null}
            </section>

            {filmIdForCollections != null ? (
              <FilmCollectionsStrip
                className="filmony-card-detail-panel-enter filmony-card-detail-panel-enter--delay-2 mt-3"
                items={filmCollectionsItems}
              />
            ) : null}

            <p className="mt-3 flex items-center justify-between gap-2 px-0.5">
              <span className="text-[10px] font-semibold tracking-[0.2em] text-(--tgui--hint_color) uppercase">
                Комментарии
              </span>
              <button
                type="button"
                className={`rounded-full border px-2.5 py-1 text-[11px] font-medium ${
                  hideCommentSpoilers
                    ? 'border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_45%,var(--tgui--divider_color))] bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_12%,transparent)] text-(--tgui--text_color)'
                    : 'border-(--tgui--divider_color) text-(--tgui--hint_color)'
                }`}
                aria-pressed={hideCommentSpoilers}
                onClick={() => setHideCommentSpoilers((v) => !v)}
              >
                Без спойлеров
              </button>
            </p>
            <CommentThreadSection
              comments={visibleComments}
              commentsById={commentsById}
              commentsLoading={commentsLoading}
              commentsError={commentsError}
              commentsNextCursor={commentsNextCursor}
              loadComments={loadComments}
              replyTo={replyTo}
              setReplyTo={setReplyTo}
              viewerId={viewerId}
              submitBusy={submitBusy}
              jumpBusy={jumpBusy}
              highlightCommentId={highlightCommentId}
              setCommentRef={setCommentRef}
              handleJumpToParent={handleJumpToParent}
              handleCreateComment={handleCreateComment}
              commentText={commentText}
              onCommentTextChange={onCommentTextChange}
              onCommentKeyDown={onCommentKeyDown}
              onCommentKeyUp={onCommentKeyUp}
              onCommentSelect={onCommentSelect}
              commentTextAreaRef={commentTextAreaRef}
              commentDraftInlineCardRefs={commentDraftInlineCardRefs}
              insertReactionIntoComment={insertReactionIntoComment}
              toggleSpoilerInComment={toggleSpoilerInComment}
              insertMovieCardIntoComment={insertMovieCardIntoComment}
              charsLeft={charsLeft}
              commentMentionAnchorRef={commentMentionAnchorRef}
              commentMentionPicker={commentMentionPicker}
              commentMentionHighlightIdx={commentMentionHighlightIdx}
              commentMentionFiltered={commentMentionFiltered}
              commentMentionPopoverLayout={commentMentionPopoverLayout}
              followingMentionItems={followingMentionItems}
              followingMentionQueryPending={followingMentionQueryPending}
              followingMentionQueryError={followingMentionQueryError}
              onPickCommentMention={onPickCommentMention}
              onDismissCommentMention={onDismissCommentMention}
              commentShortcodeAnchorRef={commentShortcodeAnchorRef}
              commentShortcodePicker={commentShortcodePicker}
              commentShortcodeHighlightIdx={commentShortcodeHighlightIdx}
              commentShortcodeFiltered={commentShortcodeFiltered}
              commentShortcodePopoverLayout={commentShortcodePopoverLayout}
              commentShortcodeCatalogPending={commentShortcodeCatalogPending}
              onPickCommentShortcode={onPickCommentShortcode}
              onDismissCommentShortcode={onDismissCommentShortcode}
              streakByUserId={streakByUserId}
              editingCommentId={editingCommentId}
              editText={editText}
              setEditText={setEditText}
              editBusy={editBusy}
              deleteCommentBusyId={deleteCommentBusyId}
              onStartEditComment={onStartEditComment}
              onCancelEditComment={onCancelEditComment}
              onSaveEditComment={(comment) => void onSaveEditComment(comment.id, comment.image_url ?? null)}
              onDeleteComment={onDeleteComment}
              setComments={setComments}
              reactionTargetKind="movie_card_comment"
              commentImageUrl={commentImageUrl}
              setCommentImageUrl={setCommentImageUrl}
              commentImageUploadBusy={commentImageUploadBusy}
              commentImageFileInputRef={commentImageFileInputRef}
              handlePickCommentImage={handlePickCommentImage}
              handleCommentImageFileChange={handleCommentImageFileChange}
              onPublishToFeed={(comment) => {
                const d = movieCardCommentDerivedFields(comment)
                const payload: OpenComposeFeedPostPayload = {
                  sourceCommentId: d.id,
                  referencedMovieCardId: card.id,
                  sourceCommentImageUrl: d.sourceCommentImageUrl,
                  sourceCommentPreviewAuthorLabel: commentAuthorLabel(comment.author),
                  sourceCommentPreviewText: d.text,
                  sourceCommentReferencedMovieCards: d.referenced_movie_cards ?? null,
                  sourceCommentReferencedMentions: d.referenced_mentions ?? null,
                }
                openCompose(payload)
              }}
            />
          </div>
    </>
  )
}
