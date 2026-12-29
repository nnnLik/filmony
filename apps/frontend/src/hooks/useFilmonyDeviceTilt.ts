import { useEffect, useRef, type RefObject } from 'react'

const MAX_TILT_DEG = 8
const TILT_LERP = 0.14

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function orientationPermissionRequest(): (() => Promise<string>) | null {
  if (typeof window === 'undefined') {
    return null
  }
  const ctor: unknown = window.DeviceOrientationEvent
  if (typeof ctor !== 'function') {
    return null
  }
  if (!('requestPermission' in ctor)) {
    return null
  }
  const requestPermission = ctor.requestPermission
  if (typeof requestPermission !== 'function') {
    return null
  }
  return () => {
    const result: unknown = requestPermission.call(ctor)
    if (result instanceof Promise) {
      return result.then((value: unknown) => (typeof value === 'string' ? value : 'denied'))
    }
    return Promise.resolve('denied')
  }
}

export type UseFilmonyDeviceTiltResult<T extends HTMLElement> = {
  tiltRef: RefObject<T | null>
  onTiltPointerDown: () => void
}

/** Pointer parallax + optional gyro tilt on a single element (transform only). */
export function useFilmonyDeviceTilt<T extends HTMLElement = HTMLDivElement>(): UseFilmonyDeviceTiltResult<T> {
  const tiltRef = useRef<T | null>(null)
  const targetX = useRef(0)
  const targetY = useRef(0)
  const currentX = useRef(0)
  const currentY = useRef(0)
  const usingGyro = useRef(false)
  const originBeta = useRef<number | null>(null)
  const originGamma = useRef<number | null>(null)
  const permissionAsked = useRef(false)
  const orientationBound = useRef(false)
  const bindOrientationRef = useRef<(() => void) | null>(null)

  useEffect(() => {
    const node = tiltRef.current
    if (node == null) {
      return
    }

    const resetTransform = () => {
      node.style.transform = ''
    }

    if (prefersReducedMotion()) {
      resetTransform()
      return
    }

    let raf = 0
    const tick = () => {
      currentX.current += (targetX.current - currentX.current) * TILT_LERP
      currentY.current += (targetY.current - currentY.current) * TILT_LERP
      node.style.transform = `rotateX(${currentY.current.toFixed(2)}deg) rotateY(${currentX.current.toFixed(2)}deg)`
      raf = window.requestAnimationFrame(tick)
    }
    raf = window.requestAnimationFrame(tick)

    const onOrientation = (event: DeviceOrientationEvent) => {
      const beta = event.beta
      const gamma = event.gamma
      if (beta == null && gamma == null) {
        return
      }
      usingGyro.current = true
      if (originBeta.current == null) {
        originBeta.current = beta ?? 0
      }
      if (originGamma.current == null) {
        originGamma.current = gamma ?? 0
      }
      const deltaGamma = (gamma ?? 0) - (originGamma.current ?? 0)
      const deltaBeta = (beta ?? 0) - (originBeta.current ?? 0)
      targetX.current = clamp((deltaGamma / 35) * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
      targetY.current = clamp((deltaBeta / 35) * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
    }

    const bindOrientation = () => {
      if (orientationBound.current) {
        return
      }
      orientationBound.current = true
      window.addEventListener('deviceorientation', onOrientation)
    }
    bindOrientationRef.current = bindOrientation

    if (orientationPermissionRequest() == null) {
      bindOrientation()
    }

    const onPointerMove = (event: PointerEvent) => {
      if (usingGyro.current) {
        return
      }
      const rect = node.getBoundingClientRect()
      if (rect.width <= 0 || rect.height <= 0) {
        return
      }
      const nx = (event.clientX - rect.left) / rect.width - 0.5
      const ny = (event.clientY - rect.top) / rect.height - 0.5
      targetX.current = clamp(nx * 2 * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
      targetY.current = clamp(-ny * 2 * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
    }

    const onPointerLeave = () => {
      if (usingGyro.current) {
        return
      }
      targetX.current = 0
      targetY.current = 0
    }

    node.addEventListener('pointermove', onPointerMove)
    node.addEventListener('pointerleave', onPointerLeave)

    return () => {
      window.cancelAnimationFrame(raf)
      if (orientationBound.current) {
        window.removeEventListener('deviceorientation', onOrientation)
        orientationBound.current = false
      }
      bindOrientationRef.current = null
      node.removeEventListener('pointermove', onPointerMove)
      node.removeEventListener('pointerleave', onPointerLeave)
      resetTransform()
    }
  }, [])

  const onTiltPointerDown = () => {
    if (permissionAsked.current || prefersReducedMotion()) {
      return
    }
    const requestPermission = orientationPermissionRequest()
    if (requestPermission == null) {
      return
    }
    permissionAsked.current = true
    void requestPermission().then((state) => {
      if (state === 'granted') {
        bindOrientationRef.current?.()
      }
    })
  }

  return { tiltRef, onTiltPointerDown }
}
