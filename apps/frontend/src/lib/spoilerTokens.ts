/** Matches backend `services/text/spoiler_tokens`. */
export const PIPE_SPOILER_MARK = '||'

export type SpoilerTextPart =
  | { type: 'plain'; value: string; rangeStart: number; rangeEnd: number }
  | {
      type: 'spoiler'
      value: string
      rangeStart: number
      rangeEnd: number
      openMarker: string
      closeMarker: string
    }

const SPOILER_PLACEHOLDER = 'спойлер'

export function splitTextWithSpoilers(text: string): SpoilerTextPart[] {
  if (text === '') {
    return []
  }

  const parts: SpoilerTextPart[] = []
  let cursor = 0

  while (cursor < text.length) {
    const pipeIdx = text.indexOf(PIPE_SPOILER_MARK, cursor)
    if (pipeIdx === -1) {
      parts.push({
        type: 'plain',
        value: text.slice(cursor),
        rangeStart: cursor,
        rangeEnd: text.length,
      })
      break
    }

    if (pipeIdx > cursor) {
      parts.push({
        type: 'plain',
        value: text.slice(cursor, pipeIdx),
        rangeStart: cursor,
        rangeEnd: pipeIdx,
      })
    }

    const innerStart = pipeIdx + PIPE_SPOILER_MARK.length
    const closeIdx = text.indexOf(PIPE_SPOILER_MARK, innerStart)
    if (closeIdx === -1) {
      parts.push({
        type: 'plain',
        value: text.slice(pipeIdx),
        rangeStart: pipeIdx,
        rangeEnd: text.length,
      })
      break
    }
    parts.push({
      type: 'spoiler',
      value: text.slice(innerStart, closeIdx),
      rangeStart: pipeIdx,
      rangeEnd: closeIdx + PIPE_SPOILER_MARK.length,
      openMarker: PIPE_SPOILER_MARK,
      closeMarker: PIPE_SPOILER_MARK,
    })
    cursor = closeIdx + PIPE_SPOILER_MARK.length
  }

  return parts
}

function isSelectionWrappedByPipe(
  value: string,
  start: number,
  end: number,
  selected: string,
): boolean {
  const pair = PIPE_SPOILER_MARK
  if (
    selected.length >= pair.length + pair.length &&
    selected.startsWith(pair) &&
    selected.endsWith(pair)
  ) {
    return true
  }
  const before = value.slice(0, start)
  const after = value.slice(end)
  return before.endsWith(pair) && after.startsWith(pair)
}

function unwrapPipeSpoilerSelection(
  value: string,
  start: number,
  end: number,
  selected: string,
): { nextValue: string; caret: number } {
  const pair = PIPE_SPOILER_MARK
  if (
    selected.length >= pair.length + pair.length &&
    selected.startsWith(pair) &&
    selected.endsWith(pair)
  ) {
    const inner = selected.slice(pair.length, selected.length - pair.length)
    const nextValue = `${value.slice(0, start)}${inner}${value.slice(end)}`
    return { nextValue, caret: start + inner.length }
  }

  const before = value.slice(0, start)
  const after = value.slice(end)
  const nextValue = `${before.slice(0, before.length - pair.length)}${selected}${after.slice(pair.length)}`
  return { nextValue, caret: start - pair.length + selected.length }
}

/** Wrap selected text as spoiler, unwrap if already wrapped, or insert empty spoiler template. */
export function toggleSpoilerAtSelection(
  value: string,
  selectionStart: number | null,
  selectionEnd: number | null,
  maxLen?: number,
): { nextValue: string; caret: number } | null {
  const start = selectionStart ?? value.length
  const end = selectionEnd ?? value.length
  const selected = value.slice(start, end)

  if (start === end) {
    const snippet = `${PIPE_SPOILER_MARK}${SPOILER_PLACEHOLDER}${PIPE_SPOILER_MARK}`
    const nextValue = `${value.slice(0, start)}${snippet}${value.slice(end)}`
    if (maxLen != null && nextValue.length > maxLen) {
      return null
    }
    return {
      nextValue,
      caret: start + PIPE_SPOILER_MARK.length + SPOILER_PLACEHOLDER.length,
    }
  }

  if (isSelectionWrappedByPipe(value, start, end, selected)) {
    const unwrapped = unwrapPipeSpoilerSelection(value, start, end, selected)
    if (maxLen != null && unwrapped.nextValue.length > maxLen) {
      return null
    }
    return unwrapped
  }

  const wrapped = `${PIPE_SPOILER_MARK}${selected}${PIPE_SPOILER_MARK}`
  const nextValue = `${value.slice(0, start)}${wrapped}${value.slice(end)}`
  if (maxLen != null && nextValue.length > maxLen) {
    return null
  }
  return { nextValue, caret: start + wrapped.length }
}