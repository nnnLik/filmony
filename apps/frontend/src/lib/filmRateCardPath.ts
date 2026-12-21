function withReturnTo(path: string, returnTo?: string | null): string {
  const rt = returnTo?.trim()
  if (rt == null || rt === '') {
    return path
  }
  const sep = path.includes('?') ? '&' : '?'
  return `${path}${sep}returnTo=${encodeURIComponent(rt)}`
}

export function filmRateCardPath(
  filmId: number,
  opts?: {
    myCardId?: number | null
    plannedCardId?: number | null
    returnTo?: string | null
  },
): string {
  const mine = opts?.myCardId != null && opts.myCardId > 0 ? opts.myCardId : null
  const planned = opts?.plannedCardId != null && opts.plannedCardId > 0 ? opts.plannedCardId : null
  const returnTo = opts?.returnTo ?? null
  if (mine != null && (planned == null || mine !== planned)) {
    return `/cards/${mine}/edit`
  }
  if (planned != null) {
    return withReturnTo(
      `/cards/new?fromCard=${encodeURIComponent(String(planned))}&intent=rate`,
      returnTo,
    )
  }
  return withReturnTo(`/cards/new?filmId=${encodeURIComponent(String(filmId))}`, returnTo)
}
