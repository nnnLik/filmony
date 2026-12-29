import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router'

import {
  getMyLatestMonthlyRecap,
  getMyMonthlyRecap,
  patchMyMonthlyRecapVisibility,
} from '../api/profileApi'
import type { MonthlyRecap } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import { MonthlyRecapDeck } from '../components/monthlyRecap/MonthlyRecapDeck'
import { MonthlyRecapPageShell } from '../components/monthlyRecap/MonthlyRecapPageShell'
import { mosaicPosterUrls } from '../lib/monthlyRecapSlides'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { useMyProfileQuery } from '../hooks/useMyProfileQuery'

function parseRouteMonth(raw: string | undefined): number | null {
  if (raw == null) return null
  const month = Number(raw)
  if (!Number.isInteger(month) || month < 1 || month > 12) return null
  return month
}

function parseRouteYear(raw: string | undefined): number | null {
  if (raw == null) return null
  const year = Number(raw)
  if (!Number.isInteger(year) || year < 2000 || year > 2100) return null
  return year
}

export function MonthlyRecapPage() {
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const params = useParams()
  const year = parseRouteYear(params.year)
  const month = parseRouteMonth(params.month)
  const myProfile = useMyProfileQuery()

  const [recap, setRecap] = useState<MonthlyRecap | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [visibilityBusy, setVisibilityBusy] = useState(false)
  const [isHidden, setIsHidden] = useState(false)

  useEffect(() => {
    if (auth.kind !== 'ready') return
    let cancelled = false
    queueMicrotask(() => {
      setLoading(true)
      setError(null)
    })
    const load =
      year != null && month != null ? getMyMonthlyRecap(year, month) : getMyLatestMonthlyRecap()
    void load
      .then((data) => {
        if (!cancelled) {
          setRecap(data)
          setIsHidden(data.is_hidden === true)
        }
      })
      .catch(() => {
        if (!cancelled) setError('Не удалось загрузить итоги месяца')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [auth.kind, year, month])

  const handleExit = useCallback(() => {
    void navigate(-1)
  }, [navigate])

  const handleVisibilityChange = useCallback(
    async (hidden: boolean) => {
      if (recap == null) return
      setVisibilityBusy(true)
      try {
        await patchMyMonthlyRecapVisibility(recap.year, recap.month, hidden)
        setIsHidden(hidden)
        setRecap((prev) => (prev != null ? { ...prev, is_hidden: hidden } : prev))
      } catch {
        setError('Не удалось обновить видимость')
      } finally {
        setVisibilityBusy(false)
      }
    },
    [recap],
  )

  if (auth.kind === 'loading') {
    return <PageLoadingState authPending className="bg-(--filmony-void)" />
  }

  if (auth.kind === 'error') {
    return (
      <PageErrorState message={auth.message} backLabel="На главную" backHref="/" className="bg-(--filmony-void)" />
    )
  }

  if (loading) {
    return <PageLoadingState message="Собираем итоги…" className="bg-(--filmony-void)" />
  }

  if (error != null) {
    return <PageErrorState message={error} backLabel="Назад" backHref="/profile" className="bg-(--filmony-void)" />
  }

  if (recap == null || recap.total_rated <= 0) {
    return (
      <PageErrorState
        message="В этом месяце не было оценок — загляни в другой период из профиля."
        backLabel="Назад"
        backHref="/profile"
        className="bg-(--filmony-void)"
      />
    )
  }

  const shareUserId = myProfile.data?.id ?? null

  return (
    <MonthlyRecapPageShell month={recap.month} deckPosters={mosaicPosterUrls(recap)}>
      <MonthlyRecapDeck
        recap={recap}
        shareUserId={shareUserId}
        onExit={handleExit}
        isOwner
        isHidden={isHidden}
        visibilityBusy={visibilityBusy}
        onVisibilityChange={(hidden) => void handleVisibilityChange(hidden)}
      />
    </MonthlyRecapPageShell>
  )
}
