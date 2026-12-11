import { resolveApiUrl } from '../api/client'
import type { YearRecapSlide, YearRecapSoundtrack } from '../api/yearRecapTypes'

/** Local loops for `npm run dev` when RustFS is not configured. */
const DEV_LOOPS: Record<number, string> = {
  738499: '/audio/year-recap/personal/loops/the-grinch_mean-one.mp3',
  408876: '/audio/year-recap/personal/loops/the-hobbit_misty-mountains.mp3',
  332: '/audio/year-recap/personal/loops/seven-samurai_theme.mp3',
  229861: '/audio/year-recap/personal/loops/star-wars_main-title.mp3',
  358: '/audio/year-recap/personal/loops/taxi-driver_main-title.mp3',
  42571: '/audio/year-recap/personal/loops/come-and-see_valkyries.mp3',
  591929: '/audio/year-recap/personal/loops/gravity-falls_theme.mp3',
  6648249: '/audio/year-recap/personal/loops/chamgyoyuk_burning-petals.mp3',
  280172: '/audio/year-recap/personal/loops/how-to-train-your-dragon_this-is-berk.mp3',
  512883: '/audio/year-recap/personal/loops/how-to-train-your-dragon_test-drive.mp3',
  256124: '/audio/year-recap/personal/loops/smeshariki_marafonec.mp3',
  780392: '/audio/year-recap/personal/loops/the-conjuring-2_theme.mp3',
  5398176: '/audio/year-recap/personal/loops/amazing-digital-circus_theme.mp3',
  12010687: '/audio/year-recap/personal/loops/amazing-digital-circus_theme.mp3',
}

/** Licensed film loops — not bundled archetype ambience (`/audio/year-recap/{mood}.mp3`). */
export function isPersonalFilmSoundtrackUrl(url: string): boolean {
  if (url.includes('/audio/year-recap/personal/')) return true
  if (url.includes('year_recap_music/v1/')) return true
  return /\/year-recap\/music\/\d+\.mp3/.test(url)
}

export function soundtrackFromSlideData(slide: YearRecapSlide | undefined): YearRecapSoundtrack | null {
  const raw = slide?.data.soundtrack
  if (raw == null || typeof raw !== 'object') return null
  const record = raw as Record<string, unknown>
  if (typeof record.url !== 'string' || typeof record.title !== 'string') return null
  if (!isPersonalFilmSoundtrackUrl(record.url)) return null
  return {
    id: typeof record.kinopoisk_id === 'number' ? String(record.kinopoisk_id) : 'film',
    url: record.url,
    title: record.title,
    mood: 'personal',
  }
}

/** Primary loop for the deck — usually the cover slide's film OST. */
export function personalDeckSoundtrack(slides: YearRecapSlide[]): YearRecapSoundtrack | null {
  const cover = slides.find((item) => item.kind === 'cover')
  const fromCover = soundtrackFromSlideData(cover)
  if (fromCover != null) return fromCover
  for (const item of slides) {
    const track = soundtrackFromSlideData(item)
    if (track != null) return track
  }
  return null
}

/** Per-slide film loop, else the deck personal loop (deck playback uses cover only). */
export function slideSoundtrack(
  slide: YearRecapSlide | undefined,
  deckPersonal: YearRecapSoundtrack | null,
): YearRecapSoundtrack | null {
  return soundtrackFromSlideData(slide) ?? deckPersonal
}

/** Normalize for comparing `<audio>.src` with our resolved paths. */
export function normalizeYearRecapAudioSrc(src: string): string {
  try {
    return new URL(src, window.location.origin).href
  } catch {
    return src
  }
}

const prefetchedUrls = new Set<string>()

/** Hint the browser to fetch the loop while the recap payload loads. */
export function prefetchYearRecapSoundtrack(soundtrack: YearRecapSoundtrack | null): void {
  if (soundtrack == null || typeof document === 'undefined') return
  const resolved = resolveYearRecapAudioUrl(soundtrack.url)
  if (prefetchedUrls.has(resolved)) return
  prefetchedUrls.add(resolved)

  const link = document.createElement('link')
  link.rel = 'preload'
  link.as = 'audio'
  link.href = resolved
  link.setAttribute('data-year-recap-audio', '1')
  document.head.appendChild(link)

  const warm = new Audio()
  warm.preload = 'auto'
  warm.src = resolved
  warm.load()
}

export function resolveYearRecapAudioUrl(url: string): string {
  if (import.meta.env.DEV) {
    const match = /\/year-recap\/music\/(\d+)\.mp3/.exec(url)
    if (match != null) {
      const local = DEV_LOOPS[Number(match[1])]
      if (local != null) return local
    }
  }
  if (url.startsWith('http://') || url.startsWith('https://')) return url
  // Archetype theme loops ship with the frontend (`public/audio/year-recap/*.mp3`).
  if (url.startsWith('/audio/')) return url
  return resolveApiUrl(url)
}