import type { ReactNode } from 'react'

import { Button } from '@telegram-apps/telegram-ui'

import { copy } from '../../../lib/copy/ru'
import { FilmonyBottomSheet } from '../../ui/FilmonyBottomSheet'

export type ProfileSettingsSheetProps = {
  open: boolean
  onClose: () => void
  onEditProfile: () => void
  onExportCsv: () => void
  exportBusy?: boolean
  exportErrorSlot?: ReactNode
  exportSuccessSlot?: ReactNode
}

export function ProfileSettingsSheet({
  open,
  onClose,
  onEditProfile,
  onExportCsv,
  exportBusy = false,
  exportErrorSlot,
  exportSuccessSlot,
}: ProfileSettingsSheetProps) {
  return (
    <FilmonyBottomSheet
      open={open}
      onClose={onClose}
      title={copy.profile.projector.settingsTitle}
      titleId="profile-settings-sheet-title"
      busy={exportBusy}
    >
      <div className="flex flex-col gap-2">
        <Button stretched mode="gray" onClick={onEditProfile}>
          {copy.profile.projector.editProfile}
        </Button>
        <Button stretched disabled={exportBusy} onClick={onExportCsv}>
          {exportBusy ? copy.profile.projector.exportBusy : copy.profile.projector.exportCsv}
        </Button>
        {exportSuccessSlot}
        {exportErrorSlot}
        <Button stretched mode="gray" onClick={onClose}>
          {copy.profile.projector.settingsClose}
        </Button>
      </div>
    </FilmonyBottomSheet>
  )
}
