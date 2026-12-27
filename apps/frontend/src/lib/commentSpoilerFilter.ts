import { splitTextWithSpoilers } from './spoilerTokens'

/** True when comment body contains closed `||spoiler||` markers. */
export function commentTextHasSpoilerTokens(text: string): boolean {
  return splitTextWithSpoilers(text).some((part) => part.type === 'spoiler')
}

export function filterCommentsWithoutSpoilerTokens<T extends { text: string }>(comments: T[]): T[] {
  return comments.filter((comment) => !commentTextHasSpoilerTokens(comment.text))
}
