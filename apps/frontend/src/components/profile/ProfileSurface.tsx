import type { HTMLAttributes, ReactNode } from 'react'

import './ProfileSurface.css'

export type ProfileSurfaceElement = 'div' | 'section'

export type ProfileSurfaceProps = {
  children: ReactNode
  className?: string
  as?: ProfileSurfaceElement
  padded?: boolean
} & Omit<HTMLAttributes<HTMLElement>, 'children' | 'className'>

export function ProfileSurface({
  children,
  className = '',
  as = 'div',
  padded = true,
  ...rest
}: ProfileSurfaceProps) {
  const classNames = ['profile-surface', padded ? 'profile-surface--padded' : '', className]
    .filter((value) => value.length > 0)
    .join(' ')

  if (as === 'section') {
    return (
      <section className={classNames} {...rest}>
        {children}
      </section>
    )
  }

  return (
    <div className={classNames} {...rest}>
      {children}
    </div>
  )
}
