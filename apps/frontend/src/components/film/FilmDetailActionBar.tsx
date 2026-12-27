import { Button } from '@telegram-apps/telegram-ui'
import { BookmarkPlus, Share2 } from 'lucide-react'
import type { ReactNode } from 'react'

export type FilmDetailActionBarProps = {
  primary: ReactNode
  onWatchLater?: () => void
  watchLaterLabel?: string
  watchLaterDisabled?: boolean
  onShare?: () => void
  shareLabel?: string
  className?: string
}

export function FilmDetailActionBar({
  primary,
  onWatchLater,
  watchLaterLabel = 'В позже',
  watchLaterDisabled = false,
  onShare,
  shareLabel = 'Поделиться',
  className,
}: FilmDetailActionBarProps) {
  return (
    <div className={`flex flex-col gap-2 ${className ?? ''}`}>
      {primary}
      <div className="grid grid-cols-2 gap-2">
        {onWatchLater != null ? (
          <Button
            mode="gray"
            stretched
            disabled={watchLaterDisabled}
            onClick={() => onWatchLater()}
          >
            <span className="inline-flex items-center justify-center gap-1.5">
              <BookmarkPlus className="block size-4" aria-hidden />
              {watchLaterLabel}
            </span>
          </Button>
        ) : null}
        {onShare != null ? (
          <Button mode="gray" stretched onClick={() => onShare()}>
            <span className="inline-flex items-center justify-center gap-1.5">
              <Share2 className="block size-4" aria-hidden />
              {shareLabel}
            </span>
          </Button>
        ) : null}
      </div>
    </div>
  )
}
