import { useCallback } from 'react'

import {
  useDeveloperModeQuery,
  useFeatureFlagsQuery,
  useSetDeveloperModeMutation,
} from '../../hooks/useYearRecapQueries'

export function DeveloperSettingsSection() {
  const developerModeQuery = useDeveloperModeQuery()
  const featureFlagsQuery = useFeatureFlagsQuery()
  const mutation = useSetDeveloperModeMutation()

  const isDeveloper = developerModeQuery.data?.is_developer === true
  const enabled = developerModeQuery.data?.enabled === true

  const handleToggle = useCallback(() => {
    mutation.mutate(!enabled)
  }, [enabled, mutation])

  if (!isDeveloper) {
    return null
  }

  return (
    <section className="mt-6 rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3">
      <p className="text-sm font-semibold text-(--tgui--text_color)">Режим разработчика</p>
      <p className="mt-1 text-xs leading-relaxed text-(--tgui--hint_color)">
        Включает функции, которые ещё не доступны всем. Только для администраторов.
      </p>

      <button
        type="button"
        role="switch"
        aria-checked={enabled}
        aria-label="Режим разработчика"
        className={`mt-3 flex w-full items-center justify-between rounded-xl border px-3 py-2 text-sm ${
          enabled
            ? 'border-(--tgui--link_color) text-(--tgui--link_color)'
            : 'border-(--tgui--divider_color) text-(--tgui--hint_color)'
        }`}
        disabled={mutation.isPending}
        onClick={handleToggle}
      >
        <span>{enabled ? 'Включён' : 'Выключен'}</span>
        <span aria-hidden>{enabled ? '●' : '○'}</span>
      </button>

      {featureFlagsQuery.data != null ? (
        <ul className="mt-3 space-y-1 text-[11px] text-(--tgui--hint_color)">
          {Object.entries(featureFlagsQuery.data.flags).map(([flag, value]) => (
            <li key={flag} className="flex justify-between gap-2">
              <span className="truncate">{flag}</span>
              <span className={value ? 'text-(--tgui--link_color)' : ''}>
                {value ? 'on' : 'off'}
              </span>
            </li>
          ))}
        </ul>
      ) : null}

      {mutation.error != null ? (
        <p className="mt-2 text-xs text-(--tgui--destructive_text_color)">
          Не удалось изменить режим
        </p>
      ) : null}
    </section>
  )
}
