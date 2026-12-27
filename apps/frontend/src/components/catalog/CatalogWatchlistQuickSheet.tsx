import { Button, IconButton } from '@telegram-apps/telegram-ui'
import { X } from 'lucide-react'
import { createPortal } from 'react-dom'

type CatalogWatchlistQuickSheetProps = {
  title: string
  busy?: boolean
  onClose: () => void
  onConfirm: () => void
}

export function CatalogWatchlistQuickSheet({
  title,
  busy = false,
  onClose,
  onConfirm,
}: CatalogWatchlistQuickSheetProps) {
  return createPortal(
    <div className="filmony-theme pointer-events-auto fixed inset-0 z-50 flex flex-col justify-end text-(--tgui--text_color)">
      <button
        type="button"
        className="absolute inset-0 bg-black/45"
        aria-label="Закрыть"
        onClick={onClose}
      />
      <div className="relative rounded-t-2xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-4 pt-3 pb-6">
        <div className="mx-auto mb-3 h-1 w-10 rounded-full bg-(--tgui--divider_color)" aria-hidden />
        <div className="mb-3 flex items-start gap-2">
          <div className="min-w-0 flex-1">
            <p className="text-sm font-semibold">Добавить в «Позже»</p>
            <p className="mt-1 line-clamp-2 text-sm text-(--tgui--hint_color)">{title}</p>
          </div>
          <IconButton size="s" mode="plain" aria-label="Закрыть" onClick={onClose}>
            <X className="block size-[18px]" aria-hidden />
          </IconButton>
        </div>
        <Button stretched disabled={busy} onClick={() => onConfirm()}>
          {busy ? 'Добавляем…' : 'В позже'}
        </Button>
      </div>
    </div>,
    document.body,
  )
}
