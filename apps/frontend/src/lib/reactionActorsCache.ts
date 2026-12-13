import { getReactionActors, type UserReactionSetBody } from '../api/reactionApi'
import type { ReactionActor } from '../api/profileTypes'

type ActorTargetKind = UserReactionSetBody['target_kind']

function cacheKey(
  targetKind: ActorTargetKind,
  targetId: number,
  reactionTypeId: number,
): string {
  return `${targetKind}:${targetId}:${reactionTypeId}`
}

const cache = new Map<string, Promise<ReactionActor[]>>()

function normalizeActor(raw: ReactionActor): ReactionActor {
  const id = typeof raw.id === 'string' ? raw.id : String(raw.id)
  return { ...raw, id }
}

export function loadReactionActorsCached(
  targetKind: ActorTargetKind,
  targetId: number,
  reactionTypeId: number,
  limit = 25,
): Promise<ReactionActor[]> {
  const key = cacheKey(targetKind, targetId, reactionTypeId)
  const existing = cache.get(key)
  if (existing != null) return existing

  const pending = getReactionActors({ target_kind: targetKind, target_id: targetId, reaction_type_id: reactionTypeId, limit })
    .then((items) => items.map(normalizeActor))
    .catch((e) => {
      cache.delete(key)
      throw e
    })
  cache.set(key, pending)
  return pending
}

/** Drop cached actor lists for one reaction target (e.g. after toggle). */
export function invalidateReactionActorsForTarget(targetKind: ActorTargetKind, targetId: number): void {
  const prefix = `${targetKind}:${targetId}:`
  for (const key of cache.keys()) {
    if (key.startsWith(prefix)) cache.delete(key)
  }
}