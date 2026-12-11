import { useCallback } from 'react'
import { useNavigate, useParams } from 'react-router'

import { useMyYearRecapQuery } from '../hooks/useYearRecapQueries'
import { useAuthStatus } from '../auth/useAuthStatus'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { YearRecapPageShell } from '../components/yearRecap/YearRecapPageShell'
import { coverMosaicFromPayload } from '../lib/yearRecapCoverMosaic'
import { YearRecapDeck } from '../components/yearRecap/YearRecapDeck'
import { useYearRecapAudioWarmup } from '../hooks/useYearRecapAudioWarmup'

function parseYear(raw: string | undefined): number | 'latest' {
  if (raw == null || raw === 'latest') return 'latest'
  const parsed = Number.parseInt(raw, 10)
  return Number.isInteger(parsed) && parsed >= 2000 && parsed <= 2100 ? parsed : 'latest'
}

export function YearRecapPage() {
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const params = useParams()
  const year = parseYear(params.year)

  const recapQuery = useMyYearRecapQuery(year)
  useYearRecapAudioWarmup({ kind: 'me', year }, recapQuery.data)

  const handleShare = useCallback(() => {
    const data = recapQuery.data
    if (data == null) return
    const url = `${window.location.origin}/u/${encodeURIComponent(data.payload.user_id)}/year/${data.year}`
    if (typeof navigator.share === 'function') {
      void navigator.share({
        title: `Итоги ${data.year} в Filmony`,
        text: `Мой архетип — ${data.payload.archetype.title}`,
        url,
      })
      return
    }
    void navigator.clipboard?.writeText(url)
  }, [recapQuery.data])

  const handleExit = useCallback(() => {
    void navigate(
      { pathname: '/profile', hash: '#profile-year-recap-card' },
      { replace: true },
    )
  }, [navigate])

  if (auth.kind === 'loading') {
    return <PageLoadingState authPending />
  }

  if (auth.kind === 'error') {
    return (
      <PageErrorState
        message={auth.message}
        backLabel="На главную"
        backHref="/"
      />
    )
  }

  if (recapQuery.isLoading) {
    return <PageLoadingState message="Собираем итоги…" />
  }

  if (recapQuery.error != null || recapQuery.data == null) {
    return (
      <PageErrorState
        message="Итоги года пока недоступны"
        backLabel="В профиль"
        backHref="/profile"
      />
    )
  }

  const { payload } = recapQuery.data

  return (
    <YearRecapPageShell theme={payload.theme} deckPosters={coverMosaicFromPayload(payload.slides)}>
      <YearRecapDeck
        payload={payload}
        deckYear={recapQuery.data.year}
        progressUserKey="me"
        onShare={handleShare}
        onExit={handleExit}
      />
    </YearRecapPageShell>
  )
}
