import { Button } from '@telegram-apps/telegram-ui'
import type { ReactNode } from 'react'
import { Link } from 'react-router'

import './states.css'

export type EmptyStateAction = {
  label: string
  onClick?: () => void
  href?: string
}

export type EmptyStateProps = {
  title: string
  description?: string
  action?: EmptyStateAction
  icon?: ReactNode
  className?: string
}

function EmptyStateActionButton({ action }: { action: EmptyStateAction }) {
  if (action.href != null) {
    return (
      <Link to={action.href} className="no-underline">
        <Button stretched onClick={action.onClick}>
          {action.label}
        </Button>
      </Link>
    )
  }
  return (
    <Button stretched onClick={action.onClick}>
      {action.label}
    </Button>
  )
}

export function EmptyState({ title, description, action, icon, className }: EmptyStateProps) {
  return (
    <div className={`filmony-ui-state filmony-ui-state--empty ${className ?? ''}`}>
      {icon != null ? <div className="filmony-ui-state__icon">{icon}</div> : null}
      <h2 className="filmony-ui-state__title">{title}</h2>
      {description != null && description !== '' ? (
        <p className="filmony-ui-state__description">{description}</p>
      ) : null}
      {action != null ? (
        <div className="filmony-ui-state__action">
          <EmptyStateActionButton action={action} />
        </div>
      ) : null}
    </div>
  )
}
