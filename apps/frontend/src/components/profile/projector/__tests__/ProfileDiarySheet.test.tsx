import { AppRoot } from '@telegram-apps/telegram-ui'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ProfileDiarySheet } from '../ProfileDiarySheet'

vi.mock('../../ProfileActivityHeatmap', () => ({
  ProfileActivityHeatmap: ({
    onDaySelect,
  }: {
    onDaySelect?: (isoDate: string) => void
  }) => (
    <button type="button" onClick={() => onDaySelect?.('2025-06-15')}>
      pick-day
    </button>
  ),
}))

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

  it('forwards day selection from heatmap', () => {
    const onDaySelect = vi.fn()
    render(
      <AppRoot appearance="dark">
        <ProfileDiarySheet
          open
          onClose={() => undefined}
          activity={[]}
          activityStart="2025-01-01"
          activityEnd="2025-12-31"
          onDaySelect={onDaySelect}
        />
      </AppRoot>,
    )

    fireEvent.click(screen.getByRole('button', { name: 'pick-day' }))
    expect(onDaySelect).toHaveBeenCalledWith('2025-06-15')
  })
})
