import { notifyContainerScroll } from '../../lib/bottomNavAutoHide'

import {
  deleteScrollContainerEntry,
  getScrollContainerFromRegistry,
  setScrollContainerEntry,
} from './scrollContainerRegistry'

export { readMaxRegisteredContainerScrollTop } from './scrollContainerRegistry'

export function registerScrollContainer(id: string, element: HTMLElement): () => void {
  setScrollContainerEntry(id, element)
  const onScroll = () => {
    notifyContainerScroll(element)
  }
  element.addEventListener('scroll', onScroll, { passive: true })
  return () => {
    element.removeEventListener('scroll', onScroll)
    deleteScrollContainerEntry(id)
  }
}

export function getScrollContainer(id: string): HTMLElement | null {
  return getScrollContainerFromRegistry(id)
}
