/**
 * Mood → genre names taken from DISTINCT film.genres in the local Filmony DB
 * (2026-12-29): комедия, мультфильм, семейный, драма, биография, документальный,
 * история, ужасы, триллер. English "drama" also exists; UI matching uses the
 * Russian catalog names below.
 */
export const MOOD_GENRES = {
  laugh: ['комедия', 'мультфильм', 'семейный'],
  think: ['драма', 'биография', 'документальный', 'история'],
  scare: ['ужасы', 'триллер'],
} as const

export type MoodKey = keyof typeof MOOD_GENRES
