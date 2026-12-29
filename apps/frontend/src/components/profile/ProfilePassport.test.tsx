import { AppRoot } from '@telegram-apps/telegram-ui'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { MyProfile } from '../../api/profileTypes'
import { ProfilePassport } from './ProfilePassport'

vi.mock('./OwnProfileAvatar', () => ({
  OwnProfileAvatar: ({ acronym, size }: { acronym: string; size: number }) => (
    <div data-testid="own-profile-avatar" data-size={size}>
      {acronym}
    </div>
  ),
}))

const profile: MyProfile = {
  id: 'user-42',
  telegram_user_id: 42,
  username: 'kino',
  first_name: 'Иван',
  last_name: 'Петров',
  photo_url: null,
  language_code: 'ru',
  profile_slug: 'ivan_kino',
  display_name: 'Иван Петров',
  cards_count: 12,
  favorites_count: 3,
  watchlist_count: 7,
  friends_count: 0,
  followers_count: 0,
  following_count: 0,
}

function renderPassport(overrides: Partial<MyProfile> = {}, favoriteStripItems?: []) {
  return render(
    <AppRoot appearance="dark">
      <ProfilePassport
        profile={{ ...profile, ...overrides }}
        favoriteStripItems={favoriteStripItems}
        onOpenCredits={() => undefined}
      />
    </AppRoot>,
  )
}

describe('ProfilePassport', () => {
  afterEach(() => {
    cleanup()
  })

  it('renders display name and profile nick', () => {
    renderPassport()

    expect(screen.getByText('Иван Петров')).toBeInTheDocument()
    expect(screen.getByText('@ivan_kino')).toBeInTheDocument()
  })

  it('renders the three library counts', () => {
    renderPassport()

    expect(screen.getByText('Оценено')).toBeInTheDocument()
    expect(screen.getByText('12')).toBeInTheDocument()
    expect(screen.getByText('Позже')).toBeInTheDocument()
    expect(screen.getByText('7')).toBeInTheDocument()
    expect(screen.getByText('Любимые')).toBeInTheDocument()
    expect(screen.getByText('3')).toBeInTheDocument()
  })

  it('does not crash without a film palette', () => {
    expect(() => {
      renderPassport({}, [])
    }).not.toThrow()
    expect(screen.getByText('Иван Петров')).toBeInTheDocument()
  })

  it('does not crash without a join date and omits the Filmony since line', () => {
    expect(() => {
      renderPassport()
    }).not.toThrow()
    expect(screen.queryByText(/В Filmony с/)).not.toBeInTheDocument()
  })
})
