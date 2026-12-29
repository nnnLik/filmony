import type { CSSProperties } from 'react'

import { copy } from '../../../lib/copy/ru'

import './states.css'

export type SuccessStateProps = {
  message?: string
  className?: string
}

export function SuccessState({ message = copy.states.success.saved, className }: SuccessStateProps) {
  return (
    <div
      className={`filmony-ui-state filmony-ui-state--success ${className ?? ''}`}
      role="status"
      aria-live="polite"
    >
      <p
        className="filmony-ui-state--success__text motion-confirm-type"
        style={{ '--motion-chars': message.length } as CSSProperties}
      >
        {message}
      </p>
    </div>
  )
}
