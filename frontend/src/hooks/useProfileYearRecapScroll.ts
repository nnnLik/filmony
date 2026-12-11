import { useEffect, useState } from 'react'
import { useLocation, useNavigate } from 'react-router'

import { PROFILE_YEAR_RECAP_CARD_ID } from '../lib/yearRecapSeason'
import { smoothScrollToElement } from '../lib/profileSmoothScroll'

type ProfileYearRecapScrollOptions = {
  onBeforeScroll?: () => void
}

type LocationState = {
  yearRecapHighlight?: boolean
}

export function useProfileYearRecapScroll({ onBeforeScroll }: ProfileYearRecapScrollOptions = {}) {
  const location = useLocation()
  const navigate = useNavigate()
  const [highlightCard, setHighlightCard] = useState(false)

  useEffect(() => {
    const wantsHash = location.hash === `#${PROFILE_YEAR_RECAP_CARD_ID}`
    const state = location.state as LocationState | null
    const wantsHighlight = state?.yearRecapHighlight === true
    if (!wantsHash && !wantsHighlight) return

    onBeforeScroll?.()
    queueMicrotask(() => {
      setHighlightCard(wantsHighlight)
    })

    const timer = window.setTimeout(() => {
      const el = document.getElementById(PROFILE_YEAR_RECAP_CARD_ID)
      if (el != null) smoothScrollToElement(el)
    }, 280)

    const clearTimer = window.setTimeout(() => {
      void navigate(location.pathname + location.search, { replace: true, state: null })
    }, 1800)

    return () => {
      window.clearTimeout(timer)
      window.clearTimeout(clearTimer)
    }
  }, [location.hash, location.pathname, location.search, location.state, navigate, onBeforeScroll])

  useEffect(() => {
    if (!highlightCard) return
    const end = window.setTimeout(() => setHighlightCard(false), 3200)
    return () => window.clearTimeout(end)
  }, [highlightCard])

  return { highlightCard }
}