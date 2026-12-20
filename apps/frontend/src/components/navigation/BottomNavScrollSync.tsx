import { useEffect } from 'react'
import { useLocation } from 'react-router'

import { readMaxRegisteredContainerScrollTop } from '../../features/scrollRestore/scrollContainerRegistry'
import {
  notifyWindowScroll,
  readWindowScrollY,
  resetBottomNavScrollController,
} from '../../lib/bottomNavAutoHide'

export function BottomNavScrollSync() {
  const { pathname } = useLocation()

  useEffect(() => {
    const baseline = Math.max(readWindowScrollY(), readMaxRegisteredContainerScrollTop())
    resetBottomNavScrollController(baseline)
  }, [pathname])

  useEffect(() => {
    if (typeof window === 'undefined') {
      return undefined
    }
    const onScroll = () => {
      notifyWindowScroll()
    }
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [])

  return null
}
