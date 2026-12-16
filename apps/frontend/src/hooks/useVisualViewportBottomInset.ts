import { useEffect, useState } from 'react'

/** Extra bottom padding when the on-screen keyboard shrinks the visual viewport. */
export function useVisualViewportBottomInset(): number {
  const [inset, setInset] = useState(0)

  useEffect(() => {
    const vv = window.visualViewport
    if (vv == null) {
      return
    }

    const update = () => {
      const gap = Math.max(0, window.innerHeight - vv.height - vv.offsetTop)
      setInset(Math.round(gap))
    }

    vv.addEventListener('resize', update)
    vv.addEventListener('scroll', update)
    update()

    return () => {
      vv.removeEventListener('resize', update)
      vv.removeEventListener('scroll', update)
    }
  }, [])

  return inset
}