import { Button, IconButton } from '@telegram-apps/telegram-ui'
import { X } from 'lucide-react'
import { useMemo, useState } from 'react'
import { createPortal } from 'react-dom'

import type { CollectionFilmItem, CollectionSummary } from '../../api/collectionsTypes'
import {
  downloadCollectionTicketBlob,
  renderCollectionTicketBlob,
  shareCollectionTicket,
  shareCollectionTicketToTelegram,
} from '../../lib/collectionTicketImage'
import { FILMONY_MINT_FALLBACK } from '../../lib/filmPalette'

import { collectionHighlightPosition1Based } from '../../lib/collectionMilestones'

export type CollectionTicketSheetProps = {
  collection: CollectionSummary
  films: CollectionFilmItem[]
  onClose: () => void
}

export function CollectionTicketSheet({ collection, films, onClose }: CollectionTicketSheetProps) {
  const [busy, setBusy] = useState(false)
  const highlightPosition1Based = collectionHighlightPosition1Based(films)

  const ticketInput = useMemo(
    () => ({
      collectionTitle: collection.title,
      progress: collection.viewer_progress,
      highlightPosition1Based,
      accentColor: FILMONY_MINT_FALLBACK,
    }),
    [collection.title, collection.viewer_progress, highlightPosition1Based],
  )

  const handleNativeShare = async () => {
    setBusy(true)
    try {
      await shareCollectionTicket({ ...ticketInput, collectionSlug: collection.slug })
    } finally {
      setBusy(false)
    }
  }

  const handleSave = async () => {
    setBusy(true)
    try {
      const rendered = await renderCollectionTicketBlob(ticketInput)
      if (rendered != null) {
        downloadCollectionTicketBlob(rendered.blob, rendered.fileName)
      }
    } finally {
      setBusy(false)
    }
  }

  const handleTelegram = () => {
    shareCollectionTicketToTelegram(collection.slug, collection.title)
  }

  const canNativeShare =
    typeof navigator !== 'undefined' &&
    navigator.share != null &&
    (navigator.canShare == null || navigator.canShare({}) !== false)

  return createPortal(
    <div
      className="filmony-theme pointer-events-auto fixed inset-0 z-50 flex flex-col justify-end text-(--tgui--text_color)"
      aria-hidden={false}
    >
      <button
        type="button"
        className="absolute inset-0 bg-[color-mix(in_srgb,var(--filmony-ink)_72%,transparent)] opacity-100 transition-opacity duration-200"
        tabIndex={0}
        aria-label="Закрыть"
        onClick={onClose}
      />
      <div
        className="relative isolate z-10 mx-auto flex w-full max-w-md flex-col rounded-t-[22px] border border-(--tgui--divider_color) bg-(--tgui--tertiary_bg_color) shadow-[0_-16px_48px_rgba(0,0,0,0.5),inset_0_1px_0_rgba(255,255,255,0.06)] ring-1 ring-[color-mix(in_srgb,var(--filmony-mint)_14%,transparent)] motion-safe:animate-[filmony-detail-fade-in_0.2s_ease-out_both]"
        role="dialog"
        aria-modal="true"
        aria-labelledby="collection-ticket-sheet-title"
      >
        <div className="flex shrink-0 items-center justify-between gap-2 border-b border-[color-mix(in_srgb,var(--tgui--divider_color)_75%,transparent)] px-3 py-2.5">
          <h2
            id="collection-ticket-sheet-title"
            className="min-w-0 flex-1 truncate text-[16px] font-semibold tracking-tight text-(--tgui--text_color)"
          >
            Билет
          </h2>
          <IconButton mode="gray" size="s" onClick={onClose} aria-label="Закрыть">
            <X className="block size-5" strokeWidth={2} />
          </IconButton>
        </div>

        <div className="flex flex-col gap-2 bg-(--tgui--bg_color) p-3 pb-[max(12px,calc(10px+env(safe-area-inset-bottom)))]">
          <p className="px-1 text-sm text-(--tgui--hint_color)">
            Карточка с прогрессом коллекции — можно отправить друзьям или сохранить в галерею.
          </p>
          {canNativeShare ? (
            <Button mode="filled" stretched disabled={busy} onClick={() => void handleNativeShare()}>
              Поделиться
            </Button>
          ) : null}
          <Button mode="gray" stretched disabled={busy} onClick={() => void handleSave()}>
            Сохранить
          </Button>
          <Button mode="gray" stretched disabled={busy} onClick={handleTelegram}>
            Отправить в Telegram
          </Button>
        </div>
      </div>
    </div>,
    document.body,
  )
}
