import { AppRoot } from '@telegram-apps/telegram-ui'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ProfileRatingSpectrum } from '../ProfileRatingSpectrum'

describe('ProfileRatingSpectrum', () => {
  afterEach(() => {
    cleanup()
  })

  it('shows title and total, toggles a bucket', () => {
    const onBucketChange = vi.fn()
    render(
      <AppRoot appearance="dark">
        <ProfileRatingSpectrum
          counts={[1, 2, 3, 4, 5, 6, 7, 8, 9, 10]}
          selectedBucket=""
          onBucketChange={onBucketChange}
          totalCount={55}
        />
      </AppRoot>,
    )

    expect(screen.getByText('Твои оценки')).toBeInTheDocument()
    expect(screen.getByText('все 55')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Оценка 8, карточек: 8' }))
    expect(onBucketChange).toHaveBeenCalledWith(8)
  })
})
