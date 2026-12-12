import { describe, expect, it } from 'vitest'

import { PIPE_SPOILER_MARK, splitTextWithSpoilers, toggleSpoilerAtSelection } from '../spoilerTokens'

describe('splitTextWithSpoilers', () => {
  it('splits pipe spoilers', () => {
    const text = `hello ${PIPE_SPOILER_MARK}secret${PIPE_SPOILER_MARK}!`
    expect(splitTextWithSpoilers(text)).toEqual([
      { type: 'plain', value: 'hello ', rangeStart: 0, rangeEnd: 6 },
      {
        type: 'spoiler',
        value: 'secret',
        rangeStart: 6,
        rangeEnd: 6 + PIPE_SPOILER_MARK.length + 6 + PIPE_SPOILER_MARK.length,
        openMarker: PIPE_SPOILER_MARK,
        closeMarker: PIPE_SPOILER_MARK,
      },
      {
        type: 'plain',
        value: '!',
        rangeStart: 6 + PIPE_SPOILER_MARK.length + 6 + PIPE_SPOILER_MARK.length,
        rangeEnd: text.length,
      },
    ])
  })

  it('keeps legacy spoiler markers as plain text', () => {
    const legacy = '⟦S⟧secret⟦/S⟧'
    expect(splitTextWithSpoilers(legacy)).toEqual([
      { type: 'plain', value: legacy, rangeStart: 0, rangeEnd: legacy.length },
    ])
  })

  it('keeps unclosed remainder as plain', () => {
    expect(splitTextWithSpoilers(`hello ${PIPE_SPOILER_MARK}secret`)).toEqual([
      { type: 'plain', value: 'hello ', rangeStart: 0, rangeEnd: 6 },
      { type: 'plain', value: `${PIPE_SPOILER_MARK}secret`, rangeStart: 6, rangeEnd: 14 },
    ])
  })
})

describe('toggleSpoilerAtSelection', () => {
  it('wraps selected text with pipe markers', () => {
    const value = 'abc secret xyz'
    const result = toggleSpoilerAtSelection(value, 4, 10, 100)
    expect(result).toEqual({
      nextValue: `abc ${PIPE_SPOILER_MARK}secret${PIPE_SPOILER_MARK} xyz`,
      caret: 4 + PIPE_SPOILER_MARK.length + 6 + PIPE_SPOILER_MARK.length,
    })
  })

  it('unwraps selection inside pipe markers', () => {
    const wrapped = `abc ${PIPE_SPOILER_MARK}secret${PIPE_SPOILER_MARK} xyz`
    const start = 4 + PIPE_SPOILER_MARK.length
    const end = start + 6
    const result = toggleSpoilerAtSelection(wrapped, start, end, 100)
    expect(result).toEqual({ nextValue: 'abc secret xyz', caret: 10 })
  })

  it('inserts pipe placeholder when selection is empty', () => {
    const result = toggleSpoilerAtSelection('hello', 5, 5, 100)
    expect(result?.nextValue).toBe(`hello${PIPE_SPOILER_MARK}спойлер${PIPE_SPOILER_MARK}`)
    expect(result?.caret).toBe(5 + PIPE_SPOILER_MARK.length + 'спойлер'.length)
  })
})