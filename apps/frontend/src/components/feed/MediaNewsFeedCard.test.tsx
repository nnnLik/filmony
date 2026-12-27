import { AppRoot } from '@telegram-apps/telegram-ui'
import { render, screen, cleanup } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { MediaNewsInFeed } from '../../api/feedListPageTypes'
import { MediaNewsFeedCard } from './MediaNewsFeedCard'

vi.mock('@tanstack/react-query', () => ({
  useQueryClient: () => ({
    invalidateQueries: vi.fn(),
  }),
}))

vi.mock('../../auth/useAuthStatus', () => ({
  useAuthStatus: () => ({ kind: 'ready' }),
}))

vi.mock('../../hooks/useWatchlistQuickAdd', () => ({
  useWatchlistQuickAdd: () => ({ busy: false, add: vi.fn() }),
}))

vi.mock('../../hooks/useFeedCardAuthorBadges', () => ({
  useFeedCardAuthorBadges: () => ({ streakByUserId: {} }),
}))

vi.mock('../../hooks/useFeedInlineCommentsPanel', () => ({
  useFeedInlineCommentsPanel: () => ({
    panelComments: [],
    setPanelComments: vi.fn(),
    panelLoading: false,
    panelError: null,
    previewCommentsById: {},
  }),
}))

vi.mock('../../hooks/useCommentScrollHighlight', () => ({
  useCommentScrollHighlight: () => ({
    highlightCommentId: null,
    setCommentRef: vi.fn(),
    scrollToComment: vi.fn(),
  }),
}))

const item: MediaNewsInFeed = {
  kind: 'media_news',
  id: 7,
  published_at: '2026-01-01T00:00:00Z',
  title: 'Новый трейлер фильма',
  summary: 'Краткий лид новости.',
  image_url: null,
  link: 'https://example.com/news',
  source_slug: 'kg_portal',
  source_label: 'KG Portal',
  film_id: 99,
  feed_reason_lines: ['Трейлер из KG Portal'],
  comments_count: 0,
  comments_preview: [],
}

describe('MediaNewsFeedCard', () => {
  afterEach(() => {
    cleanup()
  })

  it('renders reason banner and feed action chips on news tab', () => {
    render(
      <AppRoot appearance="dark">
        <MemoryRouter>
          <MediaNewsFeedCard item={item} viewerUserId="user-1" linkToDetail={false} inlineComments={false} />
        </MemoryRouter>
      </AppRoot>,
    )

    expect(screen.getByText('Почему в ленте')).toBeInTheDocument()
    expect(screen.getByText('Трейлер из KG Portal')).toBeInTheDocument()
    expect(screen.getByText('Трейлер')).toBeInTheDocument()
    expect(screen.getByText('KG Portal')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Не интересно' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'В позже' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Скрыть источник' })).toBeInTheDocument()
  })

  it('hides watch later chip without film binding', () => {
    render(
      <AppRoot appearance="dark">
        <MemoryRouter>
          <MediaNewsFeedCard
            item={{ ...item, film_id: null }}
            viewerUserId="user-1"
            linkToDetail={false}
            inlineComments={false}
          />
        </MemoryRouter>
      </AppRoot>,
    )

    expect(screen.queryByRole('button', { name: 'В позже' })).not.toBeInTheDocument()
  })
})
