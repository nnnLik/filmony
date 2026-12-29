import { Button, Input, Section, Title } from '@telegram-apps/telegram-ui'
import { type ChangeEvent, type FormEvent, useEffect, useMemo, useState } from 'react'
import { Link, useNavigate } from 'react-router'

import { ApiError, formatApiDetail } from '../api/client'
import { postNotificationPing } from '../api/notificationApi'
import { getMyProfile, getMyTasteDuelSetting, patchMyProfile, patchMyTasteDuelSetting } from '../api/profileApi'
import type { MyProfile, PublicProfile } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import { DeveloperSettingsSection } from '../components/profile/DeveloperSettingsSection'
import { OwnProfileAvatar } from '../components/profile/OwnProfileAvatar'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { displayNameFromProfile, profileInitials } from '../lib/profileDisplay'
import {
  isTelegramChatUnavailableDetail,
  notificationFailureMessage,
  openTelegramDeepLink,
  telegramBotOpenUrl,
} from '../lib/telegramNotificationError'
import { readMyProfileBundleCache, writeMyProfileBundleCache } from '../lib/myProfileBundleCache'

function toPublicShape(p: MyProfile): PublicProfile {
  return {
    id: p.id,
    profile_slug: p.profile_slug,
    username: p.username,
    first_name: p.first_name,
    last_name: p.last_name,
    photo_url: p.photo_url,
    display_name: p.display_name,
    cards_count: p.cards_count,
    favorites_count: p.favorites_count,
    watchlist_count: p.watchlist_count,
    friends_count: p.friends_count,
    followers_count: p.followers_count,
    following_count: p.following_count,
  }
}

