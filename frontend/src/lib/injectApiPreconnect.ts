import { resolveApiUrl } from '../api/client'

/** Adds `<link rel="preconnect">` for the API origin to shave first-request latency. */
export function injectApiPreconnect(): void {
  if (typeof document === 'undefined') {
    return
  }
  const probe = resolveApiUrl('/api/hello')
  let origin: string
  try {
    origin = new URL(probe, window.location.href).origin
  } catch {
    return
  }
  if (origin === window.location.origin) {
    return
  }
  const existing = document.head.querySelector(`link[data-filmony-preconnect="${origin}"]`)
  if (existing != null) {
    return
  }
  const link = document.createElement('link')
  link.rel = 'preconnect'
  link.href = origin
  link.crossOrigin = 'anonymous'
  link.dataset.filmonyPreconnect = origin
  document.head.appendChild(link)
}