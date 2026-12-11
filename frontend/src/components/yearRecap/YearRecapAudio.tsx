import { useEffect, useRef } from 'react'
import { Music } from 'lucide-react'

import type { YearRecapSoundtrack } from '../../api/yearRecapTypes'
import {
  normalizeYearRecapAudioSrc,
  resolveYearRecapAudioUrl,
} from '../../lib/yearRecapMusic'

type YearRecapAudioProps = {
  /** Film OST only; when missing, playback stays off (no archetype ambience). */
  soundtrack: YearRecapSoundtrack | null
  /** Starts after the first user gesture so autoplay is allowed. */
  armed: boolean
}

const TARGET_VOLUME = 0.5
const FADE_MS = 1000
const FIRST_FADE_MS = 380
/** Loops are mastered with a short lead-in; skip it on cold start. */
const LOOP_LEAD_TRIM_SEC = 1.15

function waitForCanPlay(audio: HTMLAudioElement): Promise<void> {
  if (audio.readyState >= HTMLMediaElement.HAVE_FUTURE_DATA) {
    return Promise.resolve()
  }
  return new Promise((resolve, reject) => {
    const onReady = () => {
      cleanup()
      resolve()
    }
    const onError = () => {
      cleanup()
      reject(new Error('audio load failed'))
    }
    const cleanup = () => {
      audio.removeEventListener('canplay', onReady)
      audio.removeEventListener('error', onError)
    }
    audio.addEventListener('canplay', onReady, { once: true })
    audio.addEventListener('error', onError, { once: true })
    audio.load()
  })
}

export function YearRecapAudio({ soundtrack, armed }: YearRecapAudioProps) {
  const primaryRef = useRef<HTMLAudioElement | null>(null)
  const secondaryRef = useRef<HTMLAudioElement | null>(null)
  const activeRef = useRef<'primary' | 'secondary'>('primary')
  const fadeGeneration = useRef(0)
  const resolvedUrl =
    soundtrack != null ? resolveYearRecapAudioUrl(soundtrack.url) : null

  useEffect(() => {
    const primary = primaryRef.current
    if (primary == null || resolvedUrl == null) return
    if (normalizeYearRecapAudioSrc(primary.src) === normalizeYearRecapAudioSrc(resolvedUrl)) return
    primary.src = resolvedUrl
    primary.loop = true
    primary.load()
  }, [resolvedUrl])

  useEffect(() => {
    const primary = primaryRef.current
    const secondary = secondaryRef.current
    if (primary == null || secondary == null || !armed || resolvedUrl == null) {
      if (primary != null && secondary != null) {
        primary.pause()
        secondary.pause()
        primary.volume = 0
        secondary.volume = 0
      }
      return
    }

    const current = activeRef.current === 'primary' ? primary : secondary
    const incoming = activeRef.current === 'primary' ? secondary : primary

    if (
      normalizeYearRecapAudioSrc(current.src) === normalizeYearRecapAudioSrc(resolvedUrl) &&
      !current.paused &&
      current.volume > 0.05
    ) {
      return
    }

    const generation = ++fadeGeneration.current
    let frame = 0
    let cancelled = false

    const run = async () => {
      if (normalizeYearRecapAudioSrc(incoming.src) !== normalizeYearRecapAudioSrc(resolvedUrl)) {
        incoming.src = resolvedUrl
        incoming.loop = true
      }
      incoming.volume = 0

      try {
        await waitForCanPlay(incoming)
      } catch {
        return
      }
      if (cancelled || generation !== fadeGeneration.current) return

      const coldStart = current.paused || current.volume <= 0.05
      if (coldStart && incoming.currentTime < LOOP_LEAD_TRIM_SEC) {
        incoming.currentTime = LOOP_LEAD_TRIM_SEC
      }

      try {
        await incoming.play()
      } catch {
        return
      }
      if (cancelled || generation !== fadeGeneration.current) return

      if (coldStart) {
        current.pause()
        incoming.volume = 0
        const started = performance.now()
        const fadeIn = () => {
          if (cancelled || generation !== fadeGeneration.current) return
          const t = Math.min(1, (performance.now() - started) / FIRST_FADE_MS)
          const curve = t * t * (3 - 2 * t)
          incoming.volume = TARGET_VOLUME * curve
          if (t < 1) {
            window.requestAnimationFrame(fadeIn)
            return
          }
          activeRef.current = activeRef.current === 'primary' ? 'secondary' : 'primary'
        }
        window.requestAnimationFrame(fadeIn)
        return
      }

      const started = performance.now()
      const fadeDuration = FADE_MS
      const fade = () => {
        if (cancelled || generation !== fadeGeneration.current) return
        const t = Math.min(1, (performance.now() - started) / fadeDuration)
        const curve = t * t * (3 - 2 * t)
        incoming.volume = TARGET_VOLUME * curve
        current.volume = TARGET_VOLUME * (1 - curve)
        if (t < 1) {
          frame = window.requestAnimationFrame(fade)
          return
        }
        current.pause()
        current.volume = 0
        activeRef.current = activeRef.current === 'primary' ? 'secondary' : 'primary'
      }
      frame = window.requestAnimationFrame(fade)
    }

    void run()

    return () => {
      cancelled = true
      window.cancelAnimationFrame(frame)
    }
  }, [armed, resolvedUrl, soundtrack])

  useEffect(() => {
    const onVisibility = () => {
      const nodes = [primaryRef.current, secondaryRef.current]
      for (const audio of nodes) {
        if (audio == null) continue
        if (document.hidden) audio.pause()
        else if (armed && audio.volume > 0.05) void audio.play().catch(() => undefined)
      }
    }
    document.addEventListener('visibilitychange', onVisibility)
    return () => document.removeEventListener('visibilitychange', onVisibility)
  }, [armed])

  return (
    <>
      <audio ref={primaryRef} preload="auto" playsInline />
      <audio ref={secondaryRef} preload="auto" playsInline />
      <span
        className={`flex min-h-10 min-w-10 items-center justify-center text-(--yr-accent) ${
          soundtrack != null && armed ? 'yr-music-pulse rounded-full' : 'opacity-50'
        }`}
        aria-label={
          soundtrack == null
            ? 'Для ваших фильмов пока нет OST в каталоге'
            : armed
              ? 'Музыка из вашего фильма'
              : 'Музыка включится после первого касания'
        }
      >
        <Music className="size-4" aria-hidden />
      </span>
    </>
  )
}