export function ProfileEditPage() {
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const cached = useMemo(() => readMyProfileBundleCache(), [])

  const [profile, setProfile] = useState<MyProfile | null>(() => cached?.profile ?? null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<string | null>(null)

  const [displayName, setDisplayName] = useState(() => cached?.profile.display_name ?? '')
  const [tasteDuelEnabled, setTasteDuelEnabled] = useState(false)
  const [tasteDuelBusy, setTasteDuelBusy] = useState(false)
  const [tasteDuelError, setTasteDuelError] = useState<string | null>(null)

  const [pingBusy, setPingBusy] = useState(false)
  const [pingOk, setPingOk] = useState<string | null>(null)
  const [pingTelegramErr, setPingTelegramErr] = useState<{
    message: string
    botUsername: string | null
  } | null>(null)
  const [pingGenericErr, setPingGenericErr] = useState<string | null>(null)

  useEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    let alive = true
    void (async () => {
      try {
        const p = await getMyProfile()
        if (!alive) {
          return
        }
        setProfile(p)
        setDisplayName(p.display_name ?? '')
        setLoadError(null)
      } catch (e) {
        if (!alive) {
          return
        }
        if (e instanceof ApiError) {
          setLoadError(formatApiDetail(e.detail))
        } else {
          setLoadError(e instanceof Error ? e.message : 'Ошибка загрузки')
        }
      }
    })()
    return () => {
      alive = false
    }
  }, [auth.kind])

  useEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    let alive = true
    void (async () => {
      try {
        const setting = await getMyTasteDuelSetting()
        if (!alive) {
          return
        }
        setTasteDuelEnabled(setting.enabled === true)
        setTasteDuelError(null)
      } catch (e) {
        if (!alive) {
          return
        }
        if (e instanceof ApiError) {
          setTasteDuelError(formatApiDetail(e.detail))
        } else {
          setTasteDuelError(e instanceof Error ? e.message : 'Не удалось загрузить настройку')
        }
      }
    })()
    return () => {
      alive = false
    }
  }, [auth.kind])

  async function saveProfile() {
    if (profile == null) {
      return
    }
    setSaveError(null)
    setSaving(true)
    try {
      await patchMyProfile({
        display_name: displayName.trim() || null,
      })
      const next = await getMyProfile()
      setProfile(next)
      const bundle = readMyProfileBundleCache()
      writeMyProfileBundleCache(next, bundle?.cards ?? null)
      void navigate('/profile')
    } catch (err) {
      if (err instanceof ApiError) {
        setSaveError(formatApiDetail(err.detail))
      } else {
        setSaveError(err instanceof Error ? err.message : 'Не удалось сохранить')
      }
    } finally {
      setSaving(false)
    }
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    void saveProfile()
  }

  async function toggleTasteDuel() {
    if (tasteDuelBusy) {
      return
    }
    const next = !tasteDuelEnabled
    setTasteDuelBusy(true)
    setTasteDuelError(null)
    setTasteDuelEnabled(next)
    try {
      const saved = await patchMyTasteDuelSetting({ enabled: next })
      setTasteDuelEnabled(saved.enabled === true)
    } catch (e) {
      setTasteDuelEnabled(!next)
      if (e instanceof ApiError) {
        setTasteDuelError(formatApiDetail(e.detail))
      } else {
        setTasteDuelError(e instanceof Error ? e.message : 'Не удалось изменить настройку')
      }
    } finally {
      setTasteDuelBusy(false)
    }
  }

  async function runNotificationPing() {
    setPingBusy(true)
    setPingOk(null)
    setPingTelegramErr(null)
    setPingGenericErr(null)
    try {
      await postNotificationPing()
      setPingOk('Сообщение отправлено — загляните в чат с ботом Filmony.')
    } catch (e) {
      if (e instanceof ApiError) {
        if (isTelegramChatUnavailableDetail(e.detail)) {
          setPingTelegramErr({
            message: e.detail.message,
            botUsername: e.detail.bot_username ?? null,
          })
        } else {
          setPingGenericErr(notificationFailureMessage(e.detail))
        }
      } else {
        setPingGenericErr(e instanceof Error ? e.message : 'Не удалось отправить')
      }
    } finally {
      setPingBusy(false)
    }
  }

  if (auth.kind === 'loading') {
    return <PageLoadingState authPending />
  }

  if (auth.kind === 'error') {
    return <PageErrorState message={auth.message} backLabel="На главную" backHref="/" />
  }

  if (loadError != null) {
    return <PageErrorState message={loadError} backLabel="К профилю" backHref="/profile" />
  }

  if (profile == null) {
    return <PageLoadingState />
  }

  const pub = toPublicShape(profile)

  return (
    <div className="min-h-full">
      <header className="sticky top-0 z-20 flex items-center gap-2 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] p-2 backdrop-blur-md">
        <Link
          className="flex min-h-10 min-w-10 items-center justify-center rounded-xl text-lg text-(--tgui--link_color) no-underline"
          to="/profile"
          aria-label="Назад к профилю"
        >
          ←
        </Link>
        <h1 className="text-base font-semibold tracking-tight text-(--tgui--text_color)">Редактирование</h1>
      </header>

      <main className="px-4 py-6">
        <div className="mb-5 flex flex-col items-center text-center">
          <OwnProfileAvatar
            photoUrl={profile.photo_url}
            acronym={profileInitials(pub)}
            size={72}
            onUpdated={(next) => {
              setProfile(next)
              const bundle = readMyProfileBundleCache()
              writeMyProfileBundleCache(next, bundle?.cards ?? null)
            }}
          />
          <Title className="mt-3" level="2" weight="2">
            {displayNameFromProfile(pub)}
          </Title>
          <p className="mt-1 font-mono text-xs text-(--tgui--hint_color)">@{profile.profile_slug}</p>
        </div>

        <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
          <div className="filmony-text-panel flex flex-col gap-3">
            <Input
              header="Отображаемое имя"
              placeholder={displayNameFromProfile(pub)}
              value={displayName}
              onChange={(e: ChangeEvent<HTMLInputElement>) => setDisplayName(e.target.value)}
            />
          </div>
          {saveError != null ? (
            <p className="filmony-text-panel text-sm text-(--tgui--destructive_text_color)">{saveError}</p>
          ) : null}
          <Button type="submit" disabled={saving} stretched>
            {saving ? 'Сохранение…' : 'Сохранить'}
          </Button>
        </form>

        <Section className="mt-8" header="Уведомления в Telegram">
          <p className="filmony-text-panel px-4 pb-2 text-sm leading-relaxed text-(--tgui--hint_color)">
            Проверьте, что бот может писать вам личные сообщения — без этого напоминания из Filmony не
            дойдут.
          </p>
          {pingOk != null ? (
            <p className="filmony-text-panel px-4 pb-3 text-center text-sm text-[color-mix(in_srgb,var(--tgui--hint_color)_92%,var(--tgui--link_color)_8%)]">
              {pingOk}
            </p>
          ) : null}
          {pingTelegramErr != null ? (
            <div className="mx-4 mb-3 rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3">
              <p className="text-sm font-medium text-(--tgui--text_color)">Нужен чат с ботом</p>
              <p className="filmony-text-panel mt-1 text-sm leading-relaxed text-(--tgui--hint_color)">
                {pingTelegramErr.message}
              </p>
              {telegramBotOpenUrl(pingTelegramErr.botUsername) != null ? (
                <div className="mt-3">
                  <Button
                    size="s"
                    stretched
                    onClick={() => {
                      const u = telegramBotOpenUrl(pingTelegramErr.botUsername)
                      if (u) {
                        openTelegramDeepLink(u)
                      }
                    }}
                  >
                    Открыть бота
                  </Button>
                </div>
              ) : null}
            </div>
          ) : null}
          {pingGenericErr != null ? (
            <p className="filmony-text-panel px-4 pb-2 text-center text-sm text-(--tgui--destructive_text_color)">
              {pingGenericErr}
            </p>
          ) : null}
          <div className="px-4 pb-4">
            <Button stretched disabled={pingBusy} onClick={() => void runNotificationPing()}>
              {pingBusy ? 'Отправка…' : 'Отправить тестовое уведомление'}
            </Button>
          </div>
        </Section>

        <section className="mt-8 rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3">
          <p className="text-sm font-semibold text-(--tgui--text_color)">Разрешить сравнение вкусов</p>
          <p className="mt-1 text-xs leading-relaxed text-(--tgui--hint_color)">
            Другие пользователи смогут сравнить свой вкус с вашим. По умолчанию сравнение закрыто.
          </p>
          <button
            type="button"
            role="switch"
            aria-checked={tasteDuelEnabled}
            aria-label="Разрешить сравнение вкусов"
            className={`mt-3 flex w-full items-center justify-between rounded-xl border px-3 py-2 text-sm ${
              tasteDuelEnabled
                ? 'border-(--tgui--link_color) text-(--tgui--link_color)'
                : 'border-(--tgui--divider_color) text-(--tgui--hint_color)'
            }`}
            disabled={tasteDuelBusy}
            onClick={() => {
              void toggleTasteDuel()
            }}
          >
            <span>{tasteDuelEnabled ? 'Включено' : 'Выключено'}</span>
            <span aria-hidden>{tasteDuelEnabled ? '●' : '○'}</span>
          </button>
          {tasteDuelError != null ? (
            <p className="mt-2 text-xs text-(--tgui--destructive_text_color)">{tasteDuelError}</p>
          ) : null}
        </section>

        <DeveloperSettingsSection />
      </main>
    </div>
  )
}
