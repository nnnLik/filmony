type FeedReasonBannerProps = {
  lines: string[]
  className?: string
}

export function FeedReasonBanner({ lines, className }: FeedReasonBannerProps) {
  const visible = lines.map((line) => line.trim()).filter((line) => line !== '')
  if (visible.length === 0) {
    return null
  }

  return (
    <div
      className={`rounded-xl border border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_22%,var(--tgui--divider_color))] bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_10%,var(--tgui--bg_color))] px-2.5 py-2 ${className ?? ''}`}
    >
      <div className="text-[10px] font-semibold tracking-wide text-(--tgui--hint_color) uppercase">
        Почему в ленте
      </div>
      <ul className="mt-1 space-y-0.5 text-[11px] leading-snug text-(--tgui--text_color)">
        {visible.map((line) => (
          <li key={line}>{line}</li>
        ))}
      </ul>
    </div>
  )
}
