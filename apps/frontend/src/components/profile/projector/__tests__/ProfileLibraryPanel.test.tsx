import { AppRoot } from '@telegram-apps/telegram-ui'
import { cleanup, render, screen } from '@testing-library/react'
import { createRef } from 'react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { MovieCard } from '../../../../api/profileTypes'
import { ProfileLibraryPanel } from '../ProfileLibraryPanel'

vi.mock('../../../ui/PosterImage', () => ({
  PosterImage: () => <div data-testid="poster" />,
}))

function movieCard(overrides: Partial<MovieCard> & { id: number; display_title: string }): MovieCard {
  const { id, display_title, ...rest } = overrides
  return {
    id,
    film_id: id,
    film_kinopoisk_id: id,
    film_genres: [],
    film_title: display_title,
    film_year: 2020,
    film_poster_url: null,
    provider: 'kinopoisk',
    external_id: String(id),
    display_title,
    rating: 8,
    company: 'alone',
    mood_before: 'relax',
    mood_after: 'enjoyed',
    custom_tags: [],
    is_favorite: false,
    year_recap_pinned: false,
    ...rest,
  }
}

function renderPanel(items: MovieCard[]) {
  const loadMoreRef = createRef<HTMLDivElement>()
  return render(
    <AppRoot appearance="dark">
      <MemoryRouter>
        <ProfileLibraryPanel
          profileUserId="user-1"
          viewerUserId="user-1"
          cards={{ items, next_cursor: null }}
          loading={false}
          error={null}
          canLoadMore={false}
          isFetchingNextPage={false}
          loadMoreRef={loadMoreRef}
          onCardOpen={vi.fn()}
        />
      </MemoryRouter>
    </AppRoot>,
  )
}

describe('ProfileLibraryPanel', () => {
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it('renders year recap grid card with split digits and recap link, without rating 0', () => {
    const { container } = renderPanel([
      movieCard({
        id: 9001,
        display_title: 'Итоги года',
        year_recap_year: 2026,
        rating: 0,
      }),
    ])

    const link = screen.getByRole('link', { name: 'Открыть итоги года 2026' })
    expect(link).toHaveAttribute('href', '/me/year/2026')
    expect(screen.getByText('20')).toBeInTheDocument()
    expect(screen.getByText('26')).toBeInTheDocument()
    expect(container.querySelector('.profile-library-panel__rating')).toBeNull()
  })

  it('renders a normal film as a button with the film title as aria-label', () => {
    renderPanel([movieCard({ id: 1, display_title: 'Inception' })])

    expect(screen.getByRole('button', { name: 'Inception' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: /итоги года/ })).not.toBeInTheDocument()
  })
})
