import { useEffect } from 'react'

type MicroFunToastProps = {
  message: string | null
  onDismiss: () => void
  durationMs?: number
  /** Optional inline actions rendered under the message (e.g. «Настроить» / «Отменить»). */
  actions?: Array<{ label: string; onClick: () => void }>
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

export function MicroFunToast({
  message,
  onDismiss,
  durationMs = 3000,
  actions,
}: MicroFunToastProps) {
  const reduceMotion = prefersReducedMotion()
  const hasActions = actions != null && actions.length > 0

  useEffect(() => {
    if (message == null) {
      return undefined
    }
    const timer = window.setTimeout(() => {
      onDismiss()
    }, durationMs)
    return () => {
      window.clearTimeout(timer)
    }
  }, [message, durationMs, onDismiss])

  if (message == null) {
    return null
  }

  return (
    <div
      role="status"
      aria-live="polite"
      className={`fixed inset-x-4 z-300 mx-auto max-w-md rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_96%,transparent)] px-4 py-3 text-center text-sm text-(--tgui--text_color) shadow-lg backdrop-blur-md ${hasActions ? 'pointer-events-auto' : 'pointer-events-none'} ${reduceMotion ? '' : 'motion-safe:animate-[filmony-detail-fade-in_0.2s_ease-out_both]'}`}
      style={{ bottom: 'calc(4.75rem + env(safe-area-inset-bottom, 0px))' }}
    >
      <p className="m-0">{message}</p>
      {hasActions ? (
        <div className="mt-2 flex items-center justify-center gap-4">
          {actions.map((action) => (
            <button
              key={action.label}
              type="button"
              onClick={action.onClick}
              className="rounded-lg px-2 py-1 text-sm font-semibold text-(--tgui--link_color) active:opacity-70"
            >
              {action.label}
            </button>
          ))}
        </div>
      ) : null}
    </div>
  )
}
