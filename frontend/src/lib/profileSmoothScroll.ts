const DEFAULT_DURATION_MS = 1400
const HEADER_OFFSET_PX = 72

export function smoothScrollToElement(
  element: HTMLElement,
  options?: { durationMs?: number; offsetPx?: number },
): void {
  const durationMs = options?.durationMs ?? DEFAULT_DURATION_MS
  const offsetPx = options?.offsetPx ?? HEADER_OFFSET_PX
  const startY = window.scrollY
  const targetY = Math.max(0, element.getBoundingClientRect().top + startY - offsetPx)
  const distance = targetY - startY
  if (Math.abs(distance) < 4) return

  const start = performance.now()
  const easeInOutCubic = (t: number) =>
    t < 0.5 ? 4 * t * t * t : 1 - (-2 * t + 2) ** 3 / 2

  const step = (now: number) => {
    const elapsed = now - start
    const progress = Math.min(1, elapsed / durationMs)
    const eased = easeInOutCubic(progress)
    window.scrollTo(0, startY + distance * eased)
    if (progress < 1) requestAnimationFrame(step)
  }

  requestAnimationFrame(step)
}