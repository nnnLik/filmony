import { Button } from '@telegram-apps/telegram-ui'
import { useCallback, useState } from 'react'

import { requestGateCool } from '../api/gateApi'

function showGateFeedback(message: string): void {
  try {
    window.Telegram?.WebApp?.showAlert?.(message)
  } catch {
    /* noop */
  }
}

export function GatePendingPage() {
  const [busy, setBusy] = useState(false)

  const handleRequestCool = useCallback(async () => {
    setBusy(true)
    try {
      await requestGateCool()
      showGateFeedback('Скоро проверим')
    } catch {
      showGateFeedback('Не удалось отправить. Попробуйте ещё раз.')
    } finally {
      setBusy(false)
    }
  }, [])

  return (
    <div className="filmony-gate-page flex min-h-dvh flex-col items-center justify-center gap-6 px-4 pb-[calc(1rem+env(safe-area-inset-bottom,0px))]">
      <img
        src="/gate/pending.jpg"
        alt=""
        className="w-full max-w-[min(100%,22.5rem)] rounded-2xl"
        draggable={false}
      />
      <Button
        size="m"
        disabled={busy}
        className="min-w-[11rem] max-w-[13.5rem]"
        onClick={() => void handleRequestCool()}
      >
        Я крутой
      </Button>
    </div>
  )
}