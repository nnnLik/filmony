import { ChevronDown } from 'lucide-react'
import { useMemo, useState } from 'react'

import type { ActivityDistributionItem } from '../../api/profileTypes'
import { clipHeatmapWindow } from '../../lib/activityHeatmapGrid'
import { formatQueryError } from '../../lib/formatQueryError'
import { useUserActivityHeatmapQuery } from '../../hooks/useUserActivityHeatmapQuery'
import { ListErrorState } from '../ui/ListErrorState'

import { ProfileActivityHeatmap } from './ProfileActivityHeatmap'

export type ProfileActivityHeatmapSectionProps = {
  userId: string
  onDaySelect: (isoDate: string) => void
  className?: string
}

function monthViewCount(
  activity: ActivityDistributionItem[],
  activityStart: string,
  activityEnd: string,
): number {
  const clipped = clipHeatmapWindow(activityStart, activityEnd)
  return activity.reduce(
    (acc, bucket) =>
      bucket.date >= clipped.start && bucket.date <= clipped.end ? acc + bucket.count : acc,
    0,
  )
}

export function ProfileActivityHeatmapSection({
  userId,
  onDaySelect,
  className,
}: ProfileActivityHeatmapSectionProps) {
  const [expanded, setExpanded] = useState(false)
  const heatmapQuery = useUserActivityHeatmapQuery(userId, null, {
    enabled: userId.trim() !== '',
  })
  const heatmap = heatmapQuery.data ?? null
  const loading = heatmapQuery.isPending && heatmap == null
  const activityLoading = heatmapQuery.isFetching && heatmap != null

  const monthCount = useMemo(() => {
    if (heatmap == null) return 0
    return monthViewCount(heatmap.activity_distribution, heatmap.activity_start, heatmap.activity_end)
  }, [heatmap])

  if (userId.trim() === '') {
    return null
  }

  const errorMessage =
    heatmap == null ? formatQueryError(heatmapQuery.error, 'Не удалось загрузить активность') : null
  if (errorMessage != null) {
    return (
      <div className={className}>
        <ListErrorState
          message={errorMessage}
          onRetry={() => {
            void heatmapQuery.refetch()
          }}
        />
      </div>
    )
  }

  if (loading && heatmap == null) {
    return (
      <div className={className}>
        <div className="rounded-xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) p-3 text-center">
          <p className="text-sm text-(--tgui--hint_color)">Загрузка активности…</p>
        </div>
      </div>
    )
  }

  if (heatmap == null) {
    return null
  }

  const summaryLabel =
    monthCount > 0 ? `${monthCount} просмотров за последний месяц` : 'Пока нет просмотров за месяц'

  return (
    <div className={className}>
      {!expanded ? (
        <button
          type="button"
          className="flex w-full items-center justify-between gap-3 rounded-xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-3.5 py-3 text-left transition active:opacity-90"
          onClick={() => setExpanded(true)}
          aria-expanded={false}
        >
          <div className="min-w-0">
            <p className="text-xs font-medium text-(--tgui--text_color)">Активность просмотров</p>
            <p className="mt-0.5 text-[11px] text-(--tgui--hint_color)">{summaryLabel}</p>
          </div>
          <ChevronDown className="block size-5 shrink-0 text-(--tgui--hint_color)" aria-hidden />
        </button>
      ) : (
        <div className="space-y-2">
          <button
            type="button"
            className="flex w-full items-center justify-between gap-2 rounded-lg px-1 py-0.5 text-left text-xs font-medium text-(--tgui--link_color)"
            onClick={() => setExpanded(false)}
            aria-expanded
          >
            <span>Свернуть активность</span>
            <ChevronDown className="block size-4 rotate-180" aria-hidden />
          </button>
          <ProfileActivityHeatmap
            activity={heatmap.activity_distribution}
            activityStart={heatmap.activity_start}
            activityEnd={heatmap.activity_end}
            loading={activityLoading}
            onDaySelect={onDaySelect}
          />
        </div>
      )}
    </div>
  )
}
