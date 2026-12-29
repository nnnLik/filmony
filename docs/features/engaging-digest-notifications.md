# Engaging Digest Notifications

**REMOVED (2026-12):** Rich copy patterns for subscribed-activity digest items lived only in the **weekly** personal digest friends block. The standalone 6-hour Telegram pipeline (`tasks.telegram_engagement.send_subscribed_activity_digests`) was removed earlier; candidate collection and templates were reused in that weekly block until phase 2 retired weekly digest entirely.

There is no friends-activity block in the **monthly** personal digest. Monthly product behavior is documented in [monthly-recap.md](monthly-recap.md) and [monthly-digest-only-phase2.md](monthly-digest-only-phase2.md).

## Historical behavior (weekly digest only)

When friends-activity items were rendered in the weekly digest, the builder computed window stats from the scored candidate pool, picked a deterministic intro (seed: recipient + window start), and rendered kind-specific templates for user cards, high ratings, feed posts, and author summaries. `CollectSubscribedActivityDigestCandidatesService` and `BuildPersonalDigestFriendsSectionService` implemented that path; both are gone with weekly digest removal.

## Related

- Monthly recap: [monthly-recap.md](./monthly-recap.md)
- Base digest feature (historical): [subscribed-activity-telegram-digest.md](./subscribed-activity-telegram-digest.md)
