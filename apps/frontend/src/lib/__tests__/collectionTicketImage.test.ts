import { beforeEach, describe, expect, it, vi } from 'vitest'

import { drawCollectionTicket } from '../collectionTicketImage'

describe('drawCollectionTicket', () => {
  beforeEach(() => {
    vi.stubGlobal('window', { devicePixelRatio: 1 })
  })

  it('draws on canvas without throwing when context is available', () => {
    const fillRect = vi.fn()
    const fillText = vi.fn()
    const scale = vi.fn()
    const stroke = vi.fn()
    const createRadialGradient = vi.fn(() => ({
      addColorStop: vi.fn(),
    }))

    const ctx = {
      scale,
      fillRect,
      fillText,
      fillStyle: '',
      font: '',
      textAlign: '',
      createRadialGradient,
      strokeStyle: '',
      lineWidth: 0,
      setLineDash: vi.fn(),
      beginPath: vi.fn(),
      moveTo: vi.fn(),
      lineTo: vi.fn(),
      quadraticCurveTo: vi.fn(),
      closePath: vi.fn(),
      stroke,
      fill: vi.fn(),
      clip: vi.fn(),
      save: vi.fn(),
      restore: vi.fn(),
    }

    const canvas = {
      width: 0,
      height: 0,
      style: {} as CSSStyleDeclaration,
      getContext: vi.fn(() => ctx),
    } as unknown as HTMLCanvasElement

    expect(() =>
      drawCollectionTicket(canvas, {
        collectionTitle: 'Нуар',
        progress: { rated_count: 3, total_count: 12, completed_at: null },
        highlightPosition1Based: 4,
      }),
    ).not.toThrow()

    expect(fillRect).toHaveBeenCalled()
    expect(fillText).toHaveBeenCalled()
  })
})
