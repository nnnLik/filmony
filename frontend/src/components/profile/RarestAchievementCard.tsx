import { Section } from '@telegram-apps/telegram-ui'

import type { RarestAchievement } from '../../api/achievementsTypes'
import { RARITY_TIER_CLASSES, RARITY_TIER_LABELS, formatAchievementRarity } from '../../lib/achievementDisplay'

type RarestAchievementCardProps = {
  item: RarestAchievement | null
  className?: string
}

export function RarestAchievementCard({ item, className }: RarestAchievementCardProps) {
  if (item == null) {
    return null
  }

  return (
    <div className={className}>
      <Section header="Редчайшая ачивка">
        <div className="px-4 py-3">
          <div className="flex items-start justify-between gap-3">
            <div className="min-w-0">
              <p className="text-sm font-medium text-(--tgui--text_color)">{item.title}</p>
              {item.description ? (
                <p className="mt-1 text-xs text-(--tgui--hint_color)">{item.description}</p>
              ) : null}
            </div>
            <div className="shrink-0 text-right">
              <p
                className={`text-xs font-medium tabular-nums ${
                  item.rarity_tier != null
                    ? RARITY_TIER_CLASSES[item.rarity_tier]
                    : 'text-(--tgui--link_color)'
                }`}
              >
                {formatAchievementRarity(item)}
              </p>
              {item.rarity_tier != null ? (
                <p className="mt-0.5 text-[10px] uppercase tracking-wide text-(--tgui--hint_color)">
                  {RARITY_TIER_LABELS[item.rarity_tier]}
                </p>
              ) : null}
            </div>
          </div>
        </div>
      </Section>
    </div>
  )
}
