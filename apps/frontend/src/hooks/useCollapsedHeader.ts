import { useEffect, useState } from 'react'

/** Collapse when the window has scrolled more than this many pixels. */
export const COLLAPSED_HEADER_SCROLL_THRESHOLD_PX = 160

function readWindowScrollY(): number {
  if (typeof window === 'undefined') {
    return 0
  }
  return window.scrollY || document.documentElement.scrollTop
}

function isCollapsedFromScroll(): boolean {
  return readWindowScrollY() > COLLAPSED_HEADER_SCROLL_THRESHOLD_PX
}

/**
 * True when the window/document has scrolled more than 160px.
 * Profile and AppShell scroll with the window; AppShell main is not an overflow container.
 */
export function useCollapsedHeader(): boolean {
  const [collapsed, setCollapsed] = useState(isCollapsedFromScroll)

  useEffect(() => {
    const onScroll = () => {
      setCollapsed(isCollapsedFromScroll())
    }
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => {
      window.removeEventListener('scroll', onScroll)
    }
  }, [])

  return collapsed
}
