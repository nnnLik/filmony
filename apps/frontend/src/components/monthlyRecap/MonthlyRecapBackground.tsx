import { useMemo } from 'react'

const ORB_LAYOUT = [
  { top: '6%', left: '-10%', size: '50vw', opacity: 0.32 },
  { top: '40%', left: '70%', size: '42vw', opacity: 0.24 },
  { top: '66%', left: '8%', size: '36vw', opacity: 0.2 },
] as const

const GHOST_LAYOUT = [
  { top: '8%', left: '6%', rotate: '-10deg' },
  { top: '14%', left: '55%', rotate: '8deg' },
  { top: '50%', left: '-6%', rotate: '5deg' },
  { top: '48%', left: '68%', rotate: '-8deg' },
  { top: '72%', left: '28%', rotate: '-5deg' },
] as const

type MonthlyRecapBackgroundProps = {
  posterUrls: string[]
  reducedMotion: boolean
}

export function MonthlyRecapBackground({ posterUrls, reducedMotion }: MonthlyRecapBackgroundProps) {
  const posters = useMemo(() => posterUrls.filter(Boolean).slice(0, 6), [posterUrls])

  return (
    <div className="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden>
      {posters.map((url, index) => {
        const layout = GHOST_LAYOUT[index % GHOST_LAYOUT.length]
        return (
          <img
            key={`${url}-${index}`}
            src={url}
            alt=""
            className={`opacity-0.14 absolute w-[38vw] max-w-44 rounded-xl object-cover blur-2xl ${reducedMotion ? '' : 'mr-ghost-drift'}`}
            style={{
              top: layout.top,
              left: layout.left,
              rotate: layout.rotate,
              animationDelay: reducedMotion ? undefined : `${index * 0.8}s`,
            }}
          />
        )
      })}
      {ORB_LAYOUT.map((orb, index) => (
        <div
          key={index}
          className={`absolute rounded-full ${reducedMotion ? '' : 'mr-orb-float'}`}
          style={{
            top: orb.top,
            left: orb.left,
            width: orb.size,
            height: orb.size,
            opacity: orb.opacity,
            background: 'radial-gradient(circle, var(--mr-accent) 0%, transparent 70%)',
            animationDelay: reducedMotion ? undefined : `${index * 1.1}s`,
          }}
        />
      ))}
      <div
        className="absolute inset-0 opacity-25"
        style={{
          backgroundImage:
            'repeating-conic-gradient(color-mix(in srgb, var(--mr-accent) 6%, transparent) 0% 25%, transparent 0% 50%)',
          backgroundSize: '6px 6px',
        }}
      />
      <div
        className="absolute inset-0"
        style={{
          background:
            'radial-gradient(120% 80% at 50% 0%, color-mix(in srgb, var(--mr-accent) 14%, transparent) 0%, transparent 55%)',
        }}
      />
    </div>
  )
}
