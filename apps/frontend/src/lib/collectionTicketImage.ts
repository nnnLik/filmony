import type { UserCollectionProgress } from '../api/collectionsTypes'

import { collectionProgressPercent } from './collectionProgress'
import { FILMONY_MINT_FALLBACK } from './filmPalette'
import { openTelegramShareUrl } from './telegramShare'
import { ticketSeatCode } from './collectionMilestones'

export type DrawCollectionTicketInput = {
  collectionTitle: string
  progress: UserCollectionProgress | null | undefined
  /** 1-based index of the highlighted film in the collection (e.g. next unrated). */
  highlightPosition1Based: number
  accentColor?: string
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

export function drawCollectionTicket(
  canvas: HTMLCanvasElement,
  input: DrawCollectionTicketInput,
): void {
  const width = 1080
  const height = 1920
  const dpr = typeof window !== 'undefined' ? Math.min(window.devicePixelRatio || 1, 2) : 2
  canvas.width = Math.round(width * dpr)
  canvas.height = Math.round(height * dpr)
  canvas.style.width = `${width}px`
  canvas.style.height = `${height}px`

  const ctx = canvas.getContext('2d')
  if (ctx == null) return
  ctx.scale(dpr, dpr)

  const accent = input.accentColor ?? FILMONY_MINT_FALLBACK
  const bg = '#0a1018'
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, width, height)

  const grad = ctx.createRadialGradient(width * 0.5, height * 0.22, 0, width * 0.5, height * 0.22, width)
  grad.addColorStop(0, `${accent}55`)
  grad.addColorStop(1, 'transparent')
  ctx.fillStyle = grad
  ctx.fillRect(0, 0, width, height)

  const percent = collectionProgressPercent(input.progress) ?? 0
  const rated = input.progress?.rated_count ?? 0
  const total = input.progress?.total_count ?? 0
  const seat = ticketSeatCode(input.highlightPosition1Based)

  ctx.fillStyle = accent
  ctx.font = '800 40px Unbounded, system-ui, sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText('FILMONY', width / 2, 140)

  ctx.fillStyle = '#e8edf5'
  ctx.font = '800 52px Unbounded, system-ui, sans-serif'
  const title = input.collectionTitle.trim() || 'Коллекция'
  ctx.fillText(title.length > 28 ? `${title.slice(0, 26)}…` : title, width / 2, 240)

  roundRect(ctx, width * 0.1, 320, width * 0.8, 520, 32)
  ctx.strokeStyle = `${accent}88`
  ctx.lineWidth = 4
  ctx.stroke()
  ctx.fillStyle = '#111b27'
  ctx.fill()

  ctx.fillStyle = accent
  ctx.font = '800 120px Unbounded, system-ui, sans-serif'
  ctx.fillText(`${percent}%`, width / 2, 520)
  ctx.fillStyle = '#9aa8bc'
  ctx.font = '600 36px system-ui, sans-serif'
  ctx.fillText('плёнка проявлена', width / 2, 580)
  ctx.fillText(`${rated} / ${total}`, width / 2, 640)

  ctx.fillStyle = '#e8edf5'
  ctx.font = '700 44px system-ui, sans-serif'
  ctx.fillText(seat, width / 2, 980)

  ctx.fillStyle = '#9aa8bc'
  ctx.font = '500 32px system-ui, sans-serif'
  ctx.fillText('Сеанс в проявочной', width / 2, 1060)

  ctx.strokeStyle = `${accent}44`
  ctx.setLineDash([12, 16])
  ctx.beginPath()
  ctx.moveTo(width * 0.12, 1180)
  ctx.lineTo(width * 0.88, 1180)
  ctx.stroke()
  ctx.setLineDash([])

  ctx.fillStyle = '#7f95ab'
  ctx.font = '500 28px system-ui, sans-serif'
  ctx.fillText('filmony.app', width / 2, height - 120)
}

export async function canvasToPngBlob(canvas: HTMLCanvasElement): Promise<Blob | null> {
  return await new Promise((resolve) => {
    canvas.toBlob((blob) => resolve(blob), 'image/png', 0.92)
  })
}

export function collectionPublicUrl(slug: string): string {
  const path = `/collections/${encodeURIComponent(slug)}`
  if (typeof window === 'undefined') return path
  return new URL(path, window.location.origin).href
}

export type ShareCollectionTicketInput = DrawCollectionTicketInput & {
  collectionSlug: string
}

export async function renderCollectionTicketBlob(
  input: DrawCollectionTicketInput,
): Promise<{ blob: Blob; fileName: string } | null> {
  const canvas = document.createElement('canvas')
  drawCollectionTicket(canvas, input)
  const blob = await canvasToPngBlob(canvas)
  if (blob == null) return null
  const fileName = `filmony-collection-ticket.png`
  return { blob, fileName }
}

export async function shareCollectionTicket(
  input: ShareCollectionTicketInput,
): Promise<'shared' | 'download' | 'telegram'> {
  const rendered = await renderCollectionTicketBlob(input)
  if (rendered == null) return 'download'

  const { blob, fileName } = rendered
  const file = new File([blob], fileName, { type: 'image/png' })
  const publicUrl = collectionPublicUrl(input.collectionSlug)
  const shareText = `Мой прогресс в коллекции «${input.collectionTitle.trim() || 'Filmony'}»`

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

  return 'download'
}

export function downloadCollectionTicketBlob(blob: Blob, fileName: string): void {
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

export function shareCollectionTicketToTelegram(slug: string, collectionTitle: string): void {
  const publicUrl = collectionPublicUrl(slug)
  const shareText = `Мой прогресс в коллекции «${collectionTitle.trim() || 'Filmony'}»`
  openTelegramShareUrl(publicUrl, shareText)
}
