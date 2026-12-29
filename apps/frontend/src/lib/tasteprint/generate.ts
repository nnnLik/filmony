const FALLBACK_BG = '#0b0f14'
const FALLBACK_ACCENT = '#5eead4'
const HEX_COLOR = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/
const DRAMA_KEY = 'драма'
const COMEDY_KEY = 'комедия'
const VIEWBOX_SIZE = 400
const MIN_SHAPES = 12
const MAX_SHAPES = 60

export type TasteprintInput = {
  seed: string
  palette: string[]
  genreWeights: Record<string, number>
  watchCount: number
}

function fnv1a32(input: string): number {
  let hash = 0x811c9dc5
  for (let i = 0; i < input.length; i += 1) {
    hash ^= input.charCodeAt(i)
    hash = Math.imul(hash, 0x01000193)
  }
  return hash >>> 0
}

function mulberry32(seed: number): () => number {
  let state = seed >>> 0
  return () => {
    state = (state + 0x6d2b79f5) >>> 0
    let t = state
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

function isHexColor(value: string): boolean {
  return HEX_COLOR.test(value)
}

function validPalette(palette: string[]): string[] {
  const colors: string[] = []
  for (const color of palette) {
    if (typeof color === 'string' && isHexColor(color)) {
      colors.push(color)
    }
  }
  return colors
}

function formatNum(value: number): string {
  return (Math.round(value * 100) / 100).toFixed(2)
}

function formatOpacity(value: number): string {
  return (Math.round(value * 1000) / 1000).toFixed(3)
}

type NormalizedGenres = {
  dramaShare: number
  comedyShare: number
  otherHash: number
}

function normalizeGenreWeights(genreWeights: Record<string, number>): NormalizedGenres {
  const merged = new Map<string, number>()
  for (const [rawKey, rawWeight] of Object.entries(genreWeights)) {
    if (typeof rawWeight !== 'number' || !Number.isFinite(rawWeight) || rawWeight <= 0) {
      continue
    }
    const key = rawKey.trim().toLowerCase()
    if (key.length === 0) {
      continue
    }
    merged.set(key, (merged.get(key) ?? 0) + rawWeight)
  }

  let total = 0
  for (const weight of merged.values()) {
    total += weight
  }

  const dramaShare = total > 0 ? (merged.get(DRAMA_KEY) ?? 0) / total : 0
  const comedyShare = total > 0 ? (merged.get(COMEDY_KEY) ?? 0) / total : 0

  const otherKeys = [...merged.keys()]
    .filter((key) => key !== DRAMA_KEY && key !== COMEDY_KEY)
    .sort()

  let otherHash = 0x811c9dc5
  for (const key of otherKeys) {
    const weight = merged.get(key) ?? 0
    otherHash ^= fnv1a32(key)
    otherHash = Math.imul(otherHash, 0x01000193)
    otherHash ^= Math.round(weight * 1000)
    otherHash = Math.imul(otherHash, 0x01000193)
  }

  return { dramaShare, comedyShare, otherHash: otherHash >>> 0 }
}

function arcProbability(dramaShare: number, comedyShare: number, otherHash: number): number {
  let probability = 0.5
  if (dramaShare > 0.3) {
    probability += 0.25
  }
  if (comedyShare > 0.3) {
    probability -= 0.25
  }
  const otherNudge = ((otherHash % 21) - 10) / 100
  probability += otherNudge
  if (probability < 0.15) {
    return 0.15
  }
  if (probability > 0.85) {
    return 0.85
  }
  return probability
}

function shapeCount(watchCount: number): number {
  const safeCount = Number.isFinite(watchCount) ? Math.max(0, watchCount) : 0
  return Math.min(MAX_SHAPES, MIN_SHAPES + Math.floor(safeCount / 40))
}

function circleMarkup(cx: number, cy: number, r: number, color: string, opacity: number): string {
  return `<circle cx="${formatNum(cx)}" cy="${formatNum(cy)}" r="${formatNum(r)}" fill="${color}" fill-opacity="${formatOpacity(opacity)}"/>`
}

function arcMarkup(
  cx: number,
  cy: number,
  r: number,
  rotationDeg: number,
  color: string,
  opacity: number,
): string {
  const rad = (rotationDeg * Math.PI) / 180
  const x1 = cx + r * Math.cos(rad)
  const y1 = cy + r * Math.sin(rad)
  const x2 = cx + r * Math.cos(rad + Math.PI)
  const y2 = cy + r * Math.sin(rad + Math.PI)
  const d = `M ${formatNum(x1)} ${formatNum(y1)} A ${formatNum(r)} ${formatNum(r)} 0 0 1 ${formatNum(x2)} ${formatNum(y2)} Z`
  return `<path d="${d}" fill="${color}" fill-opacity="${formatOpacity(opacity)}"/>`
}

export function generateTasteprintSvg(input: TasteprintInput): string {
  const colors = validPalette(input.palette)
  const bgStart = colors[0] ?? FALLBACK_BG
  const bgEnd = colors[1] ?? FALLBACK_ACCENT
  const shapeColors = colors.length > 0 ? colors : [FALLBACK_BG, FALLBACK_ACCENT]

  const genres = normalizeGenreWeights(input.genreWeights)
  const mixedSeed = (fnv1a32(input.seed) ^ genres.otherHash) >>> 0
  const rand = mulberry32(mixedSeed)
  const arcChance = arcProbability(genres.dramaShare, genres.comedyShare, genres.otherHash)
  const count = shapeCount(input.watchCount)

  const shapes: string[] = []
  for (let i = 0; i < count; i += 1) {
    const cx = rand() * VIEWBOX_SIZE
    const cy = rand() * VIEWBOX_SIZE
    const r = 8 + rand() * 56
    const colorIndex = Math.floor(rand() * shapeColors.length)
    const color = shapeColors[colorIndex] ?? FALLBACK_ACCENT
    const opacity = 0.2 + rand() * 0.4
    const useArc = rand() < arcChance
    if (useArc) {
      const rotation = rand() * 360
      shapes.push(arcMarkup(cx, cy, r, rotation, color, opacity))
    } else {
      shapes.push(circleMarkup(cx, cy, r, color, opacity))
    }
  }

  return [
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 400">`,
    `<defs>`,
    `<linearGradient id="tasteprint-bg" x1="0" y1="0" x2="1" y2="1">`,
    `<stop offset="0%" stop-color="${bgStart}"/>`,
    `<stop offset="100%" stop-color="${bgEnd}"/>`,
    `</linearGradient>`,
    `</defs>`,
    `<rect width="400" height="400" fill="url(#tasteprint-bg)"/>`,
    ...shapes,
    `</svg>`,
  ].join('')
}
