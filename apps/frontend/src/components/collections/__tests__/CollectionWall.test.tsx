import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'

import type { CollectionFilmItem } from '../../../api/collectionsTypes'
import { CollectionWall } from '../CollectionWall'

const film = (id: number, rated: boolean | null): CollectionFilmItem => ({
  film_id: id,
  title: `Film ${id}`,
  year: 2020,
  poster_url: null,
  viewer_has_rated: rated,
  viewer_card_id: null,
})

describe('CollectionWall', () => {
  it('renders poster wall links and shows milestone banner when progress crosses threshold', async () => {
    const films = [film(1, true), film(2, false), film(3, false)]

    const { rerender } = render(
      <MemoryRouter>
        <CollectionWall films={films} progressPercent={20} />
      </MemoryRouter>,
    )

    expect(screen.getByRole('list', { name: 'Проявочная коллекции' })).toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(3)
    expect(screen.getByRole('listitem', { name: 'Film 2' })).toHaveAttribute('href', '/films/2')

    rerender(
      <MemoryRouter>
        <CollectionWall films={films} progressPercent={30} />
      </MemoryRouter>,
    )

    await waitFor(() => {
      expect(screen.getByRole('status')).toHaveTextContent('Плёнка проявлена на 25%')
    })
  })
})
