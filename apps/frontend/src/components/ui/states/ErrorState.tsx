import { Button } from '@telegram-apps/telegram-ui'

import { copy } from '../../../lib/copy/ru'

import './states.css'

export type ErrorStateProps = {
  message: string
  onRetry: () => void
  className?: string
}

export function ErrorState({ message, onRetry, className }: ErrorStateProps) {
  return (
    <div className={`filmony-ui-state filmony-ui-state--error ${className ?? ''}`} role="alert">
      <p className="filmony-ui-state__description">{message}</p>
      <div className="filmony-ui-state__action">
        <Button stretched onClick={onRetry}>
          {copy.common.retry}
        </Button>
      </div>
    </div>
  )
}
