export type FeedNewsActionId = 'not_interested' | 'watch_later' | 'open_source' | 'hide_source'

export type FeedNewsActionChip = {
  id: FeedNewsActionId
  label: string
}

const CHIP_LABELS: Record<FeedNewsActionId, string> = {
  not_interested: 'Не интересно',
  watch_later: 'В позже',
  open_source: 'Источник',
  hide_source: 'Скрыть источник',
}

const FEED_REASON_FALLBACK_LINES = ['Источник не скрыт'] as const

export type FeedNewsActionsInput = {
  authenticated: boolean
  filmId?: number | null
  hasExternalLink: boolean
}

export function resolveFeedReasonLines(lines: string[] | null | undefined): string[] {
  if (lines != null) {
    return lines
  }
  return [...FEED_REASON_FALLBACK_LINES]
}

export function visibleFeedNewsActionChips(input: FeedNewsActionsInput): FeedNewsActionChip[] {
  if (!input.authenticated) {
    if (input.hasExternalLink) {
      return [{ id: 'open_source', label: CHIP_LABELS.open_source }]
    }
    return []
  }

  const ids: FeedNewsActionId[] = ['not_interested']
  if (input.filmId != null && input.filmId > 0) {
    ids.push('watch_later')
  }
  if (input.hasExternalLink) {
    ids.push('open_source')
  }
  ids.push('hide_source')

  return ids.map((id) => ({ id, label: CHIP_LABELS[id] }))
}
