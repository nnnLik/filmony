import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'

import type { CollectionSummary } from '../../api/collectionsTypes'
import { CollectionListItem } from './CollectionListItem'

const baseCollection: CollectionSummary = {
  slug: 'top-500',
  kind: 'evergreen',
  title: 'Top 500',
  description: null,
  season_year: null,
  film_count: 500,
  content_updated_at: '2026-01-01T00:00:00Z',
  cover_url: null,
  viewer_progress: { rated_count: 10, total_count: 500, completed_at: null },
  next_films_preview: [
    {
      film_id: 42,
      title: 'Next Film',
      year: 2020,
      poster_url: null,
    },
  ],
}

describe('CollectionListItem', () => {
  it('shows remaining count, single percent accent, and next CTA', () => {
    render(
      <MemoryRouter>
        <ul>
          <CollectionListItem collection={baseCollection} />
        </ul>
      </MemoryRouter>,
    )

    expect(screen.getByText(/Осталось 490 фильмов/)).toBeInTheDocument()
    expect(screen.getByText(/10\s*\/\s*500/)).toBeInTheDocument()
    expect(screen.getByText('2%')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Следующий в списке' })).toHaveAttribute('href', '/films/42')
  })
})
