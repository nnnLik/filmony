import { useEffect } from 'react'

/** Map vertical mouse wheel to horizontal scroll when the element overflows on X. */
export function useHorizontalWheelScroll(el: HTMLElement | null): void {
  useEffect(() => {
    if (el == null) {
      return
    }

    const onWheel = (event: WheelEvent) => {
      if (el.scrollWidth <= el.clientWidth + 1) {
        return
      }
      if (Math.abs(event.deltaX) > Math.abs(event.deltaY)) {
        return
      }
      if (event.deltaY === 0) {
        return
      }
      event.preventDefault()
      el.scrollLeft += event.deltaY
    }

    el.addEventListener('wheel', onWheel, { passive: false })
    return () => {
      el.removeEventListener('wheel', onWheel)
    }
  }, [el])
}
