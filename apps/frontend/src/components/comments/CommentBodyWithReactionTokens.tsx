import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router'

import type { ReactionGroupedCatalog } from '../../api/profileTypes'
import type { ReferencedMentionSnippet } from '../../api/inlineReferenceSnippetTypes'
import { ApiError, formatApiDetail } from '../../api/client'
import { useMentionProfileLookup } from '../../hooks/useMentionProfileLookup'
import {
  splitCommentTextIntoSegmentsWithRanges,
  type CommentTextSegmentWithRange,
} from '../../lib/commentReactionTokens'
import { splitTextWithSpoilers } from '../../lib/spoilerTokens'
import type { InlineMovieCardRefMeta } from '../../lib/inlineMovieCardRefMap'
import { mentionChipLabelFromRow } from '../../lib/mentionChipDisplayLabel'
import { mentionProfileKeyFromSlug, type MentionProfileRow } from '../../lib/mentionProfileLookupUtils'
import { loadReactionCatalog } from '../../lib/reactionCatalogCache'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'
import { SpoilerRevealBlock } from './SpoilerRevealBlock'

const MENTION_CHIP_CLASS =
  'mx-0.5 inline-block rounded-md border border-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_50%,transparent)] bg-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_14%,transparent)] px-1 py-0.5 align-[-0.12em] text-[0.92em] font-semibold tabular-nums text-(--tgui--text_color) no-underline transition-opacity hover:opacity-95 active:opacity-90'

const CARD_CHIP_CLASS =
  'mx-0.5 inline-block max-w-[min(92vw,18rem)] truncate rounded-md border border-[color-mix(in_srgb,#f87171_52%,transparent)] bg-[color-mix(in_srgb,#f87171_14%,transparent)] px-1 py-0.5 align-[-0.12em] text-[0.92em] font-semibold tabular-nums text-(--tgui--text_color) no-underline transition-opacity hover:opacity-95 active:opacity-90'

const INLINE_CARD_UNAVAILABLE = 'Карточка недоступна'

/** Нет сегментов mention — lookup для @ не используется. */
const NO_MENTION_SLUGS: ReadonlyMap<string, MentionProfileRow> = new Map()

type CommentBodyWithReactionTokensProps = {
  text: string
  className?: string
  /**
   * Adds `data-segment` + `data-char-start` / `data-char-end` (UTF-16 half-open) on each segment
   * so draft overlays can position a fake caret over rich markup.
   */
  annotateCharRanges?: boolean
  /** Разрешённые подписи для токенов ⟦c{id}⟧ (из API или локально при наборе). */
  inlineMovieCardRefs?: ReadonlyMap<number, InlineMovieCardRefMeta>
  /** Сниппеты ⟦@slug⟧ с сервера (имя для всех зрителей, не только из контекста подписок). */
  referencedMentions?: readonly ReferencedMentionSnippet[]
  /** Adds to every annotated segment range (for nested spoiler/plain slices). */
  rangeOffset?: number
}

function buildCatalogMaps(catalog: ReactionGroupedCatalog): {
  urlById: Map<number, string>
  shortcodeToId: Map<string, number>
} {
  const urlById = new Map<number, string>()
  const shortcodeToId = new Map<string, number>()
  for (const tab of catalog.tabs) {
    for (const it of tab.items) {
      urlById.set(it.id, it.image_url)
      if (it.shortcode !== '') {
        shortcodeToId.set(it.shortcode, it.id)
      }
    }
  }
  return { urlById, shortcodeToId }
}

function segmentDomAttrs(
  seg: CommentTextSegmentWithRange | { rangeStart: number; rangeEnd: number },
  kind: 'text' | 'reaction' | 'mention' | 'card_ref' | 'spoiler',
  on: boolean,
  rangeOffset = 0,
): Record<string, string> {
  if (!on) {
    return {}
  }
  return {
    'data-segment': kind,
    'data-char-start': String(seg.rangeStart + rangeOffset),
    'data-char-end': String(seg.rangeEnd + rangeOffset),
  }
}

