import { generateTasteprintSvg, type TasteprintInput } from './generate'

const EXPORT_WIDTH = 1080
const EXPORT_HEIGHT = 1920
const FALLBACK_BG = '#0b0f14'
const FALLBACK_ACCENT = '#5eead4'
const HEX_COLOR = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/
const FILE_NAME = 'filmony-tasteprint.png'
const PRINT_SIZE = 840
const PRINT_Y = 280

function isHexColor(value: string): boolean {
  return HEX_COLOR.test(value)
}

function firstHexColor(palette: string[], fallback: string): string {
  for (const color of palette) {
    if (typeof color === 'string' && isHexColor(color)) {
      return color
    }
  }
  return fallback
}

function safeWatchCount(watchCount: number): number {
  if (!Number.isFinite(watchCount)) {
    return 0
  }
  return Math.max(0, Math.floor(watchCount))
}

function loadSvgImage(svg: string): Promise<HTMLImageElement | null> {
  return new Promise((resolve) => {
    const img = new Image()
    img.onload = () => {
      resolve(img)
    }
    img.onerror = () => {
      resolve(null)
    }
    img.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
  })
}

function canvasToPngBlob(canvas: HTMLCanvasElement): Promise<Blob> {
  return new Promise((resolve, reject) => {
    if (typeof canvas.toBlob !== 'function') {
      reject(new Error('canvas.toBlob is not available'))
      return
    }
    canvas.toBlob((blob) => {
      if (blob == null) {
        reject(new Error('png export failed'))
        return
      }
      resolve(blob)
    }, 'image/png')
  })
}

function downloadBlob(blob: Blob, fileName: string): void {
  const blobUrl = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = blobUrl
  anchor.download = fileName
  anchor.rel = 'noopener'
  document.body.appendChild(anchor)
  anchor.click()
  document.body.removeChild(anchor)
  URL.revokeObjectURL(blobUrl)
}

function canSharePngFile(file: File): boolean {
  if (typeof navigator === 'undefined' || typeof navigator.share !== 'function') {
    return false
  }
  if (typeof navigator.canShare === 'function') {
    return navigator.canShare({ files: [file] })
  }
  return true
}

export async function exportTasteprintPng(input: TasteprintInput, nick: string): Promise<Blob> {
  const canvas = document.createElement('canvas')
  canvas.width = EXPORT_WIDTH
  canvas.height = EXPORT_HEIGHT

  const ctx = canvas.getContext('2d')
  if (ctx == null) {
    throw new Error('canvas 2d context unavailable')
  }

  const background = firstHexColor(input.palette, FALLBACK_BG)
  const accent = firstHexColor(input.palette.slice(1), firstHexColor(input.palette, FALLBACK_ACCENT))

  ctx.fillStyle = background
  ctx.fillRect(0, 0, EXPORT_WIDTH, EXPORT_HEIGHT)

  const svg = generateTasteprintSvg(input)
  const image = await loadSvgImage(svg)
  if (image != null) {
    const printX = (EXPORT_WIDTH - PRINT_SIZE) / 2
    ctx.drawImage(image, printX, PRINT_Y, PRINT_SIZE, PRINT_SIZE)
  }

  const displayNick = nick.trim() === '' ? 'Filmony' : nick.trim()
  ctx.textAlign = 'center'
  ctx.fillStyle = '#e8edf5'
  ctx.font = '700 64px system-ui, sans-serif'
  ctx.fillText(displayNick, EXPORT_WIDTH / 2, 1240)

  ctx.fillStyle = accent
  ctx.font = '600 40px system-ui, sans-serif'
  ctx.fillText(`${safeWatchCount(input.watchCount)} оценок`, EXPORT_WIDTH / 2, 1320)

  ctx.fillStyle = '#7f95ab'
  ctx.font = '600 36px system-ui, sans-serif'
  ctx.fillText('Filmony', EXPORT_WIDTH / 2, EXPORT_HEIGHT - 120)

  return canvasToPngBlob(canvas)
}

export async function shareTasteprintPng(input: TasteprintInput, nick: string): Promise<void> {
  const blob = await exportTasteprintPng(input, nick)
  const file = new File([blob], FILE_NAME, { type: 'image/png' })

  if (canSharePngFile(file)) {
    try {
      await navigator.share({
        files: [file],
        title: 'Твой отпечаток вкуса',
        text: nick.trim() === '' ? 'Твой отпечаток вкуса' : nick.trim(),
      })
      return
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return
      }
    }
  }

  downloadBlob(blob, FILE_NAME)
}
