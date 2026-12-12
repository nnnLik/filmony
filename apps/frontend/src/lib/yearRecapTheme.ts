import type { CSSProperties } from 'react'

import type { YearRecapTheme } from '../api/yearRecapTypes'

export type YearRecapThemeVars = CSSProperties & Record<`--yr-${string}`, string>

const TEXTURES: Record<string, string> = {
  dots: 'radial-gradient(circle at 1px 1px, color-mix(in srgb, var(--yr-accent) 18%, transparent) 1px, transparent 0)',
  scanlines:
    'repeating-linear-gradient(0deg, color-mix(in srgb, var(--yr-accent) 10%, transparent) 0 1px, transparent 1px 3px)',
  stars:
    'radial-gradient(circle at 20% 30%, color-mix(in srgb, var(--yr-accent) 30%, transparent) 1px, transparent 1px), radial-gradient(circle at 70% 60%, color-mix(in srgb, var(--yr-accent) 22%, transparent) 1px, transparent 1px)',
  paper:
    'repeating-linear-gradient(90deg, color-mix(in srgb, var(--yr-accent) 6%, transparent) 0 2px, transparent 2px 6px)',
  grain:
    'repeating-conic-gradient(color-mix(in srgb, var(--yr-accent) 8%, transparent) 0% 25%, transparent 0% 50%)',
  soft_grain:
    'radial-gradient(circle at 50% 50%, color-mix(in srgb, var(--yr-accent) 12%, transparent) 0%, transparent 60%)',
  pixel_grid:
    'linear-gradient(color-mix(in srgb, var(--yr-accent) 8%, transparent) 1px, transparent 1px), linear-gradient(90deg, color-mix(in srgb, var(--yr-accent) 8%, transparent) 1px, transparent 1px)',
  constellation:
    'radial-gradient(circle at 30% 20%, color-mix(in srgb, var(--yr-accent) 35%, transparent) 1px, transparent 1px), radial-gradient(circle at 75% 70%, color-mix(in srgb, var(--yr-accent) 25%, transparent) 1px, transparent 1px)',
}

const TEXTURE_SIZES: Record<string, string> = {
  dots: '12px 12px',
  scanlines: 'auto',
  stars: '120px 120px',
  paper: 'auto',
  grain: '8px 8px',
  soft_grain: 'auto',
  pixel_grid: '16px 16px',
  constellation: '160px 160px',
}

export function yearRecapThemeVars(theme: YearRecapTheme): YearRecapThemeVars {
  const texture = TEXTURES[theme.texture] ?? TEXTURES.dots
  const textureSize = TEXTURE_SIZES[theme.texture] ?? '12px 12px'
  return {
    '--yr-accent': theme.accent,
    '--yr-accent-secondary': theme.accent_secondary,
    '--yr-texture': texture,
    '--yr-texture-size': textureSize,
  }
}

export function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}
