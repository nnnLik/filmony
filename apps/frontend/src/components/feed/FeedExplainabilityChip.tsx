import type { FeedPostInFeed } from '../../api/feedInFeedTypes'
import type { FeedMovieCard } from '../../api/profileTypes'
import { feedCardSourceBadge } from './feedCardUtils'
import { feedPostSourceBadge } from './feedPostSourceBadge'
import {
  feedMetaTagChipClassName,
  feedTagChipCardAccentClassName,
  feedTagChipPostAccentClassName,
} from './FeedMetaTagChip'

type FeedExplainabilityChipProps =
  | {
      variant: 'card'
      card: FeedMovieCard
      viewerUserId?: string | null
    }
  | {
      variant: 'post'
      post: FeedPostInFeed
      viewerUserId?: string | null
    }

function isOwnAuthor(authorUserId: string, viewerUserId: string | null | undefined): boolean {
  return viewerUserId != null && viewerUserId !== '' && authorUserId === viewerUserId
}

function feedSourceTitle(
  feedSource: FeedMovieCard['feed_source'],
  isOwn: boolean,
  variant: 'card' | 'post',
): string {
  if (isOwn) {
    return variant === 'card' ? 'Твоя карточка' : 'Твой пост в ленте'
  }
  switch (feedSource) {
    case 'subscriptions':
      return 'Из подписок'
    case 'subscribers':
      return 'Из подписчиков'
    case 'personal_affinity':
      return 'Похоже на ваши теги'
    case 'discovery':
      return 'Рекомендации'
    case 'feed_posts':
      return 'Текстовый пост в ленте'
    case 'own_cards':
      return 'Карточка автора в ленте'
    case 'global':
      return 'Публичная лента'
    default:
      return 'Источник в ленте'
  }
}

export function FeedExplainabilityChip(props: FeedExplainabilityChipProps) {
  const viewerUserId = props.viewerUserId ?? null
  const isCard = props.variant === 'card'
  const authorUserId = isCard ? props.card.user_id : props.post.user_id
  const feedSource = isCard ? props.card.feed_source : props.post.feed_source
  const isOwn = isOwnAuthor(authorUserId, viewerUserId)
  const label = isCard
    ? feedCardSourceBadge(props.card, viewerUserId)
    : feedPostSourceBadge(props.post, viewerUserId)
  if (label == null || label === '') {
    return null
  }
  const title = feedSourceTitle(feedSource, isOwn, props.variant)

  return (
    <span
      className={`${feedMetaTagChipClassName} ${isCard ? feedTagChipCardAccentClassName : feedTagChipPostAccentClassName}`}
      title={title}
    >
      {label}
    </span>
  )
}
