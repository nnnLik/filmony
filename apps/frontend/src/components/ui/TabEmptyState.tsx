import type { MicroFunPoolKey } from '../../lib/microFun'
import { useMicroFunLine } from '../../lib/microFun'

import { EmptyState as UnifiedEmptyState } from './states/EmptyState'

type TabEmptyStateAction = {
  label: string
  onClick?: () => void
  href?: string
}

type TabEmptyStateProps = {
  poolKey?: MicroFunPoolKey
  fallback: string
  userId?: string | number | null
  action?: TabEmptyStateAction
  className?: string
}

function TabEmptyPlayful({
  poolKey,
  fallback,
  userId,
  action,
  className,
}: Required<Pick<TabEmptyStateProps, 'poolKey' | 'fallback'>> &
  Pick<TabEmptyStateProps, 'userId' | 'action' | 'className'>) {
  const line = useMicroFunLine(poolKey, fallback, userId ?? null)
  return <UnifiedEmptyState title={line} action={action} className={className} />
}

/** @deprecated Prefer `components/ui/states` EmptyState. */
export function TabEmptyState({
  poolKey,
  fallback,
  userId,
  action,
  className,
}: TabEmptyStateProps) {
  if (poolKey != null) {
    return (
      <TabEmptyPlayful
        poolKey={poolKey}
        fallback={fallback}
        userId={userId}
        action={action}
        className={className}
      />
    )
  }
  return <UnifiedEmptyState title={fallback} action={action} className={className} />
}
