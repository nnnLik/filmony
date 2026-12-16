import { useCallback, useEffect, useRef, useState, type RefCallback } from 'react'

type UsePullToRefreshOptions = {
  onRefresh: () => Promise<unknown> | void
  disabled?: boolean
  /** Pull distance in px required to trigger refresh. */
  threshold?: number
}

function pageScrollTop(): number {
  return window.scrollY || document.documentElement.scrollTop || 0
}

export function usePullToRefresh({
  onRefresh,
  disabled = false,
  threshold = 72,
}: UsePullToRefreshOptions): {
  setPullTarget: RefCallback<HTMLElement | null>
  pullDistance: number
  refreshing: boolean
} {
  const [pullDistance, setPullDistance] = useState(0)
  const [refreshing, setRefreshing] = useState(false)
  const targetRef = useRef<HTMLElement | null>(null)
  const touchStartY = useRef(0)
  const pullingRef = useRef(false)
  const pullDistanceRef = useRef(0)
  const onRefreshRef = useRef(onRefresh)

  useEffect(() => {
    onRefreshRef.current = onRefresh
  }, [onRefresh])

  const setPullTarget = useCallback<RefCallback<HTMLElement | null>>((node) => {
    targetRef.current = node
  }, [])

  useEffect(() => {
    if (disabled) {
      return
    }

    const onTouchStart = (event: TouchEvent) => {
      if (refreshing) {
        return
      }
      const target = targetRef.current
      if (target != null && !target.contains(event.target as Node)) {
        return
      }
      if (pageScrollTop() > 2) {
        return
      }
      touchStartY.current = event.touches[0]?.clientY ?? 0
      pullingRef.current = true
    }

    const onTouchMove = (event: TouchEvent) => {
      if (!pullingRef.current || refreshing) {
        return
      }
      if (pageScrollTop() > 2) {
        pullingRef.current = false
        pullDistanceRef.current = 0
        setPullDistance(0)
        return
      }
      const y = event.touches[0]?.clientY ?? 0
      const delta = Math.max(0, y - touchStartY.current)
      if (delta > 0) {
        const next = Math.min(delta, threshold * 1.8)
        pullDistanceRef.current = next
        setPullDistance(next)
        if (delta > 8) {
          event.preventDefault()
        }
      }
    }

    const finishPull = () => {
      if (!pullingRef.current) {
        return
      }
      pullingRef.current = false
      const shouldRefresh = pullDistanceRef.current >= threshold
      pullDistanceRef.current = 0
      setPullDistance(0)
      if (!shouldRefresh || refreshing) {
        return
      }
      setRefreshing(true)
      void Promise.resolve(onRefreshRef.current()).finally(() => {
        setRefreshing(false)
      })
    }

    document.addEventListener('touchstart', onTouchStart, { passive: true })
    document.addEventListener('touchmove', onTouchMove, { passive: false })
    document.addEventListener('touchend', finishPull)
    document.addEventListener('touchcancel', finishPull)

    return () => {
      document.removeEventListener('touchstart', onTouchStart)
      document.removeEventListener('touchmove', onTouchMove)
      document.removeEventListener('touchend', finishPull)
      document.removeEventListener('touchcancel', finishPull)
    }
  }, [disabled, refreshing, threshold])

  return { setPullTarget, pullDistance, refreshing }
}