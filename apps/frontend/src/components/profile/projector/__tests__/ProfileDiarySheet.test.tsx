import { AppRoot } from '@telegram-apps/telegram-ui'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ProfileDiarySheet } from '../ProfileDiarySheet'

describe('ProfileDiarySheet', () => {
  afterEach(() => {
    cleanup()
  })

  it('renders without throwing when activity range is empty (pre-heatmap)', () => {
    expect(() =>
      render(
        <AppRoot appearance="dark">
          <ProfileDiarySheet
            open={false}
            onClose={() => undefined}
            activity={[]}
            activityStart=""
            activityEnd=""
          />
        </AppRoot>,
      ),
    ).not.toThrow()
  })

  it('forwards day selection from calendar', () => {
    const onDaySelect = vi.fn()
    render(
      <AppRoot appearance="dark">
        <ProfileDiarySheet
          open
          onClose={() => undefined}
          activity={[{ date: '2025-06-15', count: 2 }]}
          activityStart="2025-06-01"
          activityEnd="2025-06-30"
          onDaySelect={onDaySelect}
        />
      </AppRoot>,
    )

    fireEvent.click(screen.getByRole('button', { name: '2025-06-15' }))
    expect(onDaySelect).toHaveBeenCalledWith('2025-06-15')
  })
})
