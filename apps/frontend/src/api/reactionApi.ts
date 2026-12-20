import type { ReactionActor, ReactionGroupedCatalog, ReactionSummary } from './profileTypes'

import { apiJson } from './client'

export type UserReactionSetBody = {
  target_kind:
    | 'movie_card'
    | 'movie_card_comment'
    | 'feed_post_comment'
    | 'feed_post'
    | 'media_news'
    | 'media_news_comment'
  target_id: number
  reaction_type_id: number
}

export type UserReactionSetResponse = {
  target_kind: string
  target_id: number
  reactions: ReactionSummary
}

export async function getReactionCatalog(): Promise<ReactionGroupedCatalog> {
  return apiJson<ReactionGroupedCatalog>('/api/reactions/catalog')
}

export async function setUserReaction(body: UserReactionSetBody): Promise<UserReactionSetResponse> {
  return apiJson<UserReactionSetResponse>('/api/reactions', {
    method: 'POST',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function getReactionActors(params: {
  target_kind: UserReactionSetBody['target_kind']
  target_id: number
  reaction_type_id: number
  limit?: number
}): Promise<ReactionActor[]> {
  const search = new URLSearchParams({
    target_kind: params.target_kind,
    target_id: String(params.target_id),
    reaction_type_id: String(params.reaction_type_id),
  })
  if (params.limit != null) search.set('limit', String(params.limit))
  const data = await apiJson<{ items?: ReactionActor[] }>(`/api/reactions/actors?${search}`)
  return Array.isArray(data.items) ? data.items : []
}
