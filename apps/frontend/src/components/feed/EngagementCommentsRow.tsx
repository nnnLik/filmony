import { Link } from 'react-router'
import type { KeyboardEventHandler, MouseEventHandler, RefObject } from 'react'

import type { CommentComposeBarMode } from '../comments/CommentComposeBar'
import { useVisualViewportBottomInset } from '../../hooks/useVisualViewportBottomInset'

import type { ReactionCatalogItem, ReactionSummary } from '../../api/profileTypes'
import type { ThreadComment } from '../../lib/commentThreadTypes'
import type { ActiveShortcodeQuery } from '../../lib/commentShortcodeCompose'
import type { MentionPopoverLayout } from '../../lib/useMentionPopoverLayout'
import { PlayfulHint } from '../ui/PlayfulHint'
import { ReactionStrip } from '../reactions/ReactionStrip'
import { IconChevronDown } from './FeedCardIcons'
import { CommentThreadList } from '../comments/CommentThreadList'
import { CommentComposeBar } from '../comments/CommentComposeBar'
import type { TasteQuizKnowledgeBatchItem } from '../../api/tasteQuizTypes'
import type { StreakBatchItem } from '../../api/streaksTypes'
import type { WatchedInlinePickerItem } from '../../api/watchedInlinePickerTypes'
import { captureFeedScrollForDetailReturn } from '../../lib/feedScrollRestore'

function isFromFeedDetailLinkState(detailLinkState: unknown): boolean {
  return (
    typeof detailLinkState === 'object' &&
    detailLinkState != null &&
    (detailLinkState as { fromFeed?: boolean }).fromFeed === true
  )
}

export type EngagementCommentsChromeProps = {
  commentsCount: number
  commentsPreviewOpen: boolean
  onTogglePreview: () => void
  reactionTargetKind: 'movie_card' | 'feed_post' | 'media_news'
  reactionTargetId: number
  reactionSummary?: ReactionSummary
  onReactionChange: (next: ReactionSummary) => void
  stopNav?: MouseEventHandler
  stopNavClick?: MouseEventHandler
  linkToDetail?: boolean
  inlineCommentsEnabled?: boolean
}

export function EngagementCommentsChrome({
  commentsCount,
  commentsPreviewOpen,
  onTogglePreview,
  reactionTargetKind,
  reactionTargetId,
  reactionSummary,
  onReactionChange,
  stopNav,
  stopNavClick,
  linkToDetail = false,
  inlineCommentsEnabled = true,
}: EngagementCommentsChromeProps) {
  return (
    <div className="flex min-w-0 items-center justify-between gap-2">
      <div
        className="min-w-0 flex-1 overflow-hidden py-px"
        onMouseDown={linkToDetail ? stopNav : undefined}
        onClick={linkToDetail ? stopNavClick : undefined}
      >
        <ReactionStrip
          targetKind={reactionTargetKind}
          targetId={reactionTargetId}
          summary={reactionSummary}
          onSummaryChange={onReactionChange}
          compact
        />
      </div>
      {inlineCommentsEnabled ? (
        <div
          className="flex shrink-0 items-center gap-1 border-l border-[color-mix(in_srgb,var(--tgui--divider_color)_70%,transparent)] pl-2"
          onMouseDown={linkToDetail ? stopNav : undefined}
          onClick={linkToDetail ? stopNavClick : undefined}
        >
          <span
            title="Комментарии"
            className="max-w-22 truncate text-[11px] leading-none font-medium text-(--tgui--hint_color) sm:max-w-none"
          >
            Комментарии
          </span>
          <span
            className="text-xs leading-none font-semibold text-(--tgui--text_color) tabular-nums"
            title="Всего комментариев"
          >
            {commentsCount}
          </span>
          <button
            type="button"
            onMouseDown={linkToDetail ? stopNav : undefined}
            onClick={(e) => {
              if (linkToDetail) stopNavClick?.(e)
              onTogglePreview()
            }}
            aria-expanded={commentsPreviewOpen}
            aria-label={
              commentsPreviewOpen
                ? 'Скрыть список комментариев и поле ввода'
                : 'Показать комментарии и написать ответ'
            }
            className="flex min-h-11 min-w-11 shrink-0 items-center justify-center rounded-md text-(--tgui--hint_color) transition-[background-color,color,transform] hover:bg-[color-mix(in_srgb,var(--tgui--hint_color)_10%,transparent)] hover:text-(--tgui--text_color) active:scale-95"
          >
            <IconChevronDown
              className={`size-4 transition-transform duration-200 ${commentsPreviewOpen ? 'rotate-180' : ''}`}
            />
          </button>
        </div>
      ) : null}
    </div>
  )
}

