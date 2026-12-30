import { useState } from 'react'
import { useNavigate } from 'react-router'

import type { MonthlyRecap } from '../../../api/profileTypes'
import { copy } from '../../../lib/copy/ru'
import { monthlyRecapMonthLabel } from '../../../lib/monthlyRecapSlides'

import './ProfileMonthlyRecapTicket.css'

export type ProfileMonthlyRecapTicketProps = {
  recap: MonthlyRecap | null | undefined
  loading?: boolean
  className?: string
}

function recapPath(recap: MonthlyRecap): string {
  return `/me/recap/${recap.year}/${recap.month}`
}

function monthLabel(recap: MonthlyRecap): string {
  return recap.month_label ?? monthlyRecapMonthLabel(recap.month)
}

export function ProfileMonthlyRecapTicket({
  recap,
  loading = false,
  className = '',
}: ProfileMonthlyRecapTicketProps) {
  const navigate = useNavigate()
  const [tearing, setTearing] = useState(false)

  if (loading) {
    return (
      <p className={`profile-monthly-recap-ticket__loading ${className}`.trim()}>
        {copy.profile.projector.monthlyRecapLoading}
      </p>
    )
  }

  if (recap == null) {
    return null
  }

  const label = monthLabel(recap)

  return (
    <button
      type="button"
      className={`profile-monthly-recap-ticket${tearing ? ' profile-monthly-recap-ticket--tearing' : ''} ${className}`.trim()}
      aria-label={copy.profile.projector.monthlyRecapAria(label, recap.year)}
      onClick={() => {
        if (tearing) return
        setTearing(true)
        window.setTimeout(() => {
          void navigate(recapPath(recap))
        }, 280)
      }}
    >
      <div className="profile-monthly-recap-ticket__main">
        <p className="profile-monthly-recap-ticket__kicker">{copy.profile.projector.monthlyRecapTitle}</p>
        <p className="profile-monthly-recap-ticket__month">{label}</p>
        {recap.total_rated > 0 ? (
          <p className="profile-monthly-recap-ticket__meta">
            {copy.profile.projector.monthlyRecapRated(recap.total_rated)}
          </p>
        ) : null}
      </div>
      <div className="profile-monthly-recap-ticket__stub" aria-hidden>
        <span className="profile-monthly-recap-ticket__stub-text">{copy.profile.projector.monthlyRecapTear}</span>
      </div>
    </button>
  )
}
