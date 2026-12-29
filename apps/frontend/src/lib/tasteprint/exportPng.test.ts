import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { exportTasteprintPng } from './exportPng'
import type { TasteprintInput } from './generate'

const baseInput: TasteprintInput = {
  seed: 'user-42',
  palette: ['#112233', '#5eead4', '#0b0f14'],
  genreWeights: { драма: 2, комедия: 1 },
  watchCount: 80,
}

type MockCanvas = {
  width: number
  height: number
  getContext: ReturnType<typeof vi.fn>
  toBlob: ReturnType<typeof vi.fn>
}

function createMockCanvas(): { canvas: MockCanvas; fillText: ReturnType<typeof vi.fn> } {
  const fillText = vi.fn()
  const ctx = {
    fillRect: vi.fn(),
    fillText,
    drawImage: vi.fn(),
    fillStyle: '',
    font: '',
    textAlign: '',
  }

  const canvas: MockCanvas = {
    width: 0,
    height: 0,
    getContext: vi.fn(() => ctx),
    toBlob: vi.fn((callback: BlobCallback) => {
      callback(new Blob(['png'], { type: 'image/png' }))
    }),
  }

  return { canvas, fillText }
}

describe('exportTasteprintPng', () => {
  const originalCreateElement = document.createElement.bind(document)

  beforeEach(() => {
    class MockImage {
      onload: (() => void) | null = null
      onerror: (() => void) | null = null

      set src(_value: string) {
        queueMicrotask(() => {
          this.onload?.()
        })
      }
    }

    vi.stubGlobal('Image', MockImage)
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('returns a PNG blob from a 1080x1920 canvas', async () => {
    const { canvas, fillText } = createMockCanvas()
    vi.spyOn(document, 'createElement').mockImplementation((tagName: string) => {
      if (tagName === 'canvas') {
        return canvas as unknown as HTMLCanvasElement
      }
      return originalCreateElement(tagName)
    })

    const blob = await exportTasteprintPng(baseInput, 'Ник')

    expect(blob).toBeInstanceOf(Blob)
    expect(blob.type).toBe('image/png')
    expect(canvas.width).toBe(1080)
    expect(canvas.height).toBe(1920)
    expect(fillText).toHaveBeenCalled()
  })

  it('does not throw when palette is empty', async () => {
    const { canvas } = createMockCanvas()
    vi.spyOn(document, 'createElement').mockImplementation((tagName: string) => {
      if (tagName === 'canvas') {
        return canvas as unknown as HTMLCanvasElement
      }
      return originalCreateElement(tagName)
    })

    await expect(
      exportTasteprintPng(
        {
          ...baseInput,
          palette: [],
        },
        'Ник',
      ),
    ).resolves.toBeInstanceOf(Blob)
  })
})
