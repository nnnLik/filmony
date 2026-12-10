import {
  hapticFeedbackImpactOccurred,
  hapticFeedbackNotificationOccurred,
  isTMA,
} from '@telegram-apps/sdk'

/** Один короткий «успех» в Telegram Mini App; вне TMA или без поддержки — no-op */
export function safeHapticSuccess(): void {
  if (!isTMA()) {
    return
  }
  try {
    hapticFeedbackNotificationOccurred.ifAvailable('success')
  } catch {
    /* старый клиент / SDK не инициализирован */
  }
}

export function safeHapticImpact(style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft' = 'light'): void {
  if (!isTMA()) {
    return
  }
  try {
    hapticFeedbackImpactOccurred.ifAvailable(style)
  } catch {
    /* старый клиент / SDK не инициализирован */
  }
}
