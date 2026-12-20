import { Button, IconButton } from '@telegram-apps/telegram-ui'
import { ArrowLeft } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router'

import {
  createMediaNewsComment,
  deleteMediaNewsComment,
  getMediaNewsById,
  getMediaNewsComments,
  updateMediaNewsComment,
} from '../api/mediaNewsApi'
import { getMyProfile } from '../api/profileApi'
import { communityMembersQueryKey, loadCommunityMembers } from '../lib/communityMembers'
import { ApiError, formatApiDetail } from '../api/client'
import type { MediaNewsInFeed } from '../api/feedListPageTypes'
import type { MediaNewsComment } from '../api/profileTypes'
import { CommentThreadSection } from '../components/comments/CommentThreadSection'
import { MentionProfileLookupProvider } from '../context/MentionProfileLookupProvider'
import { COMMENT_BODY_MAX_LEN } from '../lib/commentReactionTokens'
import { MediaNewsFeedCard } from '../components/feed/MediaNewsFeedCard'
import { DeleteConfirmSheet } from '../components/ui/DeleteConfirmSheet'
import { ListErrorState } from '../components/ui/ListErrorState'
import { useTelegramBackButton } from '../hooks/useTelegramBackButton'
import {
  authorLikeToMentionRow,
  mentionProfileKeyFromSlug,
  type MentionProfileRowInput,
} from '../lib/mentionProfileLookupUtils'
import { subscriptionToMentionRow } from '../lib/subscriptionToMentionRow'
import { peekPrefetchedMediaNews, storePrefetchedMediaNews } from '../lib/detailResourcePrefetch'
import { markGlobalFeedMediaNewsDetailOpened } from '../lib/globalFeedViewedIds'
import { readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { safeHapticSuccess } from '../lib/safeHaptic'
import { useTasteQuizKnowledgeOfUsers } from '../hooks/useTasteQuizKnowledgeOfUsers'
import { useRatingStreaksOfUsers } from '../hooks/useRatingStreaksOfUsers'
import { useCommentScrollHighlight } from '../hooks/useCommentScrollHighlight'
import { usePaginatedComments } from '../hooks/usePaginatedComments'
import { useCommentJumpToParent } from '../hooks/useCommentJumpToParent'
import { useCommentDraftEditor } from '../hooks/useCommentDraftEditor'

export function MediaNewsDetailPage() {
  const navigate = useNavigate()
  const location = useLocation()
  const params = useParams<{ clusterId: string }>()
  const parsedClusterId = useMemo(() => {
    const n = Number(params.clusterId)
    return Number.isInteger(n) && n >= 1 ? n : null
  }, [params.clusterId])

  const prefetched =
    parsedClusterId != null ? peekPrefetchedMediaNews(parsedClusterId) ?? null : null
  const [item, setItem] = useState<MediaNewsInFeed | null>(prefetched)
  const [loading, setLoading] = useState(prefetched == null)
  const [error, setError] = useState<string | null>(null)

  const [viewerId, setViewerId] = useState<string | null>(() => readMyProfileBundleCache()?.profile.id ?? null)
  const [replyTo, setReplyTo] = useState<{ id: number; label: string } | null>(null)
  const [submitBusy, setSubmitBusy] = useState(false)
  const [editingCommentId, setEditingCommentId] = useState<number | null>(null)
  const [editText, setEditText] = useState('')
  const [editBusy, setEditBusy] = useState(false)
  const [deleteCommentBusyId, setDeleteCommentBusyId] = useState<number | null>(null)
  const [deleteCommentConfirmId, setDeleteCommentConfirmId] = useState<number | null>(null)

  const commentsEnabled = parsedClusterId != null && error == null && item != null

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
  } = usePaginatedComments<MediaNewsComment>({
    enabled: commentsEnabled,
    mode: 'page',
    fetchPage: useCallback(
      ({ cursor, limit }) => {
        if (parsedClusterId == null) {
          return Promise.reject(new Error('missing cluster id'))
        }
        return getMediaNewsComments(parsedClusterId, { cursor, limit })
      },
      [parsedClusterId],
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
        if (parsedClusterId == null) {
          return Promise.reject(new Error('missing cluster id'))
        }
        return getMediaNewsComments(parsedClusterId, { cursor, limit })
      },
      [parsedClusterId],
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
    disabled: submitBusy,
  })

  const tasteQuizOwnerIds = useMemo(() => {
    const ids = new Set<string>()
    for (const comment of comments) {
      ids.add(comment.author.id)
    }
    for (const c of item?.comments_preview ?? []) {
      ids.add(c.author.id)
    }
    return [...ids]
  }, [comments, item?.comments_preview])

  const streakUserIds = useMemo(() => [...tasteQuizOwnerIds], [tasteQuizOwnerIds])

  const { knowledgeByOwnerId } = useTasteQuizKnowledgeOfUsers(tasteQuizOwnerIds, {
    enabled: tasteQuizOwnerIds.length > 0,
  })
  const { streakByUserId } = useRatingStreaksOfUsers(streakUserIds, {
    enabled: streakUserIds.length > 0,
  })

  const mentionRowsForDetail = useMemo((): MentionProfileRowInput[] => {
    const seen = new Set<string>()
    const out: MentionProfileRowInput[] = []
    const push = (r: MentionProfileRowInput) => {
      const k = mentionProfileKeyFromSlug(r.profile_slug)
      if (k.length === 0 || seen.has(k)) return
      seen.add(k)
      out.push(r)
    }
    for (const c of comments) push(authorLikeToMentionRow(c.author))
    for (const it of followingMentionItems) push(subscriptionToMentionRow(it))
    return out
  }, [comments, followingMentionItems])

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

  const reloadItem = useCallback(async () => {
    if (parsedClusterId == null) return
    setLoading(true)
    setError(null)
    try {
      const loaded = await getMediaNewsById(parsedClusterId)
      storePrefetchedMediaNews(loaded)
      setItem(loaded)
    } catch (e) {
      if (e instanceof ApiError) setError(formatApiDetail(e.detail))
      else setError('Не удалось загрузить новость')
    } finally {
      setLoading(false)
    }
  }, [parsedClusterId])

  useEffect(() => {
    if (parsedClusterId == null) return
    const cached = peekPrefetchedMediaNews(parsedClusterId)
    if (cached != null) {
      queueMicrotask(() => {
        setItem(cached)
        setLoading(false)
        setError(null)
      })
    }
    let alive = true
    void (async () => {
      if (cached == null) {
        await reloadItem()
        return
      }
      try {
        const loaded = await getMediaNewsById(parsedClusterId)
        if (!alive) return
        storePrefetchedMediaNews(loaded)
        setItem(loaded)
        setError(null)
      } catch {
        void 0
      }
    })()
    return () => {
      alive = false
    }
  }, [parsedClusterId, reloadItem])

  useEffect(() => {
    if (parsedClusterId == null || item == null) return
    markGlobalFeedMediaNewsDetailOpened(parsedClusterId)
  }, [parsedClusterId, item])

  async function handleCreateComment() {
    if (parsedClusterId == null || submitBusy) return
    const text = commentText.trim()
    if (text === '') return
    setSubmitBusy(true)
    setCommentsError(null)
    try {
      const created = await createMediaNewsComment(parsedClusterId, {
        text,
        parent_comment_id: replyTo?.id ?? null,
      })
      setComments((prev) => {
        if (prev.some((c) => c.id === created.id)) return prev
        return [...prev, created].sort((a, b) => a.id - b.id)
      })
      setItem((prev) => {
        if (prev == null) return prev
        const next = { ...prev, comments_count: prev.comments_count + 1 }
        storePrefetchedMediaNews(next)
        return next
      })
      resetDraft()
      setReplyTo(null)
      safeHapticSuccess()
    } catch (e) {
      if (e instanceof ApiError) setCommentsError(formatApiDetail(e.detail))
      else setCommentsError('Не удалось отправить комментарий')
    } finally {
      setSubmitBusy(false)
    }
  }

  function handleCancelEdit() {
    setEditingCommentId(null)
    setEditText('')
  }

  async function handleSaveEdit(commentId: number) {
    if (parsedClusterId == null || editBusy) return
    const text = editText.trim()
    if (text === '') return
    setEditBusy(true)
    setCommentsError(null)
    try {
      const updated = await updateMediaNewsComment(parsedClusterId, commentId, { text })
      setComments((prev) => prev.map((c) => (c.id === commentId ? updated : c)))
      handleCancelEdit()
      safeHapticSuccess()
    } catch (e) {
      if (e instanceof ApiError) setCommentsError(formatApiDetail(e.detail))
      else setCommentsError('Не удалось сохранить комментарий')
    } finally {
      setEditBusy(false)
    }
  }

  function handleDeleteComment(commentId: number) {
    if (parsedClusterId == null || deleteCommentBusyId != null) return
    setDeleteCommentConfirmId(commentId)
  }

  async function runDeleteComment(commentId: number) {
    if (parsedClusterId == null || deleteCommentBusyId != null) return
    setDeleteCommentBusyId(commentId)
    setCommentsError(null)
    try {
      await deleteMediaNewsComment(parsedClusterId, commentId)
      if (editingCommentId === commentId) handleCancelEdit()
      await loadComments(false)
      try {
        const fresh = await getMediaNewsById(parsedClusterId)
        setItem(fresh)
        storePrefetchedMediaNews(fresh)
      } catch {
        void 0
      }
      safeHapticSuccess()
      setDeleteCommentConfirmId(null)
    } catch (e) {
      if (e instanceof ApiError) setCommentsError(formatApiDetail(e.detail))
      else setCommentsError('Не удалось удалить комментарий')
    } finally {
      setDeleteCommentBusyId(null)
    }
  }

  const invalidId = parsedClusterId == null
  const showLoading = !invalidId && loading

  const handleNavigateBack = useCallback(() => {
    const st = location.state as { fromFeed?: boolean } | undefined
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

  return (
    <div className="min-h-dvh bg-(--tgui--bg_color) text-(--tgui--text_color)">
      <header className="sticky top-0 z-20 flex items-center gap-2 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_92%,transparent)] px-3 py-2 backdrop-blur-md">
        <IconButton size="s" mode="gray" aria-label="Назад" onClick={handleNavigateBack}>
          <ArrowLeft className="relative z-1 block size-[18px]" strokeWidth={1.75} aria-hidden />
        </IconButton>
        <span className="truncate text-sm font-medium text-(--tgui--hint_color)">Новость</span>
      </header>

      <main className="mx-auto max-w-md px-3 pb-10 pt-3 sm:px-4">
        {invalidId ? (
          <p className="filmony-text-panel py-8 text-center text-sm text-(--tgui--destructive_text_color)">
            Некорректный адрес новости
          </p>
        ) : null}

        {showLoading ? (
          <p className="filmony-text-panel py-10 text-center text-sm text-(--tgui--hint_color)">Загрузка…</p>
        ) : null}

        {error != null ? (
          <div className="py-4">
            <ListErrorState
              message={error}
              onRetry={() => {
                void reloadItem()
              }}
            />
            <Button stretched mode="gray" className="mt-3" onClick={handleNavigateBack}>
              Назад
            </Button>
          </div>
        ) : null}

        {!showLoading && item != null ? (
          <MentionProfileLookupProvider value={mentionRowsForDetail}>
            <MediaNewsFeedCard
              item={item}
              viewerUserId={viewerId}
              linkToDetail={false}
              inlineComments={false}
              onItemUpdated={setItem}
            />

            <CommentThreadSection
              comments={comments}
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
              tasteQuizKnowledgeByAuthor={knowledgeByOwnerId}
              streakByUserId={streakByUserId}
              editingCommentId={editingCommentId}
              editText={editText}
              setEditText={setEditText}
              editBusy={editBusy}
              deleteCommentBusyId={deleteCommentBusyId}
              onStartEditComment={(comment) => {
                setEditingCommentId(comment.id)
                setEditText(comment.text)
              }}
              onCancelEditComment={handleCancelEdit}
              onSaveEditComment={(comment) => void handleSaveEdit(comment.id)}
              onDeleteComment={handleDeleteComment}
              setComments={setComments}
              reactionTargetKind="media_news_comment"
              sectionClassName="mt-4 rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_94%,transparent)] p-3.5 sm:p-4"
            />
          </MentionProfileLookupProvider>
        ) : null}
      </main>
      <DeleteConfirmSheet
        open={deleteCommentConfirmId != null}
        title="Удалить комментарий?"
        body="Ответы на этот комментарий тоже будут удалены."
        busy={deleteCommentBusyId != null}
        onClose={() => setDeleteCommentConfirmId(null)}
        onConfirm={() => {
          if (deleteCommentConfirmId != null) {
            void runDeleteComment(deleteCommentConfirmId)
          }
        }}
      />
    </div>
  )
}
