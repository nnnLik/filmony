import { captureException } from '@sentry/react'
import { Button } from '@telegram-apps/telegram-ui'

/** Dev / one-off verify route — throws through the real SDK init path. */
export function SentryVerifyPage() {
  const testMessage = 'Sentry test error filmony-frontend verify'
  return (
    <div className="flex min-h-full flex-col items-center justify-center gap-4 p-6">
      <p className="text-center text-sm text-(--tgui--hint_color)">Отправка тестовой ошибки в Sentry</p>
      <Button
        stretched
        onClick={() => {
          captureException(new Error(testMessage))
        }}
      >
        Test Sentry Error
      </Button>
    </div>
  )
}