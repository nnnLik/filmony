import { Button } from '@telegram-apps/telegram-ui'
import { useState } from 'react'

import { shareTasteprintPng } from '../../lib/tasteprint/exportPng'
import { generateTasteprintSvg, type TasteprintInput } from '../../lib/tasteprint/generate'
import { ProfileSurface } from './ProfileSurface'

export type TastePrintProps = {
  input: TasteprintInput
  nick: string
  className?: string
}

export function TastePrint({ input, nick, className = '' }: TastePrintProps) {
  const svgMarkup = generateTasteprintSvg(input)
  const [shareBusy, setShareBusy] = useState(false)

  const onShare = () => {
    if (shareBusy) {
      return
    }
    setShareBusy(true)
    void shareTasteprintPng(input, nick).finally(() => {
      setShareBusy(false)
    })
  }

  return (
    <ProfileSurface as="section" className={className} aria-label="Твой отпечаток вкуса">
      <p className="text-center text-sm font-medium text-(--tgui--text_color)">Твой отпечаток вкуса</p>
      <div
        className="mx-auto mt-3 size-40 overflow-hidden rounded-2xl [&>svg]:block [&>svg]:size-full"
        aria-hidden
        dangerouslySetInnerHTML={{ __html: svgMarkup }}
      />
      <div className="mt-3">
        <Button size="s" stretched disabled={shareBusy} onClick={onShare}>
          Поделиться
        </Button>
      </div>
    </ProfileSurface>
  )
}
