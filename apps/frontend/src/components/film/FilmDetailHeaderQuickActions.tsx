import { IconButton } from '@telegram-apps/telegram-ui'
import { BookmarkPlus, Link2 } from 'lucide-react'
import type { ReactNode } from 'react'

import { copyTextToClipboard } from '../../lib/copyTextToClipboard'
import { safeHapticSuccess } from '../../lib/safeHaptic'

export type FilmDetailHeaderQuickActionsProps = {
  deepLinkUrl?: string | null
  isOwner?: boolean
  favorite?: ReactNode
  onSaveSheet?: () => void
  className?: string
}

export function FilmDetailHeaderQuickActions({
  deepLinkUrl,
  isOwner = false,
  favorite,
  onSaveSheet,
  className = '',
}: FilmDetailHeaderQuickActionsProps) {
  const trimmedLink = deepLinkUrl?.trim() ?? ''

  return (
    <div className={`flex shrink-0 items-center gap-0.5 ${className}`.trim()}>
      {trimmedLink !== '' ? (
        <IconButton
          type="button"
          size="s"
          mode="gray"
          aria-label="Скопировать ссылку"
          onClick={() => {
            void (async () => {
              const ok = await copyTextToClipboard(trimmedLink)
              if (ok) safeHapticSuccess()
            })()
          }}
        >
          <Link2 className="relative z-1 block size-[18px]" strokeWidth={1.75} aria-hidden />
        </IconButton>
      ) : null}
      {isOwner ? favorite : null}
      {!isOwner && onSaveSheet != null ? (
        <IconButton
          type="button"
          size="s"
          mode="gray"
          aria-label="Оценить или сохранить в «Позже»"
          onClick={onSaveSheet}
        >
          <BookmarkPlus className="relative z-1 block size-4.5" strokeWidth={1.75} aria-hidden />
        </IconButton>
      ) : null}
    </div>
  )
}
