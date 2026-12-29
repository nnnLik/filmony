import { resolveApiUrl } from '../api/client'

import { openTelegramShareUrl } from './telegramShare'
import { copyTextToClipboard } from './copyTextToClipboard'
import { monthlyRecapAccentForMonth } from './monthlyRecapPalette'
import { filmsWord, monthlyRecapMonthLabel } from './monthlyRecapSlides'
import type { MonthlyRecapTopFilm } from '../api/profileTypes'

export function monthlyRecapPublicPath(userId: string, year: number, month: number): string {
  return `/u/${encodeURIComponent(userId)}/recap/${encodeURIComponent(String(year))}/${encodeURIComponent(String(month))}`
}

export function monthlyRecapPublicUrl(userId: string, year: number, month: number): string {
  const path = monthlyRecapPublicPath(userId, year, month)
  if (typeof window === 'undefined') return path
  return new URL(path, window.location.origin).href
}

/** Rewrites remote https poster URLs through the API poster proxy for CORS-safe canvas use. */
export function monthlyRecapSharePosterUrl(posterUrl: string): string {
  const trimmed = posterUrl.trim()
  if (!trimmed.startsWith('https://')) {
    return trimmed
  }
  return resolveApiUrl(`/api/media/poster?src=${encodeURIComponent(trimmed)}`)
}

async function loadImage(url: string): Promise<HTMLImageElement | null> {
  try {
    const img = new Image()
    img.crossOrigin = 'anonymous'
    img.decoding = 'async'
    const src = monthlyRecapSharePosterUrl(url)
    await new Promise<void>((resolve, reject) => {
      img.onload = () => resolve()
      img.onerror = () => reject(new Error('image load failed'))
      img.src = src
    })
    return img
  } catch {
    return null
  }
}

function roundRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number,
): void {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.lineTo(x + w - radius, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + radius)
  ctx.lineTo(x + w, y + h - radius)
  ctx.quadraticCurveTo(x + w, y + h, x + w - radius, y + h)
  ctx.lineTo(x + radius, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - radius)
  ctx.lineTo(x, y + radius)
  ctx.quadraticCurveTo(x, y, x + radius, y)
  ctx.closePath()
}

export type DrawMonthlyRecapShareCardInput = {
  year: number
  month: number
  totalRated: number
  averageRating: number
  topFilms: MonthlyRecapTopFilm[]
}

export async function drawMonthlyRecapShareCard(
  canvas: HTMLCanvasElement,
  input: DrawMonthlyRecapShareCardInput,
): Promise<void> {
  const width = 1080
  const height = 1350
  const dpr = typeof window !== 'undefined' ? Math.min(window.devicePixelRatio || 1, 2) : 2
  canvas.width = Math.round(width * dpr)
  canvas.height = Math.round(height * dpr)
  canvas.style.width = `${width}px`
  canvas.style.height = `${height}px`

  const ctx = canvas.getContext('2d')
  if (ctx == null) return
  ctx.scale(dpr, dpr)

  const accent = monthlyRecapAccentForMonth(input.month)
  const bg = '#0a1018'
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, width, height)

  const grad = ctx.createRadialGradient(width * 0.5, height * 0.2, 0, width * 0.5, height * 0.2, width * 0.9)
  grad.addColorStop(0, `${accent}44`)
  grad.addColorStop(1, 'transparent')
  ctx.fillStyle = grad
  ctx.fillRect(0, 0, width, height)

  const title = `${monthlyRecapMonthLabel(input.month)} ${input.year}`
  ctx.fillStyle = '#e8edf5'
  ctx.font = '800 56px Unbounded, system-ui, sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText(title, width / 2, 120)

  const films = input.topFilms.slice(0, 3)
  const posterW = 200
  const posterH = 300
  const gap = 28
  const totalW = films.length * posterW + (films.length - 1) * gap
  let startX = (width - totalW) / 2
  const posterY = 200

  for (const film of films) {
    roundRect(ctx, startX, posterY, posterW, posterH, 16)
    ctx.save()
    ctx.clip()
    if (film.poster_url != null) {
      const img = await loadImage(film.poster_url)
      if (img != null) {
        ctx.drawImage(img, startX, posterY, posterW, posterH)
      } else {
        ctx.fillStyle = '#1a2433'
        ctx.fillRect(startX, posterY, posterW, posterH)
      }
    } else {
      ctx.fillStyle = '#1a2433'
      ctx.fillRect(startX, posterY, posterW, posterH)
    }
    ctx.restore()
    startX += posterW + gap
  }

  ctx.fillStyle = accent
  ctx.font = '800 88px Unbounded, system-ui, sans-serif'
  ctx.fillText(String(input.totalRated), width / 2, posterY + posterH + 120)
  ctx.fillStyle = '#9aa8bc'
  ctx.font = '600 32px system-ui, sans-serif'
  ctx.fillText(filmsWord(input.totalRated), width / 2, posterY + posterH + 168)

  ctx.fillStyle = '#e8edf5'
  ctx.font = '800 64px Unbounded, system-ui, sans-serif'
  ctx.fillText(input.averageRating.toFixed(1), width / 2, posterY + posterH + 280)
  ctx.fillStyle = '#9aa8bc'
  ctx.font = '600 28px system-ui, sans-serif'
  ctx.fillText('средняя оценка', width / 2, posterY + posterH + 322)
}

export async function canvasToPngBlob(canvas: HTMLCanvasElement): Promise<Blob | null> {
  return await new Promise((resolve) => {
    canvas.toBlob((blob) => resolve(blob), 'image/png', 0.92)
  })
}

export type ShareMonthlyRecapInput = DrawMonthlyRecapShareCardInput & {
  userId: string
}

export async function shareMonthlyRecapCard(input: ShareMonthlyRecapInput): Promise<'shared' | 'telegram' | 'download'> {
  const canvas = document.createElement('canvas')
  await drawMonthlyRecapShareCard(canvas, input)
  const blob = await canvasToPngBlob(canvas)
  if (blob == null) return 'download'

  const fileName = `filmony-recap-${input.year}-${String(input.month).padStart(2, '0')}.png`
  const file = new File([blob], fileName, { type: 'image/png' })
  const publicUrl = monthlyRecapPublicUrl(input.userId, input.year, input.month)
  const shareText = `Итоги ${monthlyRecapMonthLabel(input.month).toLowerCase()} ${input.year}`

  if (typeof navigator !== 'undefined' && navigator.share != null) {
    try {
      if (navigator.canShare?.({ files: [file] }) === true) {
        await navigator.share({ files: [file], title: shareText, text: shareText, url: publicUrl })
        return 'shared'
      }
      await navigator.share({ title: shareText, text: shareText, url: publicUrl })
      return 'shared'
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return 'download'
      }
    }
  }

  openTelegramShareUrl(publicUrl, shareText)

  const blobUrl = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = blobUrl
  anchor.download = fileName
  anchor.rel = 'noopener'
  document.body.appendChild(anchor)
  anchor.click()
  document.body.removeChild(anchor)
  URL.revokeObjectURL(blobUrl)
  return 'telegram'
}

export async function copyMonthlyRecapPublicLink(userId: string, year: number, month: number): Promise<boolean> {
  return copyTextToClipboard(monthlyRecapPublicUrl(userId, year, month))
}
