import type { GlobalFeedKind } from '../api/profileTypes'

export const FEED_SCROLL_STORAGE_KEY = 'filmony.feed.scrollRestore'

const LEGACY_LOCAL_KEY = FEED_SCROLL_STORAGE_KEY

export type FeedScrollPayload = {
  kind: GlobalFeedKind
  y: number
}

/** Set on `navigate('/', { state })` when returning from feed detail. */
export type FeedReturnLocationState = {
  restoreFeedScroll?: boolean
  feedRefresh?: boolean
}

const VALID_KINDS = new Set<GlobalFeedKind>(['all', 'not_seen', 'news'])

function clearLegacyLocalSnapshot(): void {
  if (typeof window === 'undefined') {
    return
  }
  try {
    window.localStorage.removeItem(LEGACY_LOCAL_KEY)
  } catch {
    /* private mode */
  }
}

function parsePayload(raw: string | null): FeedScrollPayload | null {
  if (raw == null || raw === '') {
    return null
  }
  try {
    const parsed = JSON.parse(raw) as { kind?: unknown; y?: unknown }
    if (
      typeof parsed.kind === 'string' &&
      VALID_KINDS.has(parsed.kind as GlobalFeedKind) &&
      typeof parsed.y === 'number' &&
      Number.isFinite(parsed.y) &&
      parsed.y >= 0
    ) {
      return { kind: parsed.kind as GlobalFeedKind, y: parsed.y }
    }
  } catch {
    return null
  }
  return null
}

export function saveFeedScrollSnapshot(kind: GlobalFeedKind, y: number): void {
  clearLegacyLocalSnapshot()
  if (typeof window === 'undefined') {
    return
  }
  const payload: FeedScrollPayload = { kind, y: Math.max(0, Math.round(y)) }
  try {
    window.sessionStorage.setItem(FEED_SCROLL_STORAGE_KEY, JSON.stringify(payload))
  } catch {
    /* quota / privacy mode */
  }
}

export function readFeedScrollSnapshot(): FeedScrollPayload | null {
  clearLegacyLocalSnapshot()
  if (typeof window === 'undefined') {
    return null
  }
  try {
    return parsePayload(window.sessionStorage.getItem(FEED_SCROLL_STORAGE_KEY))
  } catch {
    return null
  }
}

export function consumeFeedScrollSnapshot(): FeedScrollPayload | null {
  const payload = readFeedScrollSnapshot()
  clearFeedScrollSnapshot()
  return payload
}

export function clearFeedScrollSnapshot(): void {
  if (typeof window === 'undefined') {
    return
  }
  try {
    window.sessionStorage.removeItem(FEED_SCROLL_STORAGE_KEY)
  } catch {
    /* private mode */
  }
}

export function readFeedScrollY(container: HTMLElement | null): number {
  if (container != null && container.scrollHeight > container.clientHeight + 1) {
    return container.scrollTop
  }
  return window.scrollY || document.documentElement.scrollTop || 0
}

let activeFeedKind: GlobalFeedKind | null = null
let activeScrollContainer: HTMLElement | null = null

/** FeedPage registers the current tab + scroll root while the list is mounted. */
export function setActiveFeedScrollCapture(
  kind: GlobalFeedKind,
  container: HTMLElement | null,
): void {
  activeFeedKind = kind
  activeScrollContainer = container
}

export function clearActiveFeedScrollCapture(): void {
  activeFeedKind = null
  activeScrollContainer = null
}

export function captureFeedScrollForDetailReturn(): void {
  if (activeFeedKind == null) {
    return
  }
  saveFeedScrollSnapshot(activeFeedKind, readFeedScrollY(activeScrollContainer))
}

export function fromFeedNavigationState(): { fromFeed: true } {
  captureFeedScrollForDetailReturn()
  return { fromFeed: true }
}

export async function restoreFeedScrollY(
  container: HTMLElement | null,
  y: number,
  maxFrames = 8,
): Promise<void> {
  const targetY = Math.max(0, y)
  let frame = 0
  await new Promise<void>((resolve) => {
    const tick = () => {
      frame += 1
      const useContainer =
        container != null && container.scrollHeight > container.clientHeight + 1
      const el = useContainer ? container : (document.scrollingElement ?? document.documentElement)
      const maxScroll = Math.max(el.scrollHeight - el.clientHeight, 0)
      el.scrollTop = Math.min(targetY, maxScroll)
      if (frame >= maxFrames || maxScroll >= targetY - 4) {
        resolve()
        return
      }
      requestAnimationFrame(tick)
    }
    requestAnimationFrame(tick)
  })
}
