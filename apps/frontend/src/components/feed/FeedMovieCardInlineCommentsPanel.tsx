import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type KeyboardEventHandler,
  type MouseEventHandler,
} from 'react'

import { createMovieCardComment, listAllMovieCardComments, type WatchedInlinePickerItem } from '../../api/cardApi'
import { ApiError, formatApiDetail } from '../../api/client'
import type { FeedMovieCard, MovieCardComment, ReactionSummary } from '../../api/profileTypes'
import {
  COMMENT_BODY_MAX_LEN,
  insertSnippetAtCaret,
  movieCardRefTokenFromId,
  reactionTokenForInsert,
} from '../../lib/commentReactionTokens'
import { toggleSpoilerAtSelection } from '../../lib/spoilerTokens'
import { safeHapticSuccess } from '../../lib/safeHaptic'
import { useFeedCardAuthorBadges } from '../../hooks/useFeedCardAuthorBadges'
import { useFeedInlineCommentsPanel } from '../../hooks/useFeedInlineCommentsPanel'
import { useCommentScrollHighlight } from '../../hooks/useCommentScrollHighlight'
import { useReactionShortcodePicker } from '../../hooks/useReactionShortcodePicker'
import {
  clearInlineCommentDraft,
  readInlineCommentDraft,
  writeInlineCommentDraft,
} from '../../lib/inlineCommentDraftStorage'
import { EngagementCommentsExpandedPanel } from './EngagementCommentsRow'

export type FeedMovieCardInlineCommentsPanelProps = {
  card: FeedMovieCard
  /** Latest count from feed card chrome (optimistic bumps). */
  commentsCount?: number
  viewerUserId: string | null
  isOwnCard: boolean
  onCommentsState: (
    cardId: number,
    next: { comments_count: number; comments_preview: MovieCardComment[] },
  ) => void
  onPanelCommentsChange?: (comments: MovieCardComment[]) => void
  cardHref: string
  stopNav: MouseEventHandler
  stopNavKeepFocus: MouseEventHandler
}

