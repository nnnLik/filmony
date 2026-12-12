import { Button } from '@telegram-apps/telegram-ui'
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
    <div className="relative min-h-dvh overflow-hidden bg-black text-(--tgui--text_color)">
      <img
        src="/gate/pending.jpg"
        alt=""
        className="absolute inset-0 size-full object-cover"
      />
      <div className="relative z-10 flex min-h-dvh flex-col justify-end px-4 pb-[calc(1.5rem+env(safe-area-inset-bottom,0px))] pt-8">
        {displayName ? (
          <p className="mb-3 text-center text-sm font-medium text-white drop-shadow-md">
            {displayName}
          </p>
        ) : null}
        {error != null ? (
          <p className="mb-3 text-center text-sm text-(--tgui--destructive_text_color) drop-shadow-sm">
            {error}
          </p>
        ) : null}
        <Button stretched size="l" disabled={busy} onClick={() => void handleRequestCool()}>
          {busy ? '…' : 'Я крутой'}
        </Button>
      </div>
      <MicroFunToast message={toastMessage} onDismiss={dismissToast} />
    </div>
  )
}