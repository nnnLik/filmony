import { useEffect, type RefObject } from 'react'

const MAX_SHIFT_PX = 8
const LERP = 0.12

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

/**
 * Writes --poster-px / --poster-py on a poster node from pointer movement over the element
 * or deviceorientation when available. Pair with `.filmony-poster-parallax` in CSS.
 */
export function usePosterParallax(
  ref: RefObject<HTMLElement | null>,
  enabled: boolean,
): void {
  useEffect(() => {
    const el = ref.current
    if (!enabled || el == null) {
      el?.style.setProperty('--poster-px', '0px')
      el?.style.setProperty('--poster-py', '0px')
      return
    }

    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      el.style.setProperty('--poster-px', '0px')
      el.style.setProperty('--poster-py', '0px')
      return
    }

    const target = { x: 0, y: 0 }
    const current = { x: 0, y: 0 }
    let raf = 0

    const applyTarget = (x: number, y: number) => {
      target.x = clamp(x, -MAX_SHIFT_PX, MAX_SHIFT_PX)
      target.y = clamp(y, -MAX_SHIFT_PX, MAX_SHIFT_PX)
    }

    const tick = () => {
      current.x += (target.x - current.x) * LERP
      current.y += (target.y - current.y) * LERP
      el.style.setProperty('--poster-px', `${current.x.toFixed(2)}px`)
      el.style.setProperty('--poster-py', `${current.y.toFixed(2)}px`)
      raf = window.requestAnimationFrame(tick)
    }
    raf = window.requestAnimationFrame(tick)

    const onOrientation = (event: DeviceOrientationEvent) => {
      applyTarget(
        ((event.gamma ?? 0) / 35) * MAX_SHIFT_PX,
        ((event.beta ?? 0) / 50) * MAX_SHIFT_PX,
      )
    }

    const onPointer = (event: PointerEvent) => {
      const rect = el.getBoundingClientRect()
      if (rect.width <= 0 || rect.height <= 0) return
      const x = ((event.clientX - rect.left) / rect.width - 0.5) * MAX_SHIFT_PX * 1.6
      const y = ((event.clientY - rect.top) / rect.height - 0.5) * MAX_SHIFT_PX * 1.4
      applyTarget(x, y)
    }

    const onPointerLeave = () => {
      applyTarget(0, 0)
    }

    window.addEventListener('deviceorientation', onOrientation)
    el.addEventListener('pointermove', onPointer)
    el.addEventListener('pointerleave', onPointerLeave)

    return () => {
      window.cancelAnimationFrame(raf)
      window.removeEventListener('deviceorientation', onOrientation)
      el.removeEventListener('pointermove', onPointer)
      el.removeEventListener('pointerleave', onPointerLeave)
      el.style.setProperty('--poster-px', '0px')
      el.style.setProperty('--poster-py', '0px')
    }
  }, [enabled, ref])
}