export type EngagementCommentsExpandedPanelProps<T extends ThreadComment> = {
  commentsCount: number
  panelComments: T[]
  previewCommentsById: Map<number, T>
  panelLoading: boolean
  panelError: string | null
  detailHref: string
  detailLinkState?: unknown
  viewerUserId?: string | null
  knowledgeByAuthor?: Record<string, TasteQuizKnowledgeBatchItem>
  streakByUserId?: Record<string, StreakBatchItem>
  previewReactions?: Record<number, ReactionSummary>
  onPreviewReactionChange?: (commentId: number, next: ReactionSummary) => void
  commentReactionTargetKind: 'movie_card_comment' | 'feed_post_comment' | 'media_news_comment'
  setCommentRef?: (commentId: number, element: HTMLDivElement | null) => void
  highlightCommentId?: number | null
  onJumpToParent?: (parentCommentId: number) => void
  onReply?: (comment: T) => void
  draft: string
  onDraftChange: (value: string) => void
  composeMode?: CommentComposeBarMode
  draftInputRef?: RefObject<HTMLInputElement | null>
  draftTextareaRef?: RefObject<HTMLTextAreaElement | null>
  draftInlineCardRefs?: ReadonlyMap<number, { film_title: string; film_year: number | null }>
  onDraftKeyDown?: KeyboardEventHandler<HTMLTextAreaElement | HTMLInputElement>
  onInsertReaction?: (reactionTypeId: number, shortcode: string) => void
  onToggleSpoiler?: () => void
  onInsertMovieCard?: (row: WatchedInlinePickerItem) => void
  onSubmit: () => void
  submitBusy?: boolean
  submitError?: string | null
  charsLeft: number
  stopNav?: MouseEventHandler
  stopNavKeepFocus?: MouseEventHandler
  stopNavClick?: MouseEventHandler
  linkToDetail?: boolean
  detailFallbackLabel?: string
  shortcodeAnchorRef?: RefObject<HTMLDivElement | null>
  shortcodePicker?: ActiveShortcodeQuery | null
  shortcodeHighlightIdx?: number
  shortcodeFiltered?: ReactionCatalogItem[]
  shortcodePopoverLayout?: MentionPopoverLayout | null
  onPickShortcode?: (item: ReactionCatalogItem) => void
  onDismissShortcode?: () => void
  shortcodeCatalogPending?: boolean
}

