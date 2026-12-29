import { ErrorState } from './states/ErrorState'

import './states/states.css'

type ListErrorStateProps = {
  message: string
  onRetry?: () => void
}

/** @deprecated Prefer `components/ui/states` ErrorState. */
export function ListErrorState({ message, onRetry }: ListErrorStateProps) {
  if (onRetry != null) {
    return <ErrorState message={message} onRetry={onRetry} />
  }
  return (
    <div className="filmony-ui-state filmony-ui-state--error">
      <p className="filmony-ui-state__description">{message}</p>
    </div>
  )
}
