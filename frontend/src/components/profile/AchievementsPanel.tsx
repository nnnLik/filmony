import { Section } from '@telegram-apps/telegram-ui'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { Link } from 'react-router'

import {
  fetchMyAchievements,
  shareAchievement,
  updateAchievementPins,
} from '../../api/achievementsApi'
import type { AchievementItem, MyAchievementsListResponse } from '../../api/achievementsTypes'
import { ApiError, formatApiDetail } from '../../api/client'
import {
  RARITY_TIER_CLASSES,
  RARITY_TIER_LABELS,
  formatAchievementProgress,
  formatAchievementRarity,
  groupAchievementsByFamily,
  isSoonToUnlock,
  pinnedSlugsFromAchievements,
  sortedAchievements,
} from '../../lib/achievementDisplay'
import { formatQueryError } from '../../lib/formatQueryError'
import { InlineLoadingState } from '../ui/InlineLoadingState'
import { ListErrorState } from '../ui/ListErrorState'

import { AchievementPinPicker } from './AchievementPinPicker'

const achievementsQueryKey = ['me', 'achievements'] as const

function RarityBadge({ item }: { item: AchievementItem }) {
  const tier = item.rarity_tier
  const className = tier != null ? RARITY_TIER_CLASSES[tier] : 'text-(--tgui--link_color)'
  return (
    <p className={`text-xs font-medium tabular-nums ${className}`}>
      {formatAchievementRarity(item)}
      {tier != null ? (
        <span className="ml-1 text-[10px] uppercase tracking-wide">
          {RARITY_TIER_LABELS[tier]}
        </span>
      ) : null}
    </p>
  )
}

function AchievementRow({
  item,
  onShare,
  shareBusy,
}: {
  item: AchievementItem
  onShare: (slug: string) => void
  shareBusy: boolean
}) {
  const progress = formatAchievementProgress(item)
  const soon = isSoonToUnlock(item)
  return (
    <li className="px-4 py-3">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-sm font-medium text-(--tgui--text_color)">{item.title}</p>
          {item.description ? (
            <p className="mt-1 text-xs text-(--tgui--hint_color)">{item.description}</p>
          ) : null}
          {!item.unlocked && progress != null ? (
            <div className="mt-1.5 flex items-center gap-2">
              <div className="h-1 w-24 overflow-hidden rounded-full bg-(--tgui--divider_color)">
                <div
                  className="h-full rounded-full bg-(--tgui--link_color)"
                  style={{ width: `${Math.min(item.progress_percent ?? 0, 100)}%` }}
                />
              </div>
              <span className="text-[11px] tabular-nums text-(--tgui--hint_color)">{progress}</span>
            </div>
          ) : null}
          {item.collection_slug ? (
            <Link
              to={`/collections/${encodeURIComponent(item.collection_slug)}`}
              className="mt-1 inline-block text-xs text-(--tgui--link_color) no-underline"
            >
              Открыть коллекцию
            </Link>
          ) : null}
          {item.unlocked ? (
            <button
              type="button"
              className="mt-1.5 text-xs text-(--tgui--link_color) disabled:opacity-60"
              disabled={shareBusy}
              onClick={() => onShare(item.slug)}
            >
              Поделиться в ленте
            </button>
          ) : null}
        </div>
        <div className="shrink-0 text-right">
          <RarityBadge item={item} />
          <p className="mt-0.5 text-[10px] uppercase tracking-wide text-(--tgui--hint_color)">
            {item.unlocked ? 'Получено' : soon ? 'Скоро откроется' : 'Заблокировано'}
          </p>
        </div>
      </div>
    </li>
  )
}

type AchievementsPanelProps = {
  className?: string
}