export function EngagementCommentsExpandedPanel<T extends ThreadComment>({
  commentsCount,
  panelComments,
  previewCommentsById,
  panelLoading,
  panelError,
  detailHref,
  detailLinkState,
  viewerUserId = null,
  knowledgeByAuthor,
  streakByUserId,
  previewReactions,
  onPreviewReactionChange,
  commentReactionTargetKind,
  setCommentRef,
  highlightCommentId = null,
  onJumpToParent,
  onReply,
  draft,
  onDraftChange,
  composeMode = 'multiline',
  draftInputRef,
  draftTextareaRef,
  draftInlineCardRefs,
  onDraftKeyDown,
  onInsertReaction,
  onToggleSpoiler,
  onInsertMovieCard,
  onSubmit,
  submitBusy = false,
  submitError = null,
  charsLeft,
  stopNav,
  stopNavKeepFocus,
  stopNavClick,
  linkToDetail = false,
  detailFallbackLabel = 'Открыть',
  shortcodeAnchorRef,
  shortcodePicker = null,
  shortcodeHighlightIdx = 0,
  shortcodeFiltered = [],
  shortcodePopoverLayout = null,
  onPickShortcode,
  onDismissShortcode,
  shortcodeCatalogPending = false,
}: EngagementCommentsExpandedPanelProps<T>) {
  const keyboardBottomInset = useVisualViewportBottomInset()

  return (
    <div
      className="flex flex-col gap-2 border-t border-[color-mix(in_srgb,var(--tgui--divider_color)_55%,transparent)] pt-2"
      onClick={linkToDetail ? stopNavClick : undefined}
    >
      {commentsCount > 0 ? (
        <div
          className="max-h-[min(42vh,15rem)] min-h-30 touch-pan-y overflow-y-auto overscroll-y-contain pr-0.5 [-webkit-overflow-scrolling:touch]"
          role="region"
          aria-label="Комментарии"
        >
          {panelLoading ? null : panelError != null ? (
            <p className="text-xs text-(--tgui--destructive_text_color,#ef4444)">
              {panelError}{' '}
              <Link
                to={detailHref}
                state={detailLinkState}
                onClick={
                  isFromFeedDetailLinkState(detailLinkState)
                    ? captureFeedScrollForDetailReturn
                    : undefined
                }
                className="text-(--tgui--link_color) no-underline active:opacity-90"
              >
                {detailFallbackLabel}
              </Link>
            </p>
          ) : panelComments.length === 0 ? (
            <p className="text-xs text-(--tgui--hint_color)">
              <Link
                to={detailHref}
                state={detailLinkState}
                onClick={
                  isFromFeedDetailLinkState(detailLinkState)
                    ? captureFeedScrollForDetailReturn
                    : undefined
                }
                className="text-(--tgui--link_color) no-underline active:opacity-90"
              >
                {detailFallbackLabel}
              </Link>
              , чтобы прочитать комментарии.
            </p>
          ) : (
            <CommentThreadList
              comments={panelComments}
              commentsById={previewCommentsById}
              layout="feed"
              highlightCommentId={highlightCommentId}
              setCommentRef={setCommentRef}
              onJumpToParent={onJumpToParent}
              onReply={onReply}
              viewerId={viewerUserId}
              knowledgeByAuthor={knowledgeByAuthor}
              streakByUserId={streakByUserId}
              reactionTargetKind={commentReactionTargetKind}
              previewReactions={previewReactions}
              onPreviewReactionChange={onPreviewReactionChange}
              detailHref={detailHref}
              detailLinkState={detailLinkState}
              onMouseDown={stopNav}
            />
          )}
        </div>
      ) : (
        <PlayfulHint
          poolKey="comments_empty"
          fallback="Пока нет комментариев. Будьте первым."
          userId={viewerUserId}
          className="text-xs text-(--tgui--hint_color)"
        />
      )}

      <div style={{ paddingBottom: keyboardBottomInset > 0 ? keyboardBottomInset : undefined }}>
        <CommentComposeBar
          mode={composeMode}
          value={draft}
          onChange={onDraftChange}
          onSubmit={onSubmit}
          submitBusy={submitBusy}
          charsLeft={charsLeft}
          submitError={submitError}
          inputRef={composeMode === 'singleLine' ? draftInputRef : undefined}
          textareaRef={composeMode === 'multiline' ? draftTextareaRef : undefined}
          inlineMovieCardRefs={draftInlineCardRefs}
        onKeyDown={onDraftKeyDown}
        onInsertReaction={onInsertReaction}
        onToggleSpoiler={onToggleSpoiler}
        onInsertMovieCard={onInsertMovieCard}
        onMouseDown={stopNavKeepFocus}
        shortcodeAnchorRef={shortcodeAnchorRef}
        shortcodePicker={shortcodePicker}
        shortcodeHighlightIdx={shortcodeHighlightIdx}
        shortcodeFiltered={shortcodeFiltered}
        shortcodePopoverLayout={shortcodePopoverLayout}
        shortcodeCatalogPending={shortcodeCatalogPending}
        onPickShortcode={onPickShortcode}
          onDismissShortcode={onDismissShortcode}
        />
      </div>
    </div>
  )
}

