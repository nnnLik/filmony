const PALETTE_HEX = /^#[0-9a-fA-F]{6}$/

export const FILMONY_MINT_FALLBACK = '#5eead4'

export type FilmPalette = {
  dominant: string
  accent: string
  muted: string
}

function validPaletteHex(value: string | null | undefined): value is string {
  return typeof value === 'string' && PALETTE_HEX.test(value)
}

export function readFilmPalette(
  src:
    | {
        palette_dominant?: string | null
        palette_accent?: string | null
        palette_muted?: string | null
      }
    | null
    | undefined,
): FilmPalette | null {
  if (src == null) {
    return null
  }
  const dominant = src.palette_dominant
  if (!validPaletteHex(dominant)) {
    return null
  }
  return {
    dominant,
    accent: validPaletteHex(src.palette_accent) ? src.palette_accent : dominant,
    muted: validPaletteHex(src.palette_muted) ? src.palette_muted : dominant,
  }
}

export function filmPaletteWash(palette: FilmPalette | null): string {
  const tone = palette?.dominant ?? FILMONY_MINT_FALLBACK
  return `color-mix(in srgb, ${tone} 12%, var(--tgui--bg_color))`
}
