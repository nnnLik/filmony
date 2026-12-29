import { useState } from 'react'

import { useHorizontalWheelScroll } from '../../hooks/useHorizontalWheelScroll'

export type FilterChipItem = {
  id: string
  label: string
  selected?: boolean
  disabled?: boolean
  onClick: () => void
}

type FilterChipRowProps = {
  chips: FilterChipItem[]
  ariaLabel: string
  className?: string
}

const CHIP_BASE =
  'shrink-0 rounded-full border px-3 py-1.5 text-xs font-medium transition-[border-color,background,color,box-shadow] active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-45'

const CHIP_SELECTED =
  'border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_45%,var(--tgui--divider_color))] bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_22%,var(--tgui--bg_color))] text-(--tgui--text_color) shadow-[0_0_0_1px_color-mix(in_srgb,var(--filmony-mint,#5eead4)_35%,transparent)]'

const CHIP_IDLE =
  'border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) text-(--tgui--hint_color) motion-safe:hover:border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_28%,var(--tgui--divider_color))] motion-safe:hover:text-(--tgui--text_color)'

export function FilterChipRow({ chips, ariaLabel, className }: FilterChipRowProps) {
  const [rowEl, setRowEl] = useState<HTMLDivElement | null>(null)
  useHorizontalWheelScroll(rowEl)

  if (chips.length === 0) {
    return null
  }

  return (
    <div
      ref={setRowEl}
      className={`flex w-full max-w-full min-w-0 scrollbar-none gap-2 overflow-x-auto overscroll-x-contain pb-0.5 [-ms-overflow-style:none] [&::-webkit-scrollbar]:hidden ${className ?? ''}`}
      role="toolbar"
      aria-label={ariaLabel}
    >
      {chips.map((chip) => {
        const selected = chip.selected === true
        return (
          <button
            key={chip.id}
            type="button"
            disabled={chip.disabled}
            aria-pressed={selected}
            onClick={chip.onClick}
            className={`${CHIP_BASE} ${selected ? CHIP_SELECTED : CHIP_IDLE}`}
          >
            {chip.label}
          </button>
        )
      })}
    </div>
  )
}
