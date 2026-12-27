import { IconButton } from '@telegram-apps/telegram-ui'
import { MoreHorizontal } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'

import { dismissFeedItem, hideFeedSourceBySlug } from '../../api/feedPreferencesApi'
import { ApiError, formatApiDetail } from '../../api/client'
import {
  type FeedNewsActionChip,
  visibleFeedNewsActionChips,
} from '../../lib/feedNewsActions'
import { invalidateGlobalFeedAfterNewsAction } from '../../lib/invalidateGlobalFeedAfterNewsAction'
import { openExternalUrl } from '../../lib/openExternalUrl'
import { safeHapticSuccess } from '../../lib/safeHaptic'
import { useWatchlistQuickAdd } from '../../hooks/useWatchlistQuickAdd'
import { watchlistBindingFromFilmId } from '../../lib/watchlistBinding'

const CHIP_CLASS =
  'shrink-0 rounded-full border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-2.5 py-1 text-[11px] font-medium text-(--tgui--text_color) transition-opacity active:opacity-80 disabled:opacity-50'

type MediaNewsFeedActionsProps = {
  newsId: number
  sourceSlug: string
  externalLink: string
  filmId?: number | null
  authenticated: boolean
  onActionComplete?: () => void
  viewerUserId?: string | null
}

export function MediaNewsFeedActions({
  newsId,
  sourceSlug,
  externalLink,
  filmId,
  authenticated,
  onActionComplete,
  viewerUserId,
}: MediaNewsFeedActionsProps) {
  const queryClient = useQueryClient()
  const quickAdd = useWatchlistQuickAdd()
  const [menuOpen, setMenuOpen] = useState(false)
  const [busyId, setBusyId] = useState<string | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const menuRef = useRef<HTMLDivElement>(null)

  const chips = visibleFeedNewsActionChips({
    authenticated,
    filmId,
    hasExternalLink: externalLink.trim() !== '',
  })

  useEffect(() => {
    if (!menuOpen) return
    const onDoc = (e: MouseEvent) => {
      if (menuRef.current != null && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false)
      }
    }
    document.addEventListener('mousedown', onDoc)
    return () => document.removeEventListener('mousedown', onDoc)
  }, [menuOpen])

  const finish = useCallback(async () => {
    await invalidateGlobalFeedAfterNewsAction(queryClient, viewerUserId)
    onActionComplete?.()
    safeHapticSuccess()
  }, [onActionComplete, queryClient, viewerUserId])

  const runChip = useCallback(
    async (chip: FeedNewsActionChip) => {
      setErr(null)
      setBusyId(chip.id)
      try {
        if (chip.id === 'open_source') {
          return
        }
        if (chip.id === 'not_interested') {
          await dismissFeedItem('media_news', newsId)
          await finish()
          return
        }
        if (chip.id === 'hide_source') {
          await hideFeedSourceBySlug(sourceSlug)
          await finish()
          return
        }
        if (chip.id === 'watch_later' && filmId != null && filmId > 0) {
          const result = await quickAdd.add(await watchlistBindingFromFilmId(filmId))
          if (!result.ok) {
            setErr(result.error)
            return
          }
          safeHapticSuccess()
        }
      } catch (e) {
        setErr(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось выполнить действие')
      } finally {
        setBusyId(null)
      }
    },
    [filmId, finish, newsId, quickAdd, sourceSlug],
  )

  if (chips.length === 0) {
    return null
  }

  return (
    <div className="px-0.5">
      <div className="flex flex-wrap items-center gap-1.5">
        {chips.map((chip) => (
          <button
            key={chip.id}
            type="button"
            className={CHIP_CLASS}
            disabled={busyId != null}
            onClick={(e) => {
              e.stopPropagation()
              if (chip.id === 'open_source') {
                openExternalUrl(externalLink)
                return
              }
              void runChip(chip)
            }}
          >
            {chip.label}
          </button>
        ))}
        <div className="relative ml-auto shrink-0" ref={menuRef}>
          <IconButton
            size="s"
            mode="plain"
            aria-label="Ещё действия"
            aria-expanded={menuOpen}
            onClick={(e) => {
              e.stopPropagation()
              setMenuOpen((v) => !v)
            }}
          >
            <MoreHorizontal className="block size-[18px]" aria-hidden />
          </IconButton>
          {menuOpen ? (
            <span
              className="absolute right-0 z-10 mt-1 flex min-w-44 flex-col rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) py-1 shadow-lg"
              role="menu"
            >
              {chips.map((chip) => (
                <button
                  key={`menu-${chip.id}`}
                  type="button"
                  role="menuitem"
                  className="px-3 py-2 text-left text-sm text-(--tgui--text_color) active:bg-(--tgui--secondary_bg_color)"
                  onClick={(e) => {
                    e.stopPropagation()
                    setMenuOpen(false)
                    if (chip.id === 'open_source') {
                      openExternalUrl(externalLink)
                      return
                    }
                    void runChip(chip)
                  }}
                >
                  {chip.label}
                </button>
              ))}
            </span>
          ) : null}
        </div>
      </div>
      {err != null ? <p className="mt-1 text-xs text-(--tgui--destructive_text_color)">{err}</p> : null}
    </div>
  )
}