export function AchievementsPanel({ className }: AchievementsPanelProps) {
  const queryClient = useQueryClient()
  const query = useQuery<MyAchievementsListResponse, Error>({
    queryKey: achievementsQueryKey,
    queryFn: fetchMyAchievements,
    staleTime: 60_000,
  })

  const items = useMemo(
    () => sortedAchievements(query.data?.items ?? []),
    [query.data?.items],
  )
  const initialPinned = useMemo(() => pinnedSlugsFromAchievements(items), [items])
  const [draftPins, setDraftPins] = useState<string[] | null>(null)
  const selectedSlugs = draftPins ?? initialPinned
  const [saveError, setSaveError] = useState<string | null>(null)
  const [shareMessage, setShareMessage] = useState<string | null>(null)

  const pinMutation = useMutation({
    mutationFn: updateAchievementPins,
    onSuccess: async () => {
      setSaveError(null)
      setDraftPins(null)
      await queryClient.invalidateQueries({ queryKey: achievementsQueryKey })
      await queryClient.invalidateQueries({ queryKey: ['profile'] })
    },
    onError: (error: Error) => {
      setSaveError(
        error instanceof ApiError ? formatApiDetail(error.detail) : error.message,
      )
    },
  })

  const shareMutation = useMutation({
    mutationFn: shareAchievement,
    onSuccess: async () => {
      setShareMessage('Ачивка опубликована в ленте')
      await queryClient.invalidateQueries({ queryKey: ['feed'] })
    },
    onError: (error: Error) => {
      setShareMessage(
        error instanceof ApiError ? formatApiDetail(error.detail) : error.message,
      )
    },
  })

  const pinsDirty =
    draftPins != null &&
    (draftPins.length !== initialPinned.length ||
      draftPins.some((slug, index) => slug !== initialPinned[index]))

  if (query.isPending) {
    return (
      <div className={className}>
        <InlineLoadingState message="Загрузка достижений…" />
      </div>
    )
  }

  const errorMessage = formatQueryError(query.error, 'Не удалось загрузить достижения')
  if (errorMessage != null) {
    return (
      <div className={className}>
        <ListErrorState
          message={errorMessage}
          onRetry={() => {
            void query.refetch()
          }}
        />
      </div>
    )
  }

  const families = groupAchievementsByFamily(items)

  return (
    <div className={className}>
      <AchievementPinPicker
        items={items}
        selectedSlugs={selectedSlugs}
        busy={pinMutation.isPending}
        onChange={(slugs) => {
          setDraftPins(slugs)
          setSaveError(null)
        }}
      />

      {pinsDirty ? (
        <div className="mt-3 flex flex-col gap-2 px-4">
          {saveError != null ? (
            <p className="text-center text-sm text-(--tgui--destructive_text_color)">{saveError}</p>
          ) : null}
          <button
            type="button"
            className="rounded-xl bg-(--tgui--button_color) px-4 py-2.5 text-sm font-medium text-(--tgui--button_text_color) disabled:opacity-60"
            disabled={pinMutation.isPending}
            onClick={() => {
              void pinMutation.mutate(selectedSlugs)
            }}
          >
            {pinMutation.isPending ? 'Сохранение…' : 'Сохранить закрепления'}
          </button>
        </div>
      ) : null}

      {shareMessage != null ? (
        <p className="mt-3 px-4 text-center text-sm text-(--tgui--hint_color)">{shareMessage}</p>
      ) : null}

      <Section header="Все достижения" className="mt-4">
        {items.length === 0 ? (
          <p className="px-4 py-3 text-sm text-(--tgui--hint_color)">
            Каталог достижений пока пуст.
          </p>
        ) : (
          <div className="divide-y divide-(--tgui--divider_color)">
            {[...families.entries()].map(([family, familyItems]) => (
              <div key={family}>
                <p className="px-4 pt-3 pb-1 text-[10px] font-semibold uppercase tracking-[0.18em] text-(--tgui--hint_color)">
                  {familyItems[0]?.family_slug ?? family}
                </p>
                <ul className="divide-y divide-(--tgui--divider_color)">
                  {familyItems.map((item) => (
                    <AchievementRow
                      key={item.slug}
                      item={item}
                      shareBusy={shareMutation.isPending}
                      onShare={(slug) => {
                        setShareMessage(null)
                        void shareMutation.mutate(slug)
                      }}
                    />
                  ))}
                </ul>
              </div>
            ))}
          </div>
        )}
      </Section>
    </div>
  )
}
