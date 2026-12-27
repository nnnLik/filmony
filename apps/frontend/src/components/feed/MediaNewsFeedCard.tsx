import { Title } from '@telegram-apps/telegram-ui'
import {
  memo,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent,
  type KeyboardEventHandler,
  type MouseEventHandler,
} from 'react'
import { useNavigate } from 'react-router'

import { ApiError, formatApiDetail } from '../../api/client'
import type { WatchedInlinePickerItem } from '../../api/cardApi'
import type { MediaNewsInFeed } from '../../api/feedListPageTypes'
import {
  createMediaNewsComment,
  listAllMediaNewsComments,
} from '../../api/mediaNewsApi'
import type { MediaNewsComment, ReactionSummary } from '../../api/profileTypes'
import { MentionProfileLookupProvider } from '../../context/MentionProfileLookupProvider'
import {
  COMMENT_BODY_MAX_LEN,
  insertSnippetAtCaret,
  movieCardRefTokenFromId,
  reactionTokenForInsert,
} from '../../lib/commentReactionTokens'
import { useReactionShortcodePicker } from '../../hooks/useReactionShortcodePicker'
import { toggleSpoilerAtSelection } from '../../lib/spoilerTokens'
import { authorLikeToMentionRow } from '../../lib/mentionProfileLookupUtils'
import {
  prefetchMediaNewsDetail,
  storePrefetchedMediaNews,
} from '../../lib/detailResourcePrefetch'
import { safeHapticSuccess } from '../../lib/safeHaptic'
import { useFeedCardAuthorBadges } from '../../hooks/useFeedCardAuthorBadges'
import { useFeedInlineCommentsPanel } from '../../hooks/useFeedInlineCommentsPanel'
import { useCommentScrollHighlight } from '../../hooks/useCommentScrollHighlight'
import { fromFeedNavigationState } from '../../lib/feedScrollRestore'
import {
  clearInlineCommentDraft,
  readInlineCommentDraft,
  writeInlineCommentDraft,
} from '../../lib/inlineCommentDraftStorage'
import { EngagementCommentsRow } from './EngagementCommentsRow'
import { resolveFeedReasonLines } from '../../lib/feedNewsActions'
import { FeedReasonBanner } from './FeedReasonBanner'
import { MediaNewsFeedActions } from './MediaNewsFeedActions'
import { MediaNewsTagRow } from './MediaNewsTagRow'

export type MediaNewsFeedCardProps = {
  item: MediaNewsInFeed
  viewerUserId?: string | null
  linkToDetail?: boolean
  inlineComments?: boolean
  onCommentsState?: (
    newsId: number,
    next: { comments_count: number; comments_preview: MediaNewsComment[] },
  ) => void
  onItemUpdated?: (item: MediaNewsInFeed) => void
}

function MediaNewsFeedCardBody({
  summary,
  linkToDetail,
}: {
  summary: string
  linkToDetail: boolean
}) {
  const clampRef = useRef<HTMLParagraphElement>(null)
  const [expanded, setExpanded] = useState(false)
  const [hasMore, setHasMore] = useState(false)
  const trimmed = summary.trim()

  const clampWhenCollapsed = linkToDetail ? 'line-clamp-3' : 'line-clamp-4'

  useEffect(() => {
    let alive = true
    if (expanded || trimmed === '') {
      const id = requestAnimationFrame(() => {
        if (alive) setHasMore(false)
      })
      return () => {
        cancelAnimationFrame(id)
        alive = false
      }
    }
    const el = clampRef.current
    if (el == null) return
    const id = requestAnimationFrame(() => {
      if (!alive || el == null) return
      setHasMore(el.scrollHeight > el.clientHeight + 2)
    })
    return () => {
      cancelAnimationFrame(id)
      alive = false
    }
  }, [expanded, trimmed])

  if (trimmed === '') return null

  return (
    <div className="px-0.5">
      <p
        ref={clampRef}
        className={`text-[13px] leading-relaxed text-(--tgui--text_color) ${
          !expanded ? clampWhenCollapsed : ''
        }`}
      >
        {summary}
      </p>
      {hasMore && !expanded ? (
        <button
          type="button"
          className="mt-1 text-xs font-medium text-(--tgui--link_color)"
          onClick={(e) => {
            e.stopPropagation()
            setExpanded(true)
          }}
        >
          {linkToDetail ? 'Ещё' : 'Развернуть'}
        </button>
      ) : null}
      {!linkToDetail && expanded ? (
        <button
          type="button"
          className="mt-1 text-xs font-medium text-(--tgui--link_color)"
          onClick={(e) => {
            e.stopPropagation()
            setExpanded(false)
          }}
        >
          Свернуть
        </button>
      ) : null}
    </div>
  )
}

