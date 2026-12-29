import { copy } from '../../lib/copy/ru'

import { InlineLoadingState } from './InlineLoadingState'

const defaultLoadingMessage = `${copy.common.loading}…`

type PageLoadingStateProps = {
  message?: string
  variant?: 'text' | 'spinner'
  /** Auth gate copy — «Вход…» */
  authPending?: boolean
  className?: string
}

export function PageLoadingState({
  message = defaultLoadingMessage,
  variant = 'text',
  authPending = false,
  className,
}: PageLoadingStateProps) {
  return (
    <div className={`min-h-dvh ${className ?? ''}`}>
      <InlineLoadingState
        message={authPending ? copy.common.authPending : message}
        variant={variant}
        className="py-10"
      />
    </div>
  )
}
