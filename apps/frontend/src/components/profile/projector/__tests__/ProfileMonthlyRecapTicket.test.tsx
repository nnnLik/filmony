import { AppRoot } from '@telegram-apps/telegram-ui'
import { act, cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { MonthlyRecap } from '../../../../api/profileTypes'
import { ProfileMonthlyRecapTicket } from '../ProfileMonthlyRecapTicket'

const recap = {
  year: 2026,
  month: 11,
  month_label: 'ноябрь',
  total_rated: 12,
} as MonthlyRecap

describe('ProfileMonthlyRecapTicket', () => {
  afterEach(() => {
    cleanup()
    vi.useRealTimers()
  })

  it('renders yellow ticket copy and tears before navigation', () => {
    vi.useFakeTimers()
    render(
      <AppRoot appearance="dark">
        <MemoryRouter initialEntries={['/profile']}>
          <Routes>
            <Route path="/profile" element={<ProfileMonthlyRecapTicket recap={recap} />} />
            <Route path="/me/recap/:year/:month" element={<div>recap-page</div>} />
          </Routes>
        </MemoryRouter>
      </AppRoot>,
    )

    expect(screen.getByText('ноябрь')).toBeInTheDocument()
    expect(screen.getByText('Оторви')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Открыть итоги за ноябрь 2026' }))
    expect(screen.queryByText('recap-page')).not.toBeInTheDocument()
    act(() => {
      vi.advanceTimersByTime(280)
    })
    expect(screen.getByText('recap-page')).toBeInTheDocument()
  })
})
