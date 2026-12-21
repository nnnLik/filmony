import { Button, IconButton } from '@telegram-apps/telegram-ui'
import { X } from 'lucide-react'
import { createPortal } from 'react-dom'

export type DeleteConfirmSheetProps = {
  open: boolean
  title: string
  body: string
  busy?: boolean
  onClose: () => void
  onConfirm: () => void
}

export function DeleteConfirmSheet({
  open,
  title,
  body,
  busy = false,
  onClose,
  onConfirm,
}: DeleteConfirmSheetProps) {
  if (!open) {
    return null
  }

  return createPortal(
    <div
      className="filmony-theme pointer-events-auto fixed inset-0 z-50 flex flex-col justify-end text-(--tgui--text_color)"
      aria-hidden={false}
    >
      <button
        type="button"
        className="absolute inset-0 bg-[color-mix(in_srgb,var(--filmony-ink,#06090d)_72%,transparent)] opacity-100 transition-opacity duration-200"
        tabIndex={0}
        aria-label="Закрыть"
        onClick={onClose}
      />
      <div
        className="relative isolate z-10 mx-auto flex w-full max-w-md flex-col rounded-t-[22px] border border-(--tgui--divider_color) bg-(--tgui--tertiary_bg_color) shadow-[0_-16px_48px_rgba(0,0,0,0.5),inset_0_1px_0_rgba(255,255,255,0.06)] ring-1 ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)] motion-safe:animate-[filmony-detail-fade-in_0.2s_ease-out_both]"
        role="dialog"
        aria-modal="true"
        aria-labelledby="delete-confirm-sheet-title"
      >
        <div className="flex shrink-0 items-center justify-between gap-2 border-b border-[color-mix(in_srgb,var(--tgui--divider_color)_75%,transparent)] px-3 py-2.5">
          <h2
            id="delete-confirm-sheet-title"
            className="min-w-0 flex-1 truncate text-[16px] font-semibold tracking-tight text-(--tgui--text_color)"
          >
            {title}
          </h2>
          <IconButton mode="gray" size="s" onClick={onClose} aria-label="Закрыть" disabled={busy}>
            <X className="block size-5" strokeWidth={2} />
          </IconButton>
        </div>

        <div className="flex flex-col gap-3 bg-(--tgui--bg_color) p-3 pb-[max(12px,calc(10px+env(safe-area-inset-bottom)))]">
          <p className="text-sm leading-relaxed text-(--tgui--hint_color)">{body}</p>
          <Button
            stretched
            disabled={busy}
            className="bg-[color-mix(in_srgb,var(--tgui--destructive_text_color,#ef4444)_22%,var(--tgui--button_color))]! text-(--tgui--button_text_color)!"
            onClick={onConfirm}
          >
            {busy ? 'Удаляем…' : 'Удалить'}
          </Button>
          <Button mode="gray" stretched disabled={busy} onClick={onClose}>
            Отмена
          </Button>
        </div>
      </div>
    </div>,
    document.body,
  )
}
