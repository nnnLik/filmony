const KEY_PREFIX = 'filmony:inline-comment-draft:'

export type InlineCommentDraftKind = 'feed_post' | 'movie_card' | 'media_news'

function storageKey(kind: InlineCommentDraftKind, targetId: number): string {
  return `${KEY_PREFIX}${kind}:${targetId}`
}

export function readInlineCommentDraft(kind: InlineCommentDraftKind, targetId: number): string {
  try {
    return sessionStorage.getItem(storageKey(kind, targetId)) ?? ''
  } catch {
    return ''
  }
}

export function writeInlineCommentDraft(
  kind: InlineCommentDraftKind,
  targetId: number,
  draft: string,
): void {
  try {
    const key = storageKey(kind, targetId)
    if (draft.trim() === '') {
      sessionStorage.removeItem(key)
      return
    }
    sessionStorage.setItem(key, draft)
  } catch {
    void 0
  }
}

export function clearInlineCommentDraft(kind: InlineCommentDraftKind, targetId: number): void {
  try {
    sessionStorage.removeItem(storageKey(kind, targetId))
  } catch {
    void 0
  }
}
