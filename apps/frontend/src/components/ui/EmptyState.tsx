import type { MicroFunPoolKey } from '../../lib/microFun'
import { useMicroFunLine } from '../../lib/microFun'

import { EmptyState as UnifiedEmptyState } from './states/EmptyState'

type EmptyStateAction = {
  label: string
  onClick?: () => void
  href?: string
}

type EmptyStateProps = {
  message: string
  action?: EmptyStateAction
  variant?: 'panel' | 'plain'
  playfulKey?: MicroFunPoolKey
  playfulSeedUserId?: string | number | null
  playfulMessagePrefix?: string
}

function LegacyPlayfulEmptyState({
  message,
  action,
  playfulKey,
  playfulSeedUserId,
  playfulMessagePrefix,
  className,
}: EmptyStateProps & { className?: string }) {
  const playfulLine = useMicroFunLine(
    playfulKey ?? 'feed_empty',
    message,
    playfulKey != null ? (playfulSeedUserId ?? null) : null,
  )
  const displayMessage = `${playfulMessagePrefix ?? ''}${playfulLine}`
  return <UnifiedEmptyState title={displayMessage} action={action} className={className} />
}

/** @deprecated Prefer `components/ui/states` EmptyState with title + description. */
export function EmptyState({
  message,
  action,
  variant: _variant = 'panel',
  playfulKey,
  playfulSeedUserId,
  playfulMessagePrefix,
}: EmptyStateProps) {
  if (playfulKey != null) {
    return (
      <LegacyPlayfulEmptyState
        message={message}
        action={action}
        playfulKey={playfulKey}
        playfulSeedUserId={playfulSeedUserId}
        playfulMessagePrefix={playfulMessagePrefix}
      />
    )
  }
  return <UnifiedEmptyState title={message} action={action} />
}
