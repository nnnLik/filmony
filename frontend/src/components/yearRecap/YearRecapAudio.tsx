import { useEffect, useRef } from 'react'

import type { YearRecapSoundtrack } from '../../api/yearRecapTypes'
import { resolveApiUrl } from '../../api/client'

type YearRecapAudioProps = {
  soundtrack: YearRecapSoundtrack
  enabled: boolean
  onToggle: () => void
}

const SOUND_PREFERENCE_KEY = 'year_recap_sound'

export function YearRecapAudio({ soundtrack, enabled, onToggle }: YearRecapAudioProps) {
  const audioRef = useRef<HTMLAudioElement | null>(null)

  useEffect(() => {
    const audio = audioRef.current
    if (audio == null) return
    if (enabled) {
      audio.volume = 0
      void audio
        .play()
        .then(() => {
          const fade = window.setInterval(() => {
            if (audio.volume < 0.55) {
              audio.volume = Math.min(0.55, audio.volume + 0.05)
            } else {
              window.clearInterval(fade)
            }
          }, 40)
        })
        .catch(() => {
          // Autoplay can be blocked; stay silent without surfacing an error.
        })
    } else {
      audio.pause()
    }
  }, [enabled])

  useEffect(() => {
    const audio = audioRef.current
    if (audio == null) return
    const onVisibility = () => {
      if (document.hidden) {
        audio.pause()
      } else if (enabled) {
        void audio.play().catch(() => undefined)
      }
    }
    document.addEventListener('visibilitychange', onVisibility)
    return () => document.removeEventListener('visibilitychange', onVisibility)
  }, [enabled])

  useEffect(() => {
    try {
      localStorage.setItem(SOUND_PREFERENCE_KEY, enabled ? '1' : '0')
    } catch {
      // storage may be unavailable
    }
  }, [enabled])

  return (
    <>
      <audio ref={audioRef} src={resolveApiUrl(soundtrack.url)} loop preload="none" />
      <button
        type="button"
        className="flex min-h-10 min-w-10 items-center justify-center rounded-xl text-sm text-(--filmony-muted)"
        aria-label={enabled ? 'Выключить музыку' : 'Включить музыку'}
        aria-pressed={enabled}
        onClick={onToggle}
      >
        {enabled ? '🔊' : '🔈'}
      </button>
    </>
  )
}
