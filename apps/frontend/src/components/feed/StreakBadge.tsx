import { Flame } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'

import { getProfileStreak } from '../../api/streaksApi'
import type { ProfileStreakResponse } from '../../api/streaksTypes'
import { copy } from '../../lib/copy/ru'

const profileStreakQueryKey = ['profile', 'streak'] as const

export function StreakBadge() {
  const brokenShownRef = useRef(false)
  const prevCurrentRef = useRef<number | null>(null)
  const [brokenMessage, setBrokenMessage] = useState<string | null>(null)
  const [pulsePlay, setPulsePlay] = useState(false)

  const streakQuery = useQuery<ProfileStreakResponse, Error>({
    queryKey: profileStreakQueryKey,
    queryFn: getProfileStreak,
    staleTime: 5 * 60 * 1000,
  })

  const data = streakQuery.data

  useEffect(() => {
    if (data == null) {
      return
    }
    if (data.broken && !brokenShownRef.current) {
      brokenShownRef.current = true
      setBrokenMessage(copy.rating.streakBroken(data.last_completed))
    }
    if (prevCurrentRef.current != null && data.current > prevCurrentRef.current) {
      setPulsePlay(true)
      const timer = window.setTimeout(() => setPulsePlay(false), 250)
      prevCurrentRef.current = data.current
      return () => window.clearTimeout(timer)
    }
    prevCurrentRef.current = data.current
    return undefined
  }, [data])

  if (streakQuery.isPending || data == null) {
    return null
  }

  const started = data.current > 0
  const muted = !started

  return (
    <div className="flex min-w-0 flex-col items-end gap-(--space-1)">
      <div
        className={`flex items-center gap-(--space-1) ${pulsePlay ? 'motion-rate-pulse motion-rate-pulse--play' : 'motion-rate-pulse'} ${
          muted ? 'text-(--muted) opacity-60' : 'text-(--accent)'
        }`}
        title={started ? undefined : copy.rating.streakStart}
      >
        <Flame className="block size-4" strokeWidth={2} aria-hidden />
        {started ? <span className="text-sm font-semibold tabular-nums">{data.current}</span> : null}
      </div>
      {!started && !data.broken ? (
        <p className="max-w-44 text-right text-[11px] leading-snug text-(--muted)">{copy.rating.streakStart}</p>
      ) : null}
      {brokenMessage != null ? (
        <p className="max-w-56 text-right text-[11px] leading-snug text-(--muted)">{brokenMessage}</p>
      ) : null}
    </div>
  )
}
