import { AppRoot } from '@telegram-apps/telegram-ui'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { CollectionFilmItem, CollectionSummary } from '../../../api/collectionsTypes'
import { CollectionTonightCard } from '../CollectionTonightCard'

const collection: CollectionSummary = {
  slug: 'noir-week',
  kind: 'evergreen',
  title: 'Нуар',
  description: null,
  season_year: null,
  film_count: 2,
  content_updated_at: '2026-01-01T00:00:00Z',
  cover_url: null,
  viewer_progress: { rated_count: 1, total_count: 2, completed_at: null },
}

const films: CollectionFilmItem[] = [
  {
    film_id: 1,
    title: 'Done',
    year: 2020,
    poster_url: null,
    viewer_has_rated: true,
    viewer_card_id: 10,
  },
  {
    film_id: 2,
    title: 'Tonight',
    year: 2021,
    poster_url: null,
    viewer_has_rated: false,
    viewer_card_id: null,
  },
]

describe('CollectionTonightCard', () => {
  afterEach(() => {
    cleanup()
  })
  it('shows session tonight with rate and ticket actions', () => {
    const onOpenTicket = vi.fn()
    render(
      <AppRoot appearance="dark">
        <MemoryRouter>
          <CollectionTonightCard collection={collection} films={films} onOpenTicket={onOpenTicket} />
        </MemoryRouter>
      </AppRoot>,
    )

    expect(screen.getByRole('heading', { name: 'Сеанс сегодня' })).toBeInTheDocument()
    expect(screen.getAllByText('Tonight').length).toBeGreaterThan(0)
    expect(screen.getByRole('button', { name: 'Оценить' })).toBeInTheDocument()
  })

  it('shows developed state when all films are rated', () => {
    const onOpenTicket = vi.fn()
    const allRated = films.map((f) => ({ ...f, viewer_has_rated: true as const }))

    render(
      <AppRoot appearance="dark">
        <MemoryRouter>
          <CollectionTonightCard collection={collection} films={allRated} onOpenTicket={onOpenTicket} />
        </MemoryRouter>
      </AppRoot>,
    )

    expect(screen.getByRole('heading', { name: 'Плёнка проявлена' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Оценить' })).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Билет' }))
    expect(onOpenTicket).toHaveBeenCalled()
  })
})
