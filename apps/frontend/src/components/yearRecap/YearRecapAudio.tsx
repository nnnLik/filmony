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
  /** When false, playback stays idle (no personal OST). */
  armed: boolean
  /** Bump to retry play() after autoplay was blocked. */
  playGeneration?: number
}

const TARGET_VOLUME = 0.5
const FADE_MS = 650
const LOOP_LEAD_TRIM_SEC = 0.35

function waitForCanPlay(audio: HTMLAudioElement): Promise<void> {
  if (audio.readyState >= HTMLMediaElement.HAVE_ENOUGH_DATA) {
    return Promise.resolve()
  }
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
      audio.removeEventListener('canplaythrough', onReady)
      audio.removeEventListener('canplay', onReady)
      audio.removeEventListener('error', onError)
    }
    audio.addEventListener('canplaythrough', onReady, { once: true })
    audio.addEventListener('canplay', onReady, { once: true })
    audio.addEventListener('error', onError, { once: true })
    audio.load()
  })
}

function applySrc(audio: HTMLAudioElement, resolvedUrl: string): void {
  if (normalizeYearRecapAudioSrc(audio.src) === normalizeYearRecapAudioSrc(resolvedUrl)) return
  audio.src = resolvedUrl
  audio.loop = true
  audio.preload = 'auto'
  audio.load()
}

export function YearRecapAudio({ soundtrack, armed, playGeneration = 0 }: YearRecapAudioProps) {
  const primaryRef = useRef<HTMLAudioElement | null>(null)
  const secondaryRef = useRef<HTMLAudioElement | null>(null)
  const activeRef = useRef<'primary' | 'secondary'>('primary')
  const fadeGeneration = useRef(0)
  const resolvedUrl =
    soundtrack != null ? resolveYearRecapAudioUrl(soundtrack.url) : null

  useEffect(() => {
    if (resolvedUrl == null) return
    const primary = primaryRef.current
    const secondary = secondaryRef.current
    if (primary != null) applySrc(primary, resolvedUrl)
    if (secondary != null) applySrc(secondary, resolvedUrl)
  }, [resolvedUrl])

  useEffect(() => {
    const primary = primaryRef.current
    const secondary = secondaryRef.current
    if (primary == null || secondary == null || !armed || resolvedUrl == null) {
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
      applySrc(incoming, resolvedUrl)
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
        incoming.volume = TARGET_VOLUME
        activeRef.current = activeRef.current === 'primary' ? 'secondary' : 'primary'
        return
      }

      const started = performance.now()
      const fade = () => {
        if (cancelled || generation !== fadeGeneration.current) return
        const t = Math.min(1, (performance.now() - started) / FADE_MS)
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
  }, [armed, playGeneration, resolvedUrl, soundtrack])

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
              : 'Музыка включится после открытия'
        }
      >
        <Music className="size-4" aria-hidden />
      </span>
    </>
  )
}