function MediaNewsFeedCardComponent({
  item,
  viewerUserId = null,
  linkToDetail = true,
  inlineComments = true,
  onCommentsState,
  onItemUpdated,
}: MediaNewsFeedCardProps) {
  const navigate = useNavigate()
  const { id, title, summary, image_url, link, source_slug, source_label } = item
  const authenticated = viewerUserId != null && viewerUserId.trim() !== ''
  const reasonLines =
    authenticated && linkToDetail === false
      ? resolveFeedReasonLines(item.feed_reason_lines)
      : []
  const detailHref = `/media-news/${id}`

  const warmDetail = useCallback(() => {
    if (linkToDetail) prefetchMediaNewsDetail(id)
  }, [id, linkToDetail])

  const draftTextareaRef = useRef<HTMLTextAreaElement>(null)
  const [draft, setDraft] = useState(() => readInlineCommentDraft('media_news', id))
  const [draftInlineCardRefs, setDraftInlineCardRefs] = useState(
    () => new Map<number, { film_title: string; film_year: number | null }>(),
  )
  const [submitBusy, setSubmitBusy] = useState(false)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [commentsPreviewOpen, setCommentsPreviewOpen] = useState(false)
  const [reactionSync, setReactionSync] = useState(() => ({
    newsId: item.id,
    reactions: item.reactions,
  }))
  const [newsReaction, setNewsReaction] = useState<ReactionSummary | undefined>(() => item.reactions)
  if (item.id !== reactionSync.newsId || item.reactions !== reactionSync.reactions) {
    setReactionSync({ newsId: item.id, reactions: item.reactions })
    setNewsReaction(item.reactions)
  }

  const [previewSync, setPreviewSync] = useState(() => ({
    newsId: item.id,
    comments_preview: item.comments_preview,
  }))
  const [previewReactions, setPreviewReactions] = useState<Record<number, ReactionSummary>>({})
  if (item.id !== previewSync.newsId || item.comments_preview !== previewSync.comments_preview) {
    setPreviewSync({ newsId: item.id, comments_preview: item.comments_preview })
    setPreviewReactions({})
  }

  const [commentsCountSync, setCommentsCountSync] = useState(() => ({
    newsId: item.id,
    comments_count: item.comments_count,
  }))
  if (
    item.id !== commentsCountSync.newsId ||
    item.comments_count !== commentsCountSync.comments_count
  ) {
    setCommentsCountSync({ newsId: item.id, comments_count: item.comments_count })
  }
  const displayCommentsCount = commentsCountSync.comments_count

  const stopNavKeepFocus: MouseEventHandler = (e) => {
    e.stopPropagation()
  }

  const listAllComments = useCallback((newsId: number) => listAllMediaNewsComments(newsId), [])
  const {
    panelComments,
    setPanelComments,
    panelLoading,
    panelError,
    previewCommentsById,
  } = useFeedInlineCommentsPanel<MediaNewsComment>({
    postId: item.id,
    commentsCount: item.comments_count,
    open: commentsPreviewOpen,
    enabled: inlineComments === true,
    listAllComments,
  })

  const { highlightCommentId, setCommentRef, scrollToComment } = useCommentScrollHighlight()

  const handleJumpToParent = useCallback(
    (parentCommentId: number) => {
      scrollToComment(parentCommentId)
    },
    [scrollToComment],
  )

  const handleInlineReply = useCallback(() => {
    draftTextareaRef.current?.focus()
  }, [])

  useEffect(() => {
    writeInlineCommentDraft('media_news', id, draft)
  }, [draft, id])

  const mentionProfileRows = useMemo(() => {
    const rows = []
    for (const c of item.comments_preview) {
      rows.push(authorLikeToMentionRow(c.author))
    }
    for (const c of panelComments) {
      rows.push(authorLikeToMentionRow(c.author))
    }
    return rows
  }, [item.comments_preview, panelComments])

  const panelCommentAuthorIds = useMemo(
    () => panelComments.map((comment) => comment.author.id),
    [panelComments],
  )
  const previewAuthorIds = useMemo(
    () => item.comments_preview.map((c) => c.author.id),
    [item.comments_preview],
  )
  const { streakByUserId } = useFeedCardAuthorBadges({
    scopeKey: `media_news:${id}`,
    streakUserIds: previewAuthorIds.concat(panelCommentAuthorIds),
    panelCommentAuthorIds,
  })

  const stopNav: MouseEventHandler = (e) => {
    e.preventDefault()
    e.stopPropagation()
  }

  const stopNavClick: MouseEventHandler = (e) => {
    e.stopPropagation()
  }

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

  const mergedPreviewAfterCreate = useCallback(
    (incoming: MediaNewsComment) => {
      const nextCount = displayCommentsCount + 1
      const mergedPreview = [...item.comments_preview, incoming].sort((a, b) => a.id - b.id).slice(-3)
      setCommentsCountSync({ newsId: item.id, comments_count: nextCount })
      onCommentsState?.(item.id, { comments_count: nextCount, comments_preview: mergedPreview })
      const merged = {
        ...item,
        comments_count: nextCount,
        comments_preview: mergedPreview,
      }
      storePrefetchedMediaNews(merged)
      onItemUpdated?.(merged)
      setCommentsPreviewOpen(true)
    },
    [displayCommentsCount, item, onCommentsState, onItemUpdated],
  )

  const send = useCallback(async () => {
    const text = draft.trim()
    if (text.length === 0) return
    setSubmitBusy(true)
    setSubmitError(null)
    try {
      const created = await createMediaNewsComment(item.id, { text })
      setPanelComments((prev) => {
        if (prev.some((c) => c.id === created.id)) return prev
        return [...prev, created].sort((a, b) => a.id - b.id)
      })
      mergedPreviewAfterCreate(created)
      setDraft('')
      setDraftInlineCardRefs(new Map())
      clearInlineCommentDraft('media_news', id)
      dismissDraftShortcode()
      safeHapticSuccess()
    } catch (e) {
      setSubmitError(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось отправить')
    } finally {
      setSubmitBusy(false)
    }
  }, [dismissDraftShortcode, draft, id, item.id, mergedPreviewAfterCreate, setPanelComments])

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

  const insertReactionToken = useCallback(
    (reactionTypeId: number, shortcode: string) => {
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
    },
    [dismissDraftShortcode, draft],
  )

  const insertMovieCardInline = useCallback(
    (row: WatchedInlinePickerItem) => {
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
    },
    [dismissDraftShortcode, draft],
  )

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

  const handleNewsReactionChange = useCallback(
    (next: ReactionSummary) => {
      setNewsReaction(next)
      const merged = { ...item, reactions: next }
      onItemUpdated?.(merged)
      storePrefetchedMediaNews(merged)
    },
    [item, onItemUpdated],
  )

  const surfaceProps =
    linkToDetail === true
      ? {
          role: 'button' as const,
          tabIndex: 0,
          onClick: () => {
            void navigate(detailHref, { state: fromFeedNavigationState() })
          },
          onKeyDown: (ev: KeyboardEvent) => {
            if (ev.key === 'Enter' || ev.key === ' ') {
              ev.preventDefault()
              void navigate(detailHref, { state: fromFeedNavigationState() })
            }
          },
        }
      : {}

  const imageUrl = image_url?.trim() ?? ''
  const hasImage = imageUrl !== ''
  const charsLeft = COMMENT_BODY_MAX_LEN - draft.length

  const engagementInner = (
    <EngagementCommentsRow
      commentsCount={displayCommentsCount}
      commentsPreviewOpen={commentsPreviewOpen}
      onTogglePreview={() => setCommentsPreviewOpen((open) => !open)}
      reactionTargetKind="media_news"
      reactionTargetId={id}
      reactionSummary={newsReaction}
      onReactionChange={handleNewsReactionChange}
      panelComments={panelComments}
      previewCommentsById={previewCommentsById}
      panelLoading={panelLoading}
      panelError={panelError}
      detailHref={detailHref}
      detailLinkState={{ fromFeed: true }}
      viewerUserId={viewerUserId}
      streakByUserId={streakByUserId}
      previewReactions={previewReactions}
      onPreviewReactionChange={(commentId, next) =>
        setPreviewReactions((prev) => ({ ...prev, [commentId]: next }))
      }
      commentReactionTargetKind="media_news_comment"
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
      stopNav={linkToDetail ? stopNav : undefined}
      stopNavKeepFocus={linkToDetail ? stopNavKeepFocus : undefined}
      stopNavClick={linkToDetail ? stopNavClick : undefined}
      linkToDetail={linkToDetail}
      detailFallbackLabel="Открыть новость"
      inlineCommentsEnabled={inlineComments === true}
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

  return (
    <MentionProfileLookupProvider value={mentionProfileRows}>
      <article
        data-testid={`feed-news-${id}`}
        data-media-news-id={id}
        onPointerEnter={warmDetail}
        className={`flex max-w-full flex-col gap-2 overflow-hidden rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_96%,transparent)] p-2.5 shadow-[0_10px_40px_-14px_rgba(0,0,0,0.45)] ${
          linkToDetail ? 'hover:opacity-0.97 cursor-pointer transition-opacity' : ''
        }`}
        {...surfaceProps}
      >
        <div className="px-0.5">
          <MediaNewsTagRow sourceSlug={source_slug} title={title} sourceLabel={source_label} />
        </div>
        {reasonLines.length > 0 ? <FeedReasonBanner lines={reasonLines} className="mx-0.5" /> : null}
        {hasImage ? (
          <div className="overflow-hidden rounded-xl bg-(--tgui--divider_color)">
            <img src={imageUrl} alt="" className="block max-h-48 w-full object-cover" />
          </div>
        ) : null}
        <Title level="3" weight="2" className="px-0.5 text-[15px]! leading-snug">
          {title}
        </Title>
        <MediaNewsFeedCardBody summary={summary} linkToDetail={linkToDetail} />
        {linkToDetail === false ? (
          <MediaNewsFeedActions
            newsId={id}
            sourceSlug={source_slug}
            externalLink={link}
            filmId={item.film_id}
            authenticated={authenticated}
            viewerUserId={viewerUserId}
          />
        ) : null}
        <div
          onMouseDown={linkToDetail ? stopNavKeepFocus : undefined}
          onClick={linkToDetail ? stopNavClick : undefined}
        >
          {engagementInner}
        </div>
      </article>
    </MentionProfileLookupProvider>
  )
}

export const MediaNewsFeedCard = memo(MediaNewsFeedCardComponent)
