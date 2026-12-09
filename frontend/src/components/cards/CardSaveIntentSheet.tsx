import { Button, IconButton } from '@telegram-apps/telegram-ui'
import { X } from 'lucide-react'
import { createPortal } from 'react-dom'

export type CardSaveIntentSheetProps = {
  title: string
  posterUrl: string | null
  /** True when the viewer already has a rated card for this title. */
  hasRatedCard: boolean
  /** True when the title is already in the viewer's «Позже» list. */
  inWatchlist: boolean
  busy?: boolean
  onClose: () => void
  onRate: () => void
  onWatchLater: () => void
  onOpenPlanned?: () => void
  onRemoveFromWatchlist?: () => void
}

/**
 * Bottom sheet behind the «+» on a title card: two intents — rate it or save it for later.
 * Keeps the card action row from growing a seventh icon.
 */
export function CardSaveIntentSheet({
  title,
  posterUrl,
  hasRatedCard,
  inWatchlist,
  busy = false,
  onClose,
  onRate,
  onWatchLater,
  onOpenPlanned,
  onRemoveFromWatchlist,
}: CardSaveIntentSheetProps) {
  return createPortal(
    <div
      className="filmony-theme fixed inset-0 z-50 flex flex-col justify-end text-(--tgui--text_color) pointer-events-auto"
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
        className="relative z-10 isolate mx-auto flex w-full max-w-md flex-col rounded-t-[22px] border border-(--tgui--divider_color) bg-(--tgui--tertiary_bg_color) shadow-[0_-16px_48px_rgba(0,0,0,0.5),inset_0_1px_0_rgba(255,255,255,0.06)] motion-safe:animate-[filmony-detail-fade-in_0.2s_ease-out_both] ring-1 ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)]"
        role="dialog"
        aria-modal="true"
        aria-labelledby="card-save-intent-sheet-title"
      >
        <div className="flex shrink-0 items-center justify-between gap-2 border-b border-[color-mix(in_srgb,var(--tgui--divider_color)_75%,transparent)] px-3 py-2.5">
          <h2
            id="card-save-intent-sheet-title"
            className="min-w-0 flex-1 truncate text-[16px] font-semibold tracking-tight text-(--tgui--text_color)"
          >
            Что сделать с тайтлом
          </h2>
          <IconButton mode="gray" size="s" onClick={onClose} aria-label="Закрыть" disabled={busy}>
            <X className="block size-5" strokeWidth={2} />
          </IconButton>
        </div>

        <div className="flex flex-col gap-3 bg-(--tgui--bg_color) p-3 pb-[max(12px,calc(10px+env(safe-area-inset-bottom)))]">
          <div className="flex gap-3 rounded-xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) p-3">
            <div className="h-20 w-14 shrink-0 overflow-hidden rounded-lg bg-(--tgui--bg_color)">
              {posterUrl ? (
                <img src={posterUrl} alt="" className="h-full w-full object-cover" />
              ) : (
                <div className="flex h-full w-full items-center justify-center px-1 text-center text-[10px] text-(--tgui--hint_color)">
                  Нет обложки
                </div>
              )}
            </div>
            <p className="min-w-0 flex-1 self-center text-sm font-semibold text-(--tgui--text_color)">
              {title}
            </p>
          </div>

          {hasRatedCard ? (
            <p className="px-1 text-xs text-(--tgui--hint_color)">
              У вас уже есть оценённая карточка для этой темы.
            </p>
          ) : (
            <>
              <Button stretched disabled={busy} onClick={onRate}>
                Оценить
              </Button>
              <p className="px-1 text-xs text-(--tgui--hint_color)">
                Создать карточку с оценкой, полкой и заметкой
              </p>
            </>
          )}

          {inWatchlist ? (
            <>
              {onOpenPlanned != null ? (
                <Button mode="gray" stretched disabled={busy} onClick={onOpenPlanned}>
                  Открыть в «Позже»
                </Button>
              ) : null}
              {onRemoveFromWatchlist != null ? (
                <Button mode="plain" stretched disabled={busy} onClick={onRemoveFromWatchlist}>
                  {busy ? 'Убираем…' : 'Убрать из «Позже»'}
                </Button>
              ) : null}
            </>
          ) : (
            <>
              <Button mode="gray" stretched disabled={busy} onClick={onWatchLater}>
                {busy ? 'Добавляем…' : 'Посмотреть позже'}
              </Button>
              <p className="px-1 text-xs text-(--tgui--hint_color)">
                Сохранить в «Позже» без оценки — настроить можно потом
              </p>
            </>
          )}
        </div>
      </div>
    </div>,
    document.body,
  )
}
