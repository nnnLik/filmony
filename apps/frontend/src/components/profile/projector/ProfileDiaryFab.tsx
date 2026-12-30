import { CalendarDays } from 'lucide-react'

import { copy } from '../../../lib/copy/ru'

import './ProfileDiaryFab.css'

export type ProfileDiaryFabProps = {
  onOpen: () => void
  className?: string
}

export function ProfileDiaryFab({ onOpen, className = '' }: ProfileDiaryFabProps) {
  return (
    <button
      type="button"
      className={`profile-diary-fab ${className}`.trim()}
      aria-label={copy.profile.projector.diaryFabAria}
      onClick={onOpen}
    >
      <CalendarDays className="profile-diary-fab__icon" aria-hidden />
      <span>{copy.profile.projector.diaryOpen}</span>
    </button>
  )
}
