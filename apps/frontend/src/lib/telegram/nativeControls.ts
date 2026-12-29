import { useEffect } from 'react'

export function getWebApp() {
  return window.Telegram?.WebApp ?? null
}

export function isNativeMainButtonAvailable(): boolean {
  try {
    return getWebApp()?.MainButton != null
  } catch {
    return false
  }
}

function canNavigateBack(): boolean {
  const state = window.history.state as { idx?: number } | null | undefined
  if (window.history.length > 1) {
    return true
  }
  if (typeof state?.idx === 'number' && state.idx > 0) {
    return true
  }
  return false
}

/** Telegram Mini App native back button; without `onBack`, navigates history when possible. */
export function useNativeBackButton(onBack?: () => void, enabled = true): void {
  useEffect(() => {
    const backButton = window.Telegram?.WebApp?.BackButton
    if (backButton == null) {
      return
    }

    if (!enabled) {
      try {
        backButton.hide()
      } catch {
        /* older client / outside Telegram */
      }
      return
    }

    const handler = () => {
      if (onBack) {
        onBack()
        return
      }
      if (canNavigateBack()) {
        window.history.back()
      }
    }

    try {
      backButton.onClick(handler)
      backButton.show()
    } catch {
      return
    }

    return () => {
      try {
        backButton.offClick(handler)
        backButton.hide()
      } catch {
        /* older client / outside Telegram */
      }
    }
  }, [enabled, onBack])
}

export type UseNativeMainButtonOptions = {
  text: string
  onClick: () => void
  enabled?: boolean
  loading?: boolean
}

/** Telegram Mini App native main button (text, visibility, progress, click). */
export function useNativeMainButton({
  text,
  onClick,
  enabled = true,
  loading = false,
}: UseNativeMainButtonOptions): void {
  useEffect(() => {
    const mainButton = window.Telegram?.WebApp?.MainButton
    if (mainButton == null) {
      return
    }

    const handler = () => {
      onClick()
    }

    try {
      mainButton.setText(text)
      mainButton.onClick(handler)
      if (loading) {
        mainButton.showProgress()
      } else {
        mainButton.hideProgress()
      }
      if (enabled) {
        mainButton.show()
      } else {
        mainButton.hide()
      }
    } catch {
      return
    }

    return () => {
      try {
        mainButton.offClick(handler)
        mainButton.hide()
        mainButton.hideProgress()
      } catch {
        /* older client / outside Telegram */
      }
    }
  }, [text, onClick, enabled, loading])
}
