import { useEffect, type RefObject } from 'react'

const MAX_SHIFT_PX = 12
const LERP = 0.12

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

type GyroPayload = {
  x?: number
  y?: number
}

function readGyro(args: unknown[]): GyroPayload {
  const first = args[0]
  if (first == null || typeof first !== 'object') return {}
  const x = 'x' in first && typeof first.x === 'number' ? first.x : undefined
  const y = 'y' in first && typeof first.y === 'number' ? first.y : undefined
  return { x, y }
}

/**
 * Writes --yr-px / --yr-py on the deck root from TMA gyroscope, deviceorientation, or pointer.
 * Navigation stays on a separate layer; only CSS variables move decorative layers.
 */
export function useYearRecapParallax(
  rootRef: RefObject<HTMLElement | null>,
  enabled: boolean,
): void {
  useEffect(() => {
    const root = rootRef.current
    if (!enabled || root == null) {
      root?.style.setProperty('--yr-px', '0px')
      root?.style.setProperty('--yr-py', '0px')
      return
    }

    const target = { x: 0, y: 0 }
    const current = { x: 0, y: 0 }
    let raf = 0
    let usingGyro = false

    const applyTarget = (x: number, y: number) => {
      target.x = clamp(x, -MAX_SHIFT_PX, MAX_SHIFT_PX)
      target.y = clamp(y, -MAX_SHIFT_PX, MAX_SHIFT_PX)
    }

    const tick = () => {
      current.x += (target.x - current.x) * LERP
      current.y += (target.y - current.y) * LERP
      root.style.setProperty('--yr-px', `${current.x.toFixed(2)}px`)
      root.style.setProperty('--yr-py', `${current.y.toFixed(2)}px`)
      raf = window.requestAnimationFrame(tick)
    }
    raf = window.requestAnimationFrame(tick)

    const webApp = window.Telegram?.WebApp
    const gyroscope = webApp?.Gyroscope as
      | { start?: (params?: { refresh_rate?: number }) => void; stop?: () => void }
      | undefined

    const onGyro = (...args: unknown[]) => {
      const data = readGyro(args)
      usingGyro = true
      applyTarget((data.x ?? 0) * 10, (data.y ?? 0) * 10)
    }

    const onGyroFailed = () => {
      usingGyro = false
    }

    if (gyroscope?.start != null && webApp != null) {
      try {
        webApp.onEvent('gyroscopeChanged', onGyro)
        webApp.onEvent('gyroscopeFailed', onGyroFailed)
        gyroscope.start({ refresh_rate: 60 })
      } catch {
        usingGyro = false
      }
    }

    const onOrientation = (event: DeviceOrientationEvent) => {
      if (usingGyro) return
      applyTarget(((event.gamma ?? 0) / 35) * MAX_SHIFT_PX, ((event.beta ?? 0) / 50) * MAX_SHIFT_PX)
    }

    const onPointer = (event: PointerEvent) => {
      if (usingGyro) return
      const x = (event.clientX / window.innerWidth - 0.5) * MAX_SHIFT_PX * 1.6
      const y = (event.clientY / window.innerHeight - 0.5) * MAX_SHIFT_PX * 1.4
      applyTarget(x, y)
    }

    window.addEventListener('deviceorientation', onOrientation)
    window.addEventListener('pointermove', onPointer)

    return () => {
      window.cancelAnimationFrame(raf)
      window.removeEventListener('deviceorientation', onOrientation)
      window.removeEventListener('pointermove', onPointer)
      if (webApp != null) {
        webApp.offEvent('gyroscopeChanged', onGyro)
        webApp.offEvent('gyroscopeFailed', onGyroFailed)
      }
      try {
        gyroscope?.stop?.()
      } catch {
        // gyroscope may already be stopped
      }
      root.style.setProperty('--yr-px', '0px')
      root.style.setProperty('--yr-py', '0px')
    }
  }, [enabled, rootRef])
}
