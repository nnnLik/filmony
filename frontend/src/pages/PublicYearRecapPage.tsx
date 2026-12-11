import { useCallback } from 'react'
import { useNavigate, useParams } from 'react-router'

import { useUserYearRecapQuery } from '../hooks/useYearRecapQueries'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { YearRecapDeck } from '../components/yearRecap/YearRecapDeck'

function parseYear(raw: string | undefined): number | 'latest' {
  if (raw == null || raw === 'latest') return 'latest'
  const parsed = Number.parseInt(raw, 10)
  return Number.isInteger(parsed) && parsed >= 2000 && parsed <= 2100 ? parsed : 'latest'
}

export function PublicYearRecapPage() {
  const navigate = useNavigate()
  const params = useParams()
  const userId = params.userId ?? ''
  const year = parseYear(params.year)

  const recapQuery = useUserYearRecapQuery(userId, year)

  const handleExit = useCallback(() => {
    void navigate(
      { pathname: `/u/${encodeURIComponent(userId)}`, hash: '#profile-year-recap-card' },
      { replace: true },
    )
  }, [navigate, userId])

  if (recapQuery.isLoading) {
    return <PageLoadingState message="Собираем итоги…" />
  }

  if (recapQuery.error != null || recapQuery.data == null) {
    return (
      <PageErrorState
        message="Итоги года недоступны"
        backLabel="В профиль"
        backHref={`/u/${encodeURIComponent(userId)}`}
      />
    )
  }

  return (
    <div className="min-h-dvh bg-black">
      <div className="mx-auto min-h-dvh w-full max-w-md">
        <YearRecapDeck
          payload={recapQuery.data.payload}
          deckYear={recapQuery.data.year}
          progressUserKey={userId}
          readOnly
          onExit={handleExit}
        />
      </div>
    </div>
  )
}
