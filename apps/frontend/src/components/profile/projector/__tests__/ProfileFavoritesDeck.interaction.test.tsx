import { AppRoot } from '@telegram-apps/telegram-ui'
import { act, cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { MovieCard } from '../../../../api/profileTypes'
import { ProfileFavoritesDeck } from '../ProfileFavoritesDeck'

vi.mock('../../../ui/PosterImage', () => ({
  PosterImage: () => <div data-testid="poster" />,
}))

function card(id: number, title: string): MovieCard {
  return {
    id,
    film_id: id,
    film_kinopoisk_id: id,
    film_genres: [],
    film_title: title,
    film_year: 2020,
    film_poster_url: null,
    provider: 'kinopoisk',
    external_id: String(id),
    display_title: title,
    rating: 8,
    company: 'alone',
    mood_before: 'relax',
    mood_after: 'enjoyed',
    custom_tags: [],
    is_favorite: true,
    year_recap_pinned: false,
  }
}

function renderDeck(items: MovieCard[], onActiveIndexChange?: (index: number) => void) {
  return render(
    <AppRoot appearance="dark">
      <MemoryRouter>
        <ProfileFavoritesDeck items={items} onActiveIndexChange={onActiveIndexChange} />
      </MemoryRouter>
    </AppRoot>,
  )
}

function stageElement(container: HTMLElement): HTMLElement {
  const el = container.querySelector('.profile-favorites-deck__stage')
  if (el == null) {
    throw new Error('stage not found')
  }
  return el as HTMLElement
}

function pointerGesture(
  stage: HTMLElement,
  moves: { type: 'down' | 'move' | 'up'; clientX: number }[],
) {
  const pointerId = 1
  for (const step of moves) {
    act(() => {
      const init = { clientX: step.clientX, pointerId, pointerType: 'touch' as const }
      if (step.type === 'down') {
        stage.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, ...init }))
      } else if (step.type === 'move') {
        stage.dispatchEvent(new PointerEvent('pointermove', { bubbles: true, ...init }))
      } else {
        stage.dispatchEvent(new PointerEvent('pointerup', { bubbles: true, ...init }))
      }
    })
  }
}

describe('ProfileFavoritesDeck interaction', () => {
  beforeEach(() => {
    class PointerEventPolyfill extends MouseEvent {
      readonly pointerId: number

      constructor(type: string, params: PointerEventInit = {}) {
        super(type, params)
        this.pointerId = params.pointerId ?? 0
      }
    }
    if (typeof globalThis.PointerEvent === 'undefined') {
      vi.stubGlobal('PointerEvent', PointerEventPolyfill)
    }
    const elementProto = Element.prototype
    if (!('setPointerCapture' in elementProto)) {
      Object.defineProperty(elementProto, 'setPointerCapture', {
        configurable: true,
        writable: true,
        value: () => undefined,
      })
    }
    if (!('releasePointerCapture' in elementProto)) {
      Object.defineProperty(elementProto, 'releasePointerCapture', {
        configurable: true,
        writable: true,
        value: () => undefined,
      })
    }
    if (!('hasPointerCapture' in elementProto)) {
      Object.defineProperty(elementProto, 'hasPointerCapture', {
        configurable: true,
        writable: true,
        value: () => false,
      })
    }
    vi.spyOn(elementProto, 'setPointerCapture').mockImplementation(() => {})
    vi.spyOn(elementProto, 'releasePointerCapture').mockImplementation(() => {})
    vi.spyOn(elementProto, 'hasPointerCapture').mockReturnValue(false)
  })

  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it('renders at most four cards on stage', () => {
    const items = Array.from({ length: 12 }, (_, index) => card(index + 1, `Film ${index + 1}`))
    renderDeck(items)
    expect(screen.getAllByTestId('profile-favorites-deck-card')).toHaveLength(4)
  })

  it('opens closeup on tap when pointer movement stays below swipe threshold', () => {
    const { container } = renderDeck([card(1, 'Alpha'), card(2, 'Beta')])
    const stage = stageElement(container)

    pointerGesture(stage, [
      { type: 'down', clientX: 100 },
      { type: 'move', clientX: 108 },
      { type: 'up', clientX: 108 },
    ])

    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Открыть карточку' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Alpha' })).toBeInTheDocument()
  })

  it('swipes to next card without opening overlay when movement exceeds threshold', () => {
    const onActiveIndexChange = vi.fn()
    const { container } = renderDeck([card(1, 'Alpha'), card(2, 'Beta'), card(3, 'Gamma')], onActiveIndexChange)
    const stage = stageElement(container)

    pointerGesture(stage, [
      { type: 'down', clientX: 100 },
      { type: 'move', clientX: 40 },
      { type: 'up', clientX: 40 },
    ])

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(onActiveIndexChange).toHaveBeenCalledWith(1)
  })
})
