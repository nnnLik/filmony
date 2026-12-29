import './states.css'

export type LoadingStateLayout = 'feed' | 'list' | 'rows'

export type LoadingStateProps = {
  rows?: number
  layout?: LoadingStateLayout
  className?: string
  'aria-label'?: string
}

function ListSkeletonRow() {
  return (
    <div className="filmony-ui-state-loading__row" aria-hidden>
      <div className="filmony-ui-state-shimmer filmony-ui-state-shimmer--poster" />
      <div className="min-w-0 flex-1">
        <div className="filmony-ui-state-shimmer filmony-ui-state-shimmer--line-lg" />
        <div className="filmony-ui-state-shimmer filmony-ui-state-shimmer--line-sm" />
      </div>
    </div>
  )
}

export function LoadingState({
  rows = 3,
  layout = 'rows',
  className,
  'aria-label': ariaLabel,
}: LoadingStateProps) {
  const safeRows = Math.max(1, Math.min(rows, 12))

  if (layout === 'list') {
    return (
      <div
        className={`filmony-ui-state-loading filmony-ui-state-loading--list ${className ?? ''}`}
        role="status"
        aria-busy="true"
        aria-label={ariaLabel}
      >
        {Array.from({ length: safeRows }, (_, i) => (
          <ListSkeletonRow key={i} />
        ))}
      </div>
    )
  }

  if (layout === 'feed') {
    return (
      <div
        className={`filmony-ui-state-loading ${className ?? ''}`}
        role="status"
        aria-busy="true"
        aria-label={ariaLabel}
      >
        {Array.from({ length: safeRows }, (_, i) => (
          <div
            key={i}
            className="filmony-ui-state-shimmer filmony-ui-state-shimmer--feed"
            aria-hidden
          />
        ))}
      </div>
    )
  }

  return (
    <div
      className={`filmony-ui-state-loading ${className ?? ''}`}
      role="status"
      aria-busy="true"
      aria-label={ariaLabel}
    >
      {Array.from({ length: safeRows }, (_, i) => (
        <div
          key={i}
          className="filmony-ui-state-shimmer filmony-ui-state-shimmer--block"
          aria-hidden
        />
      ))}
    </div>
  )
}
