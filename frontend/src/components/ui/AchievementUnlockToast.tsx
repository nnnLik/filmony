import { useEffect, useState } from 'react'

import type { UnlockedAchievement } from '../../api/achievementsTypes'

const DISMISS_MS = 6000

type AchievementUnlockToastProps = {
  items: UnlockedAchievement[]
  onDismiss: () => void
}

export function AchievementUnlockToast({ items, onDismiss }: AchievementUnlockToastProps) {
  const [dismissedKey, setDismissedKey] = useState<string | null>(null)
  const batchKey = items.map((item) => item.slug).join('|')
  const visible = items.length > 0 && dismissedKey !== batchKey

  useEffect(() => {
    if (!visible) {
      return
    }
    const timer = window.setTimeout(() => {
      setDismissedKey(batchKey)
      onDismiss()
    }, DISMISS_MS)
    return () => window.clearTimeout(timer)
  }, [batchKey, onDismiss, visible])

  if (!visible) {
    return null
  }

  return (
    <div className="pointer-events-none fixed inset-x-0 top-3 z-50 flex justify-center px-3">
      <div className="pointer-events-auto w-full max-w-sm rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-4 py-3 shadow-lg">
        <p className="text-[10px] font-semibold uppercase tracking-[0.18em] text-(--tgui--hint_color)">
          Новая ачивка
        </p>
        <ul className="mt-1 space-y-1">
          {items.map((item) => (
            <li key={item.slug} className="text-sm font-medium text-(--tgui--text_color)">
              🏆 {item.title}
            </li>
          ))}
        </ul>
        <button
          type="button"
          className="mt-2 text-xs text-(--tgui--link_color)"
          onClick={() => {
            setDismissedKey(batchKey)
            onDismiss()
          }}
        >
          Скрыть
        </button>
      </div>
    </div>
  )
}
