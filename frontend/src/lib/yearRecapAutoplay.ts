const UNLOCK_AT_KEY = 'year_recap_autoplay_unlock_at'
const UNLOCK_TTL_MS = 45_000

/** Call from pointerdown on «Итоги» entry so playback can start on the recap route. */
export function unlockYearRecapAutoplay(): void {
  try {
    sessionStorage.setItem(UNLOCK_AT_KEY, String(Date.now()))
  } catch {
    // private mode
  }
  const probe = new Audio()
  probe.preload = 'auto'
  probe.volume = 0.0001
  probe.src = '/audio/year-recap/default.mp3'
  void probe.play().then(() => {
    probe.pause()
    probe.currentTime = 0
  }).catch(() => undefined)
}

export function isYearRecapAutoplayUnlocked(): boolean {
  try {
    const raw = sessionStorage.getItem(UNLOCK_AT_KEY)
    if (raw == null) return false
    const at = Number.parseInt(raw, 10)
    if (!Number.isFinite(at)) return false
    return Date.now() - at < UNLOCK_TTL_MS
  } catch {
    return false
  }
}