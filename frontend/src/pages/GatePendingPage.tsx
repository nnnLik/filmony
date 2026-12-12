import { useCallback, useState } from 'react'

import { requestGateCool } from '../api/gateApi'
import { ApiError, formatApiDetail } from '../api/client'
import { MicroFunToast } from '../components/ui/MicroFunToast'

type GatePendingPageProps = {
  displayName?: string
}

export function GatePendingPage({ displayName }: GatePendingPageProps) {
  const [busy, setBusy] = useState(false)
  const [toastMessage, setToastMessage] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  const dismissToast = useCallback(() => {
    setToastMessage(null)
  }, [])

  const handleRequestCool = useCallback(async () => {
    setBusy(true)
    setError(null)
    try {
      await requestGateCool()
      setToastMessage('Скоро проверим')
    } catch (e: unknown) {
      setError(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось отправить запрос')
    } finally {
      setBusy(false)
    }
  }, [])

  return (
    <div className="filmony-gate-page relative flex min-h-dvh flex-col px-4 text-(--tgui--text_color)">
      <div className="filmony-gate-page__glow pointer-events-none absolute inset-0" aria-hidden />

      <div className="relative z-10 mx-auto flex w-full max-w-md flex-1 flex-col">
        <div className="min-h-[38vh] shrink-0" aria-hidden />
        <div className="flex flex-col items-center px-1">
          {displayName ? (
            <p className="mb-3 text-center text-sm font-medium text-(--tgui--hint_color)">{displayName}</p>
          ) : null}

          <div className="filmony-gate-hero w-full max-w-[min(100%,22.5rem)] animate-[filmony-detail-fade-in_0.45s_ease-out]">
            <div className="filmony-gate-hero__frame overflow-hidden rounded-2xl border border-(--tgui--divider) bg-(--tgui--secondary_bg_color) shadow-[0_20px_50px_-20px_rgba(0,0,0,0.65)]">
              <img
                src="/gate/pending.jpg"
                alt=""
                className="block w-full object-contain"
                draggable={false}
              />
            </div>
          </div>

          {error != null ? (
            <p className="mt-4 text-center text-sm text-(--tgui--destructive_text_color)">{error}</p>
          ) : null}
        </div>
        <div className="min-h-0 flex-1" aria-hidden />

        <div className="z-10 w-full shrink-0 pb-[calc(1.25rem+env(safe-area-inset-bottom,0px))] pt-4">
          <button
            type="button"
            className="filmony-gate-rainbow-btn group w-full disabled:opacity-60"
            disabled={busy}
            onClick={() => void handleRequestCool()}
          >
            <span className="filmony-gate-rainbow-btn__inner">
              <span className="filmony-gate-rainbow-btn__label">{busy ? 'Отправляем…' : 'Я крутой'}</span>
            </span>
          </button>
          <p className="mt-3 text-center text-xs text-(--tgui--hint_color)">
            Закрытая версия — вход только по приглашению
          </p>
        </div>
      </div>

      <MicroFunToast message={toastMessage} onDismiss={dismissToast} />
    </div>
  )
}