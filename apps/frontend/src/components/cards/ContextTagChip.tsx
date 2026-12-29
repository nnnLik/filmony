import { CloudMoon, Star, Users } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'

export type ContextTagChipKind = 'company' | 'mood_before' | 'mood_after'
export type ContextTagChipSize = 'sm' | 'md'

export type ContextTagChipProps = {
  kind: ContextTagChipKind
  label: string
  size?: ContextTagChipSize
  className?: string
}

const KIND_META: Record<
  ContextTagChipKind,
  { title: string; Icon: LucideIcon; surfaceClassName: string }
> = {
  company: {
    title: 'Кто смотрел',
    Icon: Users,
    surfaceClassName:
      'bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,var(--filmony-surface,#111b27))] text-(--tgui--text_color)',
  },
  mood_before: {
    title: 'Ожидание',
    Icon: CloudMoon,
    surfaceClassName:
      'bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_8%,var(--filmony-surface,#111b27))] text-(--tgui--hint_color)',
  },
  mood_after: {
    title: 'Итог',
    Icon: Star,
    surfaceClassName:
      'bg-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_14%,var(--filmony-surface,#111b27))] text-(--tgui--text_color)',
  },
}

const SIZE_CLASS: Record<ContextTagChipSize, { chip: string; iconPx: number }> = {
  sm: { chip: 'px-2 py-0.5 text-[10px]', iconPx: 12 },
  md: { chip: 'px-3 py-1.5 text-xs', iconPx: 14 },
}

export function ContextTagChip({
  kind,
  label,
  size = 'sm',
  className,
}: ContextTagChipProps) {
  const { title, Icon, surfaceClassName } = KIND_META[kind]
  const { chip, iconPx } = SIZE_CLASS[size]
  const ariaLabel = `${title}: ${label}`

  return (
    <span
      title={title}
      aria-label={ariaLabel}
      className={[
        'inline-flex max-w-full shrink-0 items-center gap-1 rounded-full font-medium leading-none',
        chip,
        surfaceClassName,
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      <Icon
        className="block shrink-0"
        size={iconPx}
        strokeWidth={1.75}
        aria-hidden
      />
      <span className="min-w-0 truncate">{label}</span>
    </span>
  )
}