export function FeedMovieCardInlineCommentsPanel({
  card,
  commentsCount = card.comments_count,
  viewerUserId,
  isOwnCard,
  onCommentsState,
  onPanelCommentsChange,
  cardHref,
  stopNav,
  stopNavKeepFocus,
}: FeedMovieCardInlineCommentsPanelProps) {
  const draftTextareaRef = useRef<HTMLTextAreaElement>(null)
  const [draft, setDraft] = useState(() => readInlineCommentDraft('movie_card', card.id))
  const [draftInlineCardRefs, setDraftInlineCardRefs] = useState(
    () => new Map<number, { film_title: string; film_year: number | null }>(),
  )
  const [submitBusy, setSubmitBusy] = useState(false)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [previewReactions, setPreviewReactions] = useState<Record<number, ReactionSummary>>({})

  useEffect(() => {
    writeInlineCommentDraft('movie_card', card.id, draft)
  }, [card.id, draft])

  const applyDraftShortcodePick = useCallback((nextValue: string, caret: number) => {
    setDraft(nextValue)
    const el = draftTextareaRef.current
    queueMicrotask(() => {
      el?.focus()
      el?.setSelectionRange(caret, caret)
    })
  }, [])

  const {
    anchorRef: draftShortcodeAnchorRef,
    picker: draftShortcodePicker,
    highlightIdx: draftShortcodeHighlightIdx,
    filtered: draftShortcodeFiltered,
    popoverLayout: draftShortcodePopoverLayout,
    syncFromValue: syncDraftShortcodeFromValue,
    pick: pickDraftShortcode,
    dismiss: dismissDraftShortcode,
    handleKeyDown: handleDraftShortcodeKeyDown,
    catalogPending: draftShortcodeCatalogPending,
  } = useReactionShortcodePicker({
    value: draft,
    fieldRef: draftTextareaRef,
    maxLen: COMMENT_BODY_MAX_LEN,
    onApply: applyDraftShortcodePick,
  })

  const listAllComments = useCallback(
    (cardId: number) => listAllMovieCardComments(cardId),
    [],
  )

  const {
    panelComments,
    setPanelComments,
    panelLoading,
    panelError,
    previewCommentsById,
  } = useFeedInlineCommentsPanel<MovieCardComment>({
    postId: card.id,
    commentsCount: card.comments_count,
    open: true,
    listAllComments,
  })

  useEffect(() => {
    onPanelCommentsChange?.(panelComments)
  }, [onPanelCommentsChange, panelComments])

  const { highlightCommentId, setCommentRef, scrollToComment } = useCommentScrollHighlight()

  const panelCommentAuthorIds = useMemo(
    () => panelComments.map((comment) => comment.author.id),
    [panelComments],
  )

  const { knowledgeByOwnerId, streakByUserId } = useFeedCardAuthorBadges({
    scopeKey: `movie_card:${card.id}`,
    tasteQuizOwnerIds: isOwnCard ? [] : [card.user_id],
    streakUserIds: [card.user_id],
    panelCommentAuthorIds,
  })

  const mergedPreviewAfterCreate = useCallback(
    (incoming: MovieCardComment) => {
      const nextCount = commentsCount + 1
      const merged = [...card.comments_preview, incoming].sort((a, b) => a.id - b.id).slice(-3)
      onCommentsState(card.id, { comments_count: nextCount, comments_preview: merged })
    },
    [card.comments_preview, card.id, commentsCount, onCommentsState],
  )

  const send = useCallback(async () => {
    const text = draft.trim()
    if (text.length === 0) return
    setSubmitBusy(true)
    setSubmitError(null)
    try {
      const created = await createMovieCardComment(card.id, { text })
      setPanelComments((prev) => {
        if (prev.some((c) => c.id === created.id)) return prev
        return [...prev, created].sort((a, b) => a.id - b.id)
      })
      mergedPreviewAfterCreate(created)
      setDraft('')
      setDraftInlineCardRefs(new Map())
      clearInlineCommentDraft('movie_card', card.id)
      dismissDraftShortcode()
      safeHapticSuccess()
    } catch (e) {
      setSubmitError(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось отправить')
    } finally {
      setSubmitBusy(false)
    }
  }, [card.id, dismissDraftShortcode, draft, mergedPreviewAfterCreate, setPanelComments])

  const charsLeft = COMMENT_BODY_MAX_LEN - draft.length

  const handleDraftChange = useCallback(
    (value: string) => {
      const next = value.slice(0, COMMENT_BODY_MAX_LEN)
      setDraft(next)
      queueMicrotask(() => {
        syncDraftShortcodeFromValue(next)
      })
    },
    [syncDraftShortcodeFromValue],
  )

  const handleDraftKeyDown: KeyboardEventHandler<HTMLTextAreaElement | HTMLInputElement> = useCallback(
    (event) => {
      if (draftShortcodePicker != null) {
        handleDraftShortcodeKeyDown(event)
        return
      }
      if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault()
        void send()
      }
    },
    [draftShortcodePicker, handleDraftShortcodeKeyDown, send],
  )

  const insertReactionToken = useCallback((reactionTypeId: number, shortcode: string) => {
    dismissDraftShortcode()
    const token = reactionTokenForInsert(reactionTypeId, shortcode)
    const el = draftTextareaRef.current
    const inserted = insertSnippetAtCaret(
      draft,
      el?.selectionStart ?? null,
      el?.selectionEnd ?? null,
      token,
      COMMENT_BODY_MAX_LEN,
    )
    if (inserted == null) return
    setDraft(inserted.nextValue)
    const caret = inserted.caret
    queueMicrotask(() => {
      el?.focus()
      el?.setSelectionRange(caret, caret)
    })
  }, [dismissDraftShortcode, draft])

  const insertMovieCardInline = useCallback((row: WatchedInlinePickerItem) => {
    dismissDraftShortcode()
    const token = movieCardRefTokenFromId(row.movie_card_id)
    const el = draftTextareaRef.current
    const inserted = insertSnippetAtCaret(
      draft,
      el?.selectionStart ?? null,
      el?.selectionEnd ?? null,
      token,
      COMMENT_BODY_MAX_LEN,
    )
    if (inserted == null) return
    setDraft(inserted.nextValue)
    setDraftInlineCardRefs((prev) => {
      const next = new Map(prev)
      next.set(row.movie_card_id, { film_title: row.film_title, film_year: row.film_year })
      return next
    })
    const caret = inserted.caret
    queueMicrotask(() => {
      el?.focus()
      el?.setSelectionRange(caret, caret)
    })
  }, [dismissDraftShortcode, draft])

  const toggleSpoilerInDraft = useCallback(() => {
    dismissDraftShortcode()
    const el = draftTextareaRef.current
    const toggled = toggleSpoilerAtSelection(
      draft,
      el?.selectionStart ?? null,
      el?.selectionEnd ?? null,
      COMMENT_BODY_MAX_LEN,
    )
    if (toggled == null) return
    setDraft(toggled.nextValue)
    const caret = toggled.caret
    queueMicrotask(() => {
      el?.focus()
      el?.setSelectionRange(caret, caret)
    })
  }, [dismissDraftShortcode, draft])

  const handleInlineReply = useCallback(() => {
    draftTextareaRef.current?.focus()
  }, [])

  const handleJumpToParent = useCallback(
    (parentCommentId: number) => {
      scrollToComment(parentCommentId)
    },
    [scrollToComment],
  )

  return (
    <EngagementCommentsExpandedPanel
      commentsCount={commentsCount}
      panelComments={panelComments}
      previewCommentsById={previewCommentsById}
      panelLoading={panelLoading}
      panelError={panelError}
      detailHref={cardHref}
      detailLinkState={{ fromFeed: true }}
      viewerUserId={viewerUserId}
      knowledgeByAuthor={knowledgeByOwnerId}
      streakByUserId={streakByUserId}
      previewReactions={previewReactions}
      onPreviewReactionChange={(commentId, next) =>
        setPreviewReactions((prev) => ({ ...prev, [commentId]: next }))
      }
      commentReactionTargetKind="movie_card_comment"
      setCommentRef={setCommentRef}
      highlightCommentId={highlightCommentId}
      onJumpToParent={handleJumpToParent}
      onReply={handleInlineReply}
      draft={draft}
      onDraftChange={handleDraftChange}
      draftTextareaRef={draftTextareaRef}
      draftInlineCardRefs={draftInlineCardRefs}
      onDraftKeyDown={handleDraftKeyDown}
      onInsertReaction={insertReactionToken}
      onToggleSpoiler={toggleSpoilerInDraft}
      onInsertMovieCard={insertMovieCardInline}
      onSubmit={() => void send()}
      submitBusy={submitBusy}
      submitError={submitError}
      charsLeft={charsLeft}
      stopNav={stopNav}
      stopNavKeepFocus={stopNavKeepFocus}
      detailFallbackLabel="Открыть карточку"
      shortcodeAnchorRef={draftShortcodeAnchorRef}
      shortcodePicker={draftShortcodePicker}
      shortcodeHighlightIdx={draftShortcodeHighlightIdx}
      shortcodeFiltered={draftShortcodeFiltered}
      shortcodePopoverLayout={draftShortcodePopoverLayout}
      shortcodeCatalogPending={draftShortcodeCatalogPending}
      onPickShortcode={pickDraftShortcode}
      onDismissShortcode={dismissDraftShortcode}
    />
  )
}