export type EngagementCommentsRowProps<T extends ThreadComment> = {
  commentsCount: number
  commentsPreviewOpen: boolean
  onTogglePreview: () => void
  reactionTargetKind: 'movie_card' | 'feed_post' | 'media_news'
  reactionTargetId: number
  reactionSummary?: ReactionSummary
  onReactionChange: (next: ReactionSummary) => void
  panelComments: T[]
  previewCommentsById: Map<number, T>
  panelLoading: boolean
  panelError: string | null
  detailHref: string
  detailLinkState?: unknown
  viewerUserId?: string | null
  knowledgeByAuthor?: Record<string, TasteQuizKnowledgeBatchItem>
  streakByUserId?: Record<string, StreakBatchItem>
  previewReactions?: Record<number, ReactionSummary>
  onPreviewReactionChange?: (commentId: number, next: ReactionSummary) => void
  commentReactionTargetKind: 'movie_card_comment' | 'feed_post_comment' | 'media_news_comment'
  setCommentRef?: (commentId: number, element: HTMLDivElement | null) => void
  highlightCommentId?: number | null
  onJumpToParent?: (parentCommentId: number) => void
  onReply?: (comment: T) => void
  draft: string
  onDraftChange: (value: string) => void
  composeMode?: CommentComposeBarMode
  draftInputRef?: RefObject<HTMLInputElement | null>
  draftTextareaRef?: RefObject<HTMLTextAreaElement | null>
  draftInlineCardRefs?: ReadonlyMap<number, { film_title: string; film_year: number | null }>
  onDraftKeyDown?: KeyboardEventHandler<HTMLTextAreaElement | HTMLInputElement>
  onInsertReaction?: (reactionTypeId: number, shortcode: string) => void
  onToggleSpoiler?: () => void
  onInsertMovieCard?: (row: WatchedInlinePickerItem) => void
  onSubmit: () => void
  submitBusy?: boolean
  submitError?: string | null
  charsLeft: number
  stopNav?: MouseEventHandler
  stopNavKeepFocus?: MouseEventHandler
  stopNavClick?: MouseEventHandler
  linkToDetail?: boolean
  detailFallbackLabel?: string
  inlineCommentsEnabled?: boolean
  shortcodeAnchorRef?: RefObject<HTMLDivElement | null>
  shortcodePicker?: ActiveShortcodeQuery | null
  shortcodeHighlightIdx?: number
  shortcodeFiltered?: ReactionCatalogItem[]
  shortcodePopoverLayout?: MentionPopoverLayout | null
  onPickShortcode?: (item: ReactionCatalogItem) => void
  onDismissShortcode?: () => void
  shortcodeCatalogPending?: boolean
}

