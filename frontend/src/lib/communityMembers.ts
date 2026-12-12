import { listCommunityMembers } from '../api/searchApi'
import type { SubscriptionListItem } from '../api/profileTypes'

export const communityMembersQueryKey = ['communityMembers'] as const

/** All community members except the viewer, for pickers that still use subscription list shapes. */
export async function loadCommunityMembers(): Promise<SubscriptionListItem[]> {
  const { items } = await listCommunityMembers()
  return items.map(
    (user): SubscriptionListItem => ({
      id: user.id,
      profile_slug: user.profile_slug,
      username: user.username,
      first_name: null,
      last_name: null,
      photo_url: user.photo_url,
      display_name: user.display_name,
      relation_type: 'following',
    }),
  )
}