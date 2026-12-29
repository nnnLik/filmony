import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router'

import { getUserLatestMonthlyRecap, getUserMonthlyRecap } from '../api/profileApi'
import type { MonthlyRecap } from '../api/profileTypes'
import { MonthlyRecapDeck } from '../components/monthlyRecap/MonthlyRecapDeck'
import { MonthlyRecapPageShell } from '../components/monthlyRecap/MonthlyRecapPageShell'
import { mosaicPosterUrls } from '../lib/monthlyRecapSlides'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'

function parseRouteMonth(raw: string | undefined): number | null {
  if (raw == null || raw === 'latest') return null
  const month = Number(raw)
  if (!Number.isInteger(month) || month < 1 || month > 12) return null
  return month
}

function parseRouteYear(raw: string | undefined): number | null {
  if (raw == null || raw === 'latest') return null
  const year = Number(raw)
  if (!Number.isInteger(year) || year < 2000 || year > 2100) return null
  return year
}

export function PublicMonthlyRecapPage() {
  const navigate = useNavigate()
  const params = useParams()
  const userId = useMemo(() => decodeURIComponent(params.userId ?? ''), [params.userId])
  const year = parseRouteYear(params.year)
  const month = parseRouteMonth(params.month)

  const [recap, setRecap] = useState<MonthlyRecap | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (userId === '') return
    let cancelled = false
    queueMicrotask(() => {
      setLoading(true)
      setError(null)
    })
    const load =
      year != null && month != null
        ? getUserMonthlyRecap(userId, year, month)
        : getUserLatestMonthlyRecap(userId)
    void load
      .then((data) => {
        if (!cancelled) setRecap(data)
      })
      .catch(() => {
        if (!cancelled) setError('Итоги месяца недоступны')
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [userId, year, month])

  const handleExit = useCallback(() => {
    void navigate(
      { pathname: `/u/${encodeURIComponent(userId)}` },
      { replace: true },
    )
  }, [navigate, userId])

  if (userId === '') {
    return <PageErrorState message="Не указан пользователь." backLabel="К профилю" backHref="/profile" />
  }

  if (loading) {
    return <PageLoadingState message="Собираем итоги…" />
  }

  if (error != null || recap == null || recap.total_rated <= 0) {
    return (
      <PageErrorState
        message={error ?? 'Итоги месяца недоступны'}
        backLabel="В профиль"
        backHref={`/u/${encodeURIComponent(userId)}`}
      />
    )
  }

  return (
    <MonthlyRecapPageShell month={recap.month} deckPosters={mosaicPosterUrls(recap)}>
      <MonthlyRecapDeck recap={recap} shareUserId={userId} onExit={handleExit} />
    </MonthlyRecapPageShell>
  )
}
