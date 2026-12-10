import { Button } from '@telegram-apps/telegram-ui'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { fetchAchievementComparison } from '../../api/achievementsApi'
import type { ComparedAchievement } from '../../api/achievementsTypes'
import { formatAchievementRarity } from '../../lib/achievementDisplay'

type AchievementCompareModalProps = {
  userId: string
}

function CompareSection({ title, items }: { title: string; items: ComparedAchievement[] }) {
  if (items.length === 0) {
    return null
  }
  return (
    <div className="mt-3">
      <p className="mb-1 text-[10px] font-semibold uppercase tracking-[0.18em] text-(--tgui--hint_color)">
        {title} · {items.length}
      </p>
      <ul className="divide-y divide-(--tgui--divider_color) rounded-xl border border-(--tgui--divider_color)">
        {items.map((item) => (
          <li key={item.slug} className="flex items-center justify-between gap-3 px-3 py-2">
            <span className="min-w-0 truncate text-sm text-(--tgui--text_color)">{item.title}</span>
            <span className="shrink-0 text-xs tabular-nums text-(--tgui--hint_color)">
              {formatAchievementRarity(item)}
            </span>
          </li>
        ))}
      </ul>
    </div>
  )
}

export function AchievementCompareModal({ userId }: AchievementCompareModalProps) {
  const [open, setOpen] = useState(false)
  const query = useQuery({
    queryKey: ['achievements', 'compare', userId],
    queryFn: () => fetchAchievementComparison(userId),
    enabled: open,
    staleTime: 60_000,
  })

  return (
    <>
      <Button
        mode="gray"
        size="s"
        className="mt-2"
        onClick={() => setOpen(true)}
      >
        Сравнить ачивки
      </Button>
      {open ? (
        <div
          className="fixed inset-0 z-50 flex items-end justify-center bg-black/50 p-3"
          onClick={() => setOpen(false)}
        >
          <div
            className="max-h-[80vh] w-full max-w-md overflow-y-auto rounded-2xl bg-(--tgui--bg_color) p-4"
            onClick={(e) => e.stopPropagation()}
          >
            <p className="text-base font-semibold text-(--tgui--text_color)">Сравнение ачивок</p>
            {query.isPending ? (
              <p className="mt-3 text-sm text-(--tgui--hint_color)">Загрузка…</p>
            ) : query.error != null ? (
              <p className="mt-3 text-sm text-(--tgui--destructive_text_color)">
                Не удалось загрузить сравнение
              </p>
            ) : (
              <>
                <CompareSection title="Общие" items={query.data?.shared ?? []} />
                <CompareSection title="Только у вас" items={query.data?.only_viewer ?? []} />
                <CompareSection title="Только у него" items={query.data?.only_target ?? []} />
              </>
            )}
            <button
              type="button"
              className="mt-4 w-full rounded-xl bg-(--tgui--secondary_bg_color) px-3 py-2.5 text-sm font-medium text-(--tgui--text_color)"
              onClick={() => setOpen(false)}
            >
              Закрыть
            </button>
          </div>
        </div>
      ) : null}
    </>
  )
}
