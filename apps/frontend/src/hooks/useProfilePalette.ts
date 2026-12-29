import { useMemo } from 'react'

import type { MovieCard } from '../api/profileTypes'
import { readFilmPalette } from '../lib/filmPalette'

export type ProfilePalette = {
  primary: string
  accent: string
  muted: string
}

const PROFILE_PALETTE_FALLBACK: ProfilePalette = {
  primary: '#5eead4',
  accent: '#5eead4',
  muted: '#7f95ab',
}

/** First favorite with a readable film palette wins; otherwise Filmony mint/muted fallbacks. */
export function resolveProfilePalette(movies: readonly MovieCard[]): ProfilePalette {
  for (const movie of movies) {
    const palette = readFilmPalette(movie)
    if (palette != null) {
      return {
        primary: palette.dominant,
        accent: palette.accent,
        muted: palette.muted,
      }
    }
  }
  return PROFILE_PALETTE_FALLBACK
}

export function useProfilePalette(movies: readonly MovieCard[]): ProfilePalette {
  return useMemo(() => resolveProfilePalette(movies), [movies])
}
