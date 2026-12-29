import { AppRoot } from '@telegram-apps/telegram-ui'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { MyProfile } from '../../../../api/profileTypes'
import { ProfileProjectorHeader } from '../ProfileProjectorHeader'

vi.mock('../../OwnProfileAvatar', () => ({
  OwnProfileAvatar: () => <div data-testid="avatar" />,
}))

const profile = {
  id: 'u1',
  telegram_user_id: 1,
  username: 'ivan',
  first_name: 'Иван',
  last_name: 'Проектор',
  photo_url: null,
  language_code: 'ru',
  profile_slug: 'ivan',
  display_name: 'Иван Проектор',
  cards_count: 42,
  favorites_count: 4,
  watchlist_count: 1,
  friends_count: 0,
  followers_count: 0,
  following_count: 0,
} as MyProfile

describe('ProfileProjectorHeader', () => {
  afterEach(() => {
    cleanup()
  })

  it('shows reel name, films in release, share and settings', () => {
    render(
      <AppRoot appearance="dark">
        <ProfileProjectorHeader profile={profile} onShare={() => undefined} onSettings={() => undefined} />
      </AppRoot>,
    )

    expect(screen.getByRole('heading', { name: 'Иван Проектор' })).toBeInTheDocument()
    expect(screen.getByText('42 фильма в прокате')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Поделиться профилем' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Настройки профиля' })).toBeInTheDocument()
    expect(screen.queryByText('Оценено')).not.toBeInTheDocument()
  })
})