export function CommentBodyWithReactionTokens({
  text,
  className,
  annotateCharRanges = false,
  inlineMovieCardRefs,
  referencedMentions,
  rangeOffset = 0,
}: CommentBodyWithReactionTokensProps) {
  const mentionProfiles = useMentionProfileLookup()
  const spoilerParts = useMemo(() => splitTextWithSpoilers(text), [text])
  const [urlById, setUrlById] = useState<Map<number, string>>(() => new Map())
  const [shortcodeToId, setShortcodeToId] = useState<Map<string, number>>(() => new Map())
  const segments = useMemo(
    () => splitCommentTextIntoSegmentsWithRanges(text, shortcodeToId),
    [text, shortcodeToId],
  )
  const textHasMentionTokens = useMemo(
    () => segments.some((s) => s.type === 'mention'),
    [segments],
  )
  const mentionRowBySlug = useMemo((): ReadonlyMap<string, MentionProfileRow> => {
    if (!textHasMentionTokens) {
      return NO_MENTION_SLUGS
    }
    const extras = referencedMentions ?? []
    if (extras.length === 0) {
      return mentionProfiles
    }
    const m = new Map<string, MentionProfileRow>(mentionProfiles)
    for (const s of extras) {
      if (s == null || typeof s !== 'object') {
        continue
      }
      const key = mentionProfileKeyFromSlug(s.profile_slug)
      m.set(key, {
        userId: s.user_id,
        username: s.username,
        display_name: s.display_name,
        first_name: s.first_name,
        last_name: s.last_name,
        display_label: s.display_label,
      })
    }
    return m
  }, [mentionProfiles, referencedMentions, textHasMentionTokens])
  const needsCatalog = useMemo(
    () => text.includes(':') || segments.some((s) => s.type === 'reaction'),
    [segments, text],
  )
  const [catalogError, setCatalogError] = useState<string | null>(null)

  useEffect(() => {
    if (!needsCatalog) {
      return
    }
    let alive = true
    void (async () => {
      try {
        const cat = await loadReactionCatalog()
        if (!alive) return
        const maps = buildCatalogMaps(cat)
        setUrlById(maps.urlById)
        setShortcodeToId(maps.shortcodeToId)
        setCatalogError(null)
      } catch (e) {
        if (!alive) return
        setCatalogError(e instanceof ApiError ? formatApiDetail(e.detail) : 'Реакции недоступны')
      }
    })()
    return () => {
      alive = false
    }
  }, [needsCatalog])

  if (spoilerParts.length === 0) {
    return null
  }

  const hasSpoilers = spoilerParts.some((part) => part.type === 'spoiler')

  if (hasSpoilers) {
    return (
      <span className={className}>
        {catalogError != null && !annotateCharRanges ? (
          <span className="text-[11px] text-(--tgui--destructive_text_color)">{catalogError} · </span>
        ) : null}
        {spoilerParts.map((part, i) => {
          if (part.type === 'plain') {
            if (part.value === '') {
              return null
            }
            return (
              <CommentBodyWithReactionTokens
                key={`plain-${i}`}
                text={part.value}
                annotateCharRanges={annotateCharRanges}
                inlineMovieCardRefs={inlineMovieCardRefs}
                referencedMentions={referencedMentions}
                rangeOffset={part.rangeStart + rangeOffset}
              />
            )
          }
          const innerOffset = part.rangeStart + part.openMarker.length + rangeOffset
          const innerBody = (
            <CommentBodyWithReactionTokens
              text={part.value}
              inlineMovieCardRefs={inlineMovieCardRefs}
              referencedMentions={referencedMentions}
              annotateCharRanges={annotateCharRanges}
              rangeOffset={innerOffset}
            />
          )
          if (annotateCharRanges) {
            return (
              <span
                key={`spoiler-${i}`}
                className="inline rounded-md bg-[color-mix(in_srgb,var(--tgui--hint_color)_12%,transparent)] px-0.5"
                {...segmentDomAttrs(part, 'spoiler', true, rangeOffset)}
              >
                {part.openMarker}
                {innerBody}
                {part.closeMarker}
              </span>
            )
          }
          return (
            <span key={`spoiler-${i}`} className="inline">
              <SpoilerRevealBlock>{innerBody}</SpoilerRevealBlock>
            </span>
          )
        })}
      </span>
    )
  }

  if (segments.length === 0) {
    return null
  }

  return (
    <span className={className}>
      {catalogError != null && !annotateCharRanges ? (
        <span className="text-[11px] text-(--tgui--destructive_text_color)">{catalogError} · </span>
      ) : null}
      {segments.map((seg, i) => {
        if (seg.type === 'text') {
          return (
            <span key={`t-${i}`} className="whitespace-pre-wrap" {...segmentDomAttrs(seg, 'text', annotateCharRanges, rangeOffset)}>
              {seg.value}
            </span>
          )
        }
        if (seg.type === 'mention') {
          const profileKey = mentionProfileKeyFromSlug(seg.profileSlug)
          const row: MentionProfileRow | undefined = mentionRowBySlug.get(profileKey)
          const handle = mentionChipLabelFromRow(row, profileKey)
          const label = `@${handle}`
          const slugTitle = `@${seg.profileSlug}`
          if (!annotateCharRanges) {
            if (row != null) {
              const chipTitle =
                handle === seg.profileSlug ? slugTitle : `${label} (${slugTitle})`
              return (
                <Link
                  key={`m-${i}`}
                  to={`/u/${encodeURIComponent(row.userId)}`}
                  className={MENTION_CHIP_CLASS}
                  title={chipTitle}
                  aria-label={`Профиль ${label}`}
                  onClick={(e) => e.stopPropagation()}
                >
                  {label}
                </Link>
              )
            }
            return (
              <span key={`m-${i}`} className={MENTION_CHIP_CLASS} title={slugTitle}>
                {label}
              </span>
            )
          }
          const mentionInner =
            row != null ? (
              <Link
                to={`/u/${encodeURIComponent(row.userId)}`}
                className={MENTION_CHIP_CLASS}
                title={handle === seg.profileSlug ? slugTitle : `${label} (${slugTitle})`}
                aria-label={`Профиль ${label}`}
                onClick={(e) => e.stopPropagation()}
              >
                {label}
              </Link>
            ) : (
              <span className={MENTION_CHIP_CLASS} title={slugTitle}>
                {label}
              </span>
            )
          return (
            <span key={`m-${i}`} className="inline" {...segmentDomAttrs(seg, 'mention', true, rangeOffset)}>
              {mentionInner}
            </span>
          )
        }
        if (seg.type === 'card_ref') {
          const meta = inlineMovieCardRefs?.get(seg.movieCardId)
          const title = meta?.film_title ?? INLINE_CARD_UNAVAILABLE
          const yearSuffix = meta?.film_year != null ? ` (${meta.film_year})` : ''
          const display = `${title}${yearSuffix}`
          const chip = (
            <Link
              to={`/cards/${seg.movieCardId}`}
              className={CARD_CHIP_CLASS}
              title={display}
              aria-label={`Карточка: ${display}`}
              onClick={(e) => e.stopPropagation()}
            >
              {title}
              {meta?.film_year != null ? <span className="font-normal opacity-90"> · {meta.film_year}</span> : null}
            </Link>
          )
          if (!annotateCharRanges) {
            return (
              <span key={`c-${i}`} className="inline">
                {chip}
              </span>
            )
          }
          return (
            <span key={`c-${i}`} className="inline" {...segmentDomAttrs(seg, 'card_ref', true, rangeOffset)}>
              {chip}
            </span>
          )
        }
        const src = urlById.get(seg.reactionTypeId)
        if (src == null) {
          return (
            <span
              key={`r-${i}`}
              className="inline-block align-[-0.15em] text-[13px] opacity-70"
              title="Реакция"
              {...segmentDomAttrs(seg, 'reaction', annotateCharRanges, rangeOffset)}
            >
              ·
            </span>
          )
        }
        return (
          <span
            key={`r-${i}`}
            className="inline-block align-[-0.24em]"
            {...segmentDomAttrs(seg, 'reaction', annotateCharRanges, rangeOffset)}
          >
            <img
              src={resolveApiMediaUrl(src)}
              alt=""
              className="mx-0.5 inline-block size-[1.4em] align-[-0.24em] object-contain"
              loading="lazy"
            />
          </span>
        )
      })}
    </span>
  )
}