export function EngagementCommentsRow<T extends ThreadComment>({
  commentsCount,
  commentsPreviewOpen,
  onTogglePreview,
  reactionTargetKind,
  reactionTargetId,
  reactionSummary,
  onReactionChange,
  panelComments,
  previewCommentsById,
  panelLoading,
  panelError,
  detailHref,
  detailLinkState,
  viewerUserId = null,
  knowledgeByAuthor,
  streakByUserId,
  previewReactions,
  onPreviewReactionChange,
  commentReactionTargetKind,
  setCommentRef,
  highlightCommentId = null,
  onJumpToParent,
  onReply,
  draft,
  onDraftChange,
  composeMode = 'multiline',
  draftInputRef,
  draftTextareaRef,
  draftInlineCardRefs,
  onDraftKeyDown,
  onInsertReaction,
  onToggleSpoiler,
  onInsertMovieCard,
  onSubmit,
  submitBusy = false,
  submitError = null,
  charsLeft,
  stopNav,
  stopNavKeepFocus,
  stopNavClick,
  linkToDetail = false,
  detailFallbackLabel = 'Открыть',
  inlineCommentsEnabled = true,
  shortcodeAnchorRef,
  shortcodePicker = null,
  shortcodeHighlightIdx = 0,
  shortcodeFiltered = [],
  shortcodePopoverLayout = null,
  onPickShortcode,
  onDismissShortcode,
  shortcodeCatalogPending = false,
}: EngagementCommentsRowProps<T>) {
  return (
    <div
      className="relative z-10 flex min-w-0 flex-col gap-1.5"
      onMouseDown={linkToDetail ? stopNavKeepFocus ?? stopNavClick : undefined}
      onClick={linkToDetail ? stopNavClick : undefined}
    >
      <EngagementCommentsChrome
        commentsCount={commentsCount}
        commentsPreviewOpen={commentsPreviewOpen}
        onTogglePreview={onTogglePreview}
        reactionTargetKind={reactionTargetKind}
        reactionTargetId={reactionTargetId}
        reactionSummary={reactionSummary}
        onReactionChange={onReactionChange}
        stopNav={stopNav}
        stopNavClick={stopNavClick}
        linkToDetail={linkToDetail}
        inlineCommentsEnabled={inlineCommentsEnabled}
      />

      {inlineCommentsEnabled && commentsPreviewOpen ? (
        <EngagementCommentsExpandedPanel
          commentsCount={commentsCount}
          panelComments={panelComments}
          previewCommentsById={previewCommentsById}
          panelLoading={panelLoading}
          panelError={panelError}
          detailHref={detailHref}
          detailLinkState={detailLinkState}
          viewerUserId={viewerUserId}
          knowledgeByAuthor={knowledgeByAuthor}
          streakByUserId={streakByUserId}
          previewReactions={previewReactions}
          onPreviewReactionChange={onPreviewReactionChange}
          commentReactionTargetKind={commentReactionTargetKind}
          setCommentRef={setCommentRef}
          highlightCommentId={highlightCommentId}
          onJumpToParent={onJumpToParent}
          onReply={onReply}
          draft={draft}
          onDraftChange={onDraftChange}
          composeMode={composeMode}
          draftInputRef={draftInputRef}
          draftTextareaRef={draftTextareaRef}
          draftInlineCardRefs={draftInlineCardRefs}
          onDraftKeyDown={onDraftKeyDown}
          onInsertReaction={onInsertReaction}
          onToggleSpoiler={onToggleSpoiler}
          onInsertMovieCard={onInsertMovieCard}
          onSubmit={onSubmit}
          submitBusy={submitBusy}
          submitError={submitError}
          charsLeft={charsLeft}
          stopNav={stopNav}
          stopNavKeepFocus={stopNavKeepFocus}
          stopNavClick={stopNavClick}
          linkToDetail={linkToDetail}
          detailFallbackLabel={detailFallbackLabel}
          shortcodeAnchorRef={shortcodeAnchorRef}
          shortcodePicker={shortcodePicker}
          shortcodeHighlightIdx={shortcodeHighlightIdx}
          shortcodeFiltered={shortcodeFiltered}
          shortcodePopoverLayout={shortcodePopoverLayout}
          onPickShortcode={onPickShortcode}
          onDismissShortcode={onDismissShortcode}
          shortcodeCatalogPending={shortcodeCatalogPending}
        />
      ) : null}
    </div>
  )
}
