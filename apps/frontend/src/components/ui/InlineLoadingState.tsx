import { copy } from '../../lib/copy/ru'

import { LoadingState } from './states/LoadingState'

const defaultLoadingMessage = `${copy.common.loading}…`

type InlineLoadingStateProps = {
  message?: string
  variant?: 'text' | 'spinner' | 'skeleton'
  className?: string
  skeletonRows?: number
}

/** @deprecated Prefer `components/ui/states` LoadingState. */
export function InlineLoadingState({
  message = defaultLoadingMessage,
  variant = 'text',
  className,
  skeletonRows = 3,
}: InlineLoadingStateProps) {
  if (variant === 'skeleton') {
    return (
      <div className={className}>
        <LoadingState rows={skeletonRows} layout="rows" />
        {message !== defaultLoadingMessage ? (
          <p className="mt-3 text-center text-sm text-(--filmony-muted)">{message}</p>
        ) : null}
      </div>
    )
  }

  if (variant === 'spinner') {
    return (
      <div className={`flex flex-col items-center justify-center gap-3 px-4 py-16 text-center ${className ?? ''}`}>
        <div
          className="size-8 animate-spin rounded-full border-2 border-(--tgui--divider_color) border-t-(--filmony-mint,#5eead4)"
          aria-hidden
        />
        <p className="text-sm text-(--filmony-muted)">{message}</p>
      </div>
    )
  }

  return (
    <div className={`px-4 py-16 text-center text-sm text-(--filmony-muted) ${className ?? ''}`}>
      <p className="filmony-text-panel inline-block">{message}</p>
    </div>
  )
}
