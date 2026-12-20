import { useEffect, useState } from 'react'

export const BOTTOM_NAV_NEAR_TOP_PX = 8
export const BOTTOM_NAV_SCROLL_DELTA_PX = 6

export type BottomNavScrollReducerState = {
  lastY: number
  visible: boolean
}

export const initialBottomNavScrollState = (): BottomNavScrollReducerState => ({
  lastY: 0,
  visible: true,
})

export function applyBottomNavScrollDelta(
  state: BottomNavScrollReducerState,
  scrollY: number,
): BottomNavScrollReducerState {
  if (scrollY <= BOTTOM_NAV_NEAR_TOP_PX) {
    return { lastY: scrollY, visible: true }
  }

  const delta = scrollY - state.lastY
  if (Math.abs(delta) < BOTTOM_NAV_SCROLL_DELTA_PX) {
    return state
  }

  if (delta > 0) {
    return { lastY: scrollY, visible: false }
  }

  return { lastY: scrollY, visible: true }
}

export function readWindowScrollY(): number {
  if (typeof window === 'undefined') {
    return 0
  }
  return window.scrollY || document.documentElement.scrollTop || 0
}

type VisibilityListener = (visible: boolean) => void

let reducerState = initialBottomNavScrollState()
let navVisible = true
const visibilityListeners = new Set<VisibilityListener>()

function emitVisibility(visible: boolean) {
  if (navVisible === visible) {
    return
  }
  navVisible = visible
  visibilityListeners.forEach((listener) => {
    listener(visible)
  })
}

function ingestScrollY(scrollY: number) {
  const next = applyBottomNavScrollDelta(reducerState, scrollY)
  reducerState = next
  emitVisibility(next.visible)
}

export function subscribeBottomNavVisibility(listener: VisibilityListener): () => void {
  visibilityListeners.add(listener)
  listener(navVisible)
  return () => {
    visibilityListeners.delete(listener)
  }
}

export function resetBottomNavScrollController(
  baselineScrollY: number = readWindowScrollY(),
): void {
  reducerState = { lastY: baselineScrollY, visible: true }
  emitVisibility(true)
}

export function notifyWindowScroll(scrollY: number = readWindowScrollY()): void {
  ingestScrollY(scrollY)
}

export function notifyContainerScroll(element: HTMLElement): void {
  ingestScrollY(element.scrollTop)
}

export function useBottomNavVisible(): boolean {
  const [visible, setVisible] = useState(navVisible)
  useEffect(() => subscribeBottomNavVisibility(setVisible), [])
  return visible
}

/** Same scroll chrome visibility (feed header + bottom nav). */
export const useScrollChromeVisible = useBottomNavVisible
