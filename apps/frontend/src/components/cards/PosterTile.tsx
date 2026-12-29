import type { CSSProperties, MouseEvent, ReactNode } from 'react'
import { Link, useNavigate } from 'react-router'

import { navigateWithViewTransition } from '../../lib/viewTransitionNavigate'

import { PosterImage } from '../ui/PosterImage'

export type PosterTileProps = {
  posterUrl: string | null
  title: string
  href?: string | null
  ariaLabel?: string
  overlay?: ReactNode
  footer?: ReactNode
  shellClassName?: string
  rounded?: 'lg' | 'xl'
  viewTransitionName?: string
}

const ROUNDED_CLASS = {
  lg: 'rounded-lg',
  xl: 'rounded-xl',
} as const

export function PosterTile({
  posterUrl,
  title,
  href,
  ariaLabel,
  overlay,
  footer,
  shellClassName = '',
  rounded = 'xl',
  viewTransitionName,
}: PosterTileProps) {
  const navigate = useNavigate()
  const roundedClass = ROUNDED_CLASS[rounded]
  const shellClass = `relative block overflow-hidden ${roundedClass} border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) ${shellClassName}`.trim()
  const posterStyle: CSSProperties | undefined =
    viewTransitionName != null && viewTransitionName !== ''
      ? { viewTransitionName }
      : undefined

  const posterInner = (
    <div className={`relative aspect-2/3 w-full ${footer == null ? '' : ''}`}>
      {posterUrl ? (
        <PosterImage src={posterUrl} alt={title} className="size-full h-full" style={posterStyle} />
      ) : (
        <div className="flex size-full items-center justify-center text-[11px] text-(--tgui--hint_color)">
          Нет постера
        </div>
      )}
      {overlay}
    </div>
  )

  const content = (
    <>
      {posterInner}
      {footer}
    </>
  )

  if (href != null && href !== '') {
    const handleClick = (event: MouseEvent<HTMLAnchorElement>) => {
      if (viewTransitionName == null || viewTransitionName === '') {
        return
      }
      if (event.defaultPrevented || event.button !== 0) {
        return
      }
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
        return
      }
      event.preventDefault()
      navigateWithViewTransition(navigate, href)
    }

    return (
      <Link
        to={href}
        className={`${shellClass} no-underline`}
        aria-label={ariaLabel ?? `Открыть «${title}»`}
        onClick={handleClick}
      >
        {content}
      </Link>
    )
  }

  return (
    <div className={shellClass} aria-label={ariaLabel}>
      {content}
    </div>
  )
}
