import { Button } from '@telegram-apps/telegram-ui'

type ListErrorStateProps = {
  message: string
  onRetry?: () => void
}

export function ListErrorState({ message, onRetry }: ListErrorStateProps) {
  return (
    <div className="filmony-state filmony-state--error">
      <p className="text-[14px] text-(--filmony-muted)">{message}</p>
      {onRetry != null ? (
        <Button stretched className="mt-4" onClick={onRetry}>
          Повторить
        </Button>
      ) : null}
    </div>
  )
}
