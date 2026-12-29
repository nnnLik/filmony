import { useState, type CSSProperties } from 'react'

import './PosterImage.css'

export type PosterPalette = {
  primary?: string | null
  muted?: string | null
  dominant?: string | null
}

export type PosterImageProps = {
  src: string | null
  palette?: PosterPalette | null
  alt: string
  className?: string
  aspect?: string
  priority?: boolean
  style?: CSSProperties
}

function paletteGradient(palette: PosterPalette | null | undefined): string {
  const primary = palette?.primary ?? palette?.dominant
  const muted = palette?.muted
  if (primary != null && primary !== '' && muted != null && muted !== '') {
    return `linear-gradient(160deg, ${primary}, ${muted})`
  }
  if (primary != null && primary !== '') {
    return `linear-gradient(160deg, ${primary}, ${primary})`
  }
  return 'var(--tgui--secondary_bg_color)'
}

export function PosterImage({
  src,
  palette = null,
  alt,
  className,
  aspect = '2/3',
  priority = false,
  style,
}: PosterImageProps) {
  const [loaded, setLoaded] = useState(false)
  const [failed, setFailed] = useState(false)
  const showImage = src != null && src !== '' && !failed

  const mergedStyle = {
    aspectRatio: aspect,
    background: paletteGradient(palette),
    ...style,
  } as CSSProperties

  return (
    <div className={`poster-image ${className ?? ''}`} style={mergedStyle}>
      {showImage ? (
        <img
          src={src}
          alt={alt}
          loading={priority ? 'eager' : 'lazy'}
          decoding="async"
          className={`poster-image__img ${loaded ? 'poster-loaded' : ''}`}
          onLoad={() => setLoaded(true)}
          onError={() => setFailed(true)}
        />
      ) : (
        <span className="poster-image__alt">{alt}</span>
      )}
    </div>
  )
}
