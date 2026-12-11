import { useEffect, useRef } from 'react'
import { Music } from 'lucide-react'

import type { YearRecapSoundtrack } from '../../api/yearRecapTypes'
import {
  normalizeYearRecapAudioSrc,
  resolveYearRecapAudioUrl,
} from '../../lib/yearRecapMusic'

type YearRecapAudioProps = {
  soundtrack: YearRecapSoundtrack
  /** Prefetch the next slide's loop while the current one plays. */
  nextUrl?: string
  /** Starts after the first user gesture so autoplay is allowed. */
  armed: boolean
}

const TARGET_VOLUME = 0.55
const FADE_MS = 300

export function YearRecapAudio({ soundtrack, nextUrl, armed }: YearRecapAudioProps) {
  const primaryRef = useRef<HTMLAudioElement | null>(null)
  const secondaryRef = useRef<HTMLAudioElement | null>(null)
  const activeRef = useRef<'primary' | 'secondary'>('primary')
  const resolvedUrl = resolveYearRecapAudioUrl(soundtrack.url)
  const prefetch =
    nextUrl != null ? resolveYearRecapAudioUrl(nextUrl) : undefined

  useEffect(() => {
    const primary = primaryRef.current
    const secondary = secondaryRef.current
    if (primary == null || secondary == null || !armed) return

    const current = activeRef.current === 'primary' ? primary : secondary
    const incoming = activeRef.current === 'primary' ? secondary : primary
    if (
      normalizeYearRecapAudioSrc(current.src) === normalizeYearRecapAudioSrc(resolvedUrl) &&
      !current.paused
    ) {
      return
    }

    incoming.src = resolvedUrl
    incoming.loop = true
    incoming.volume = 0
    const started = performance.now()
    let frame = 0
    let cancelled = false
    const fade = () => {
      if (cancelled) return
      const t = Math.min(1, (performance.now() - started) / FADE_MS)
      incoming.volume = TARGET_VOLUME * t
      current.volume = TARGET_VOLUME * (1 - t)
      if (t < 1) {
        frame = window.requestAnimationFrame(fade)
        return
      }
      current.pause()
      activeRef.current = activeRef.current === 'primary' ? 'secondary' : 'primary'
    }
    void incoming
      .play()
      .then(() => {
        if (!cancelled) frame = window.requestAnimationFrame(fade)
      })
      .catch(() => {
        // Autoplay can still be blocked; the deck stays silent.
      })
    return () => {
      cancelled = true
      window.cancelAnimationFrame(frame)
    }
  }, [armed, resolvedUrl])

  useEffect(() => {
    const onVisibility = () => {
      const nodes = [primaryRef.current, secondaryRef.current]
      for (const audio of nodes) {
        if (audio == null) continue
        if (document.hidden) audio.pause()
        else if (armed && audio.volume > 0) void audio.play().catch(() => undefined)
      }
    }
    document.addEventListener('visibilitychange', onVisibility)
    return () => document.removeEventListener('visibilitychange', onVisibility)
  }, [armed])

  return (
    <>
      <audio ref={primaryRef} preload="auto" playsInline />
      <audio ref={secondaryRef} preload="none" playsInline />
      {prefetch != null && prefetch !== resolvedUrl ? (
        <audio src={prefetch} preload="auto" playsInline />
      ) : null}
      <span
        className={`flex min-h-10 min-w-10 items-center justify-center text-(--yr-accent) ${armed ? 'yr-music-pulse rounded-full' : 'opacity-50'}`}
        aria-label={armed ? 'Музыка включена' : 'Музыка включится после первого касания'}
      >
        <Music className="size-4" aria-hidden />
      </span>
    </>
  )
}
