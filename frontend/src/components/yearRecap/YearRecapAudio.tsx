import { useEffect, useRef } from 'react'
import { Music } from 'lucide-react'

import type { YearRecapSoundtrack } from '../../api/yearRecapTypes'
import { resolveApiUrl } from '../../api/client'

type YearRecapAudioProps = {
  soundtrack: YearRecapSoundtrack
  /** Starts after the first user gesture so autoplay is allowed. */
  armed: boolean
}

export function YearRecapAudio({ soundtrack, armed }: YearRecapAudioProps) {
  const audioRef = useRef<HTMLAudioElement | null>(null)

  useEffect(() => {
    const audio = audioRef.current
    if (audio == null || !armed) return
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
        // Autoplay can still be blocked; the deck stays silent.
      })
  }, [armed, soundtrack.url])

  useEffect(() => {
    const audio = audioRef.current
    if (audio == null) return
    const onVisibility = () => {
      if (document.hidden) {
        audio.pause()
      } else if (armed) {
        void audio.play().catch(() => undefined)
      }
    }
    document.addEventListener('visibilitychange', onVisibility)
    return () => document.removeEventListener('visibilitychange', onVisibility)
  }, [armed])

  return (
    <>
      <audio ref={audioRef} src={resolveApiUrl(soundtrack.url)} loop preload="none" />
      <span
        className={`flex min-h-10 min-w-10 items-center justify-center text-(--yr-accent) ${armed ? 'yr-music-pulse rounded-full' : 'opacity-50'}`}
        aria-label={armed ? 'Музыка включена' : 'Музыка включится после первого касания'}
      >
        <Music className="size-4" aria-hidden />
      </span>
    </>
  )
}
