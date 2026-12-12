import type { ReactNode } from 'react'
import { useMemo } from 'react'

import type { YearRecapTheme } from '../../api/yearRecapTypes'
import { yearRecapThemeVars } from '../../lib/yearRecapTheme'

type YearRecapPageShellProps = {
  theme: YearRecapTheme
  deckPosters: string[]
  children: ReactNode
}

const FRAME_LAYOUT = [
  { top: '6%', left: '6%', rotate: -14, scale: 1.05 },
  { top: '14%', left: '78%', rotate: 11, scale: 0.92 },
  { top: '52%', left: '2%', rotate: 8, scale: 1.08 },
  { top: '48%', left: '82%', rotate: -9, scale: 0.88 },
  { top: '76%', left: '18%', rotate: -5, scale: 1 },
  { top: '72%', left: '68%', rotate: 16, scale: 0.9 },
] as const

function YearRecapDesktopBackdrop({ posters }: { posters: string[] }) {
  const urls = posters.slice(0, FRAME_LAYOUT.length)
  return (
    <div
      className="pointer-events-none absolute inset-0 overflow-hidden bg-(--filmony-void,#070a0f)"
      aria-hidden
    >
      <div
        className="absolute inset-0"
        style={{
          background:
            'radial-gradient(90% 70% at 15% 20%, color-mix(in srgb, var(--yr-accent) 28%, transparent), transparent 55%), radial-gradient(80% 60% at 88% 75%, color-mix(in srgb, var(--yr-accent-secondary, var(--yr-accent)) 22%, transparent), transparent 50%), radial-gradient(120% 80% at 50% 100%, color-mix(in srgb, var(--yr-accent) 12%, #070a0f), #070a0f)',
        }}
      />
      <div
        className="absolute inset-0 opacity-30"
        style={{
          backgroundImage: 'var(--yr-texture)',
          backgroundSize: 'var(--yr-texture-size)',
        }}
      />
      {urls.length > 0 ? (
        <div className="absolute inset-0 hidden sm:block">
          {urls.map((url, index) => {
            const layout = FRAME_LAYOUT[index % FRAME_LAYOUT.length]
            return (
              <div
                key={`${url}-${index}`}
                className="absolute w-[min(14vw,9.5rem)] overflow-hidden rounded-2xl opacity-[0.22] shadow-2xl yr-float-orb"
                style={{
                  top: layout.top,
                  left: layout.left,
                  aspectRatio: '2 / 3',
                  transform: `rotate(${layout.rotate}deg) scale(${layout.scale})`,
                  filter: 'blur(3px) saturate(1.1)',
                  animationDelay: `${index * 0.4}s`,
                  ['--yr-dx' as string]: index % 2 === 0 ? '8px' : '-6px',
                  ['--yr-dy' as string]: '-10px',
                }}
              >
                <img src={url} alt="" className="size-full object-cover" loading="lazy" />
              </div>
            )
          })}
        </div>
      ) : null}
      <div
        className="absolute inset-y-0 left-1/2 hidden w-[min(100%,28rem)] -translate-x-1/2 sm:block"
        style={{
          boxShadow:
            'inset 1px 0 0 color-mix(in srgb, white 6%, transparent), inset -1px 0 0 color-mix(in srgb, white 6%, transparent)',
        }}
      />
    </div>
  )
}

export function YearRecapPageShell({ theme, deckPosters, children }: YearRecapPageShellProps) {
  const themeVars = useMemo(() => yearRecapThemeVars(theme), [theme])
  return (
    <div className="relative min-h-dvh" style={themeVars}>
      <YearRecapDesktopBackdrop posters={deckPosters} />
      <div className="relative z-10 mx-auto min-h-dvh w-full max-w-md bg-(--filmony-void) shadow-[0_0_0_1px_color-mix(in_srgb,white_6%,transparent),0_24px_80px_rgba(0,0,0,0.55)] sm:my-0 sm:min-h-dvh">
        {children}
      </div>
    </div>
  )
}
