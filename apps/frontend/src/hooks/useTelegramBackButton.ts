import { isTMA } from '@telegram-apps/sdk'
import { useEffect } from 'react'

/** Shows Telegram Mini App back button and wires it to `onBack`. */
export function useTelegramBackButton(onBack: () => void, enabled = true): void {
  useEffect(() => {
    if (!enabled || !isTMA()) {
      return
    }
    const backButton = window.Telegram?.WebApp?.BackButton
    if (backButton == null) {
      return
    }

    const handler = () => {
      onBack()
    }

    backButton.onClick(handler)
    backButton.show()

    return () => {
      backButton.offClick(handler)
      backButton.hide()
    }
  }, [enabled, onBack])
}