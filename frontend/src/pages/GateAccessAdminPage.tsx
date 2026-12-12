import { Avatar, Button, Section, Title } from '@telegram-apps/telegram-ui'
import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router'

import { ApiError, formatApiDetail } from '../api/client'
import {
  approveGateAccessRequest,
  displayNameFromGateStatus,
  listPendingGateAccessRequests,
  type GateAccessRequestItem,
} from '../api/gateApi'
import { useAuthStatus } from '../auth/useAuthStatus'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'

export function GateAccessAdminPage() {
  const auth = useAuthStatus()
  const [items, setItems] = useState<GateAccessRequestItem[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [actionId, setActionId] = useState<string | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await listPendingGateAccessRequests()
      setItems(res.items)
    } catch (e: unknown) {
      setError(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось загрузить очередь')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    queueMicrotask(() => {
      void load()
    })
  }, [auth.kind, load])

  async function handleApprove(id: string) {
    setActionId(id)
    setError(null)
    try {
      await approveGateAccessRequest(id)
      setItems((prev) => prev.filter((row) => row.id !== id))
    } catch (e: unknown) {
      setError(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось одобрить')
    } finally {
      setActionId(null)
    }
  }

  if (auth.kind === 'loading') {
    return <PageLoadingState authPending className="bg-(--tgui--bg_color)" />
  }

  if (auth.kind === 'error') {
    return (
      <PageErrorState
        message={auth.message}
        backLabel="Назад"
        backHref="/profile/edit"
        className="bg-(--tgui--bg_color)"
      />
    )
  }

  return (
    <div className="min-h-dvh bg-(--tgui--bg_color) px-4 py-6 text-(--tgui--text_color)">
      <div className="mx-auto max-w-md">
        <Link
          to="/profile/edit"
          className="text-sm font-medium text-(--tgui--link_color)"
        >
          ← Настройки профиля
        </Link>
        <Title weight="2" className="mt-4">
          Очередь доступа
        </Title>
        <p className="mt-2 text-sm text-(--tgui--hint_color)">
          Заявки на вход в закрытую версию Filmony.
        </p>

        {error != null ? (
          <p className="mt-4 text-sm text-(--tgui--destructive_text_color)">{error}</p>
        ) : null}

        {loading ? (
          <PageLoadingState message="Загрузка…" className="mt-8 bg-transparent" />
        ) : items.length === 0 ? (
          <p className="mt-8 text-center text-sm text-(--tgui--hint_color)">Очередь пуста</p>
        ) : (
          <Section header="Ожидают" className="mt-6">
            <ul className="divide-y divide-(--tgui--divider_color)">
              {items.map((row) => {
                const name = displayNameFromGateStatus(row) ?? `ID ${row.telegram_user_id}`
                const subtitle = row.username ? `@${row.username}` : null
                return (
                  <li key={row.id} className="flex items-center gap-3 py-3">
                    <Avatar
                      size={40}
                      src={row.photo_url ?? undefined}
                      acronym={name.slice(0, 2).toUpperCase()}
                    />
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm font-medium">{name}</p>
                      {subtitle ? (
                        <p className="truncate text-xs text-(--tgui--hint_color)">{subtitle}</p>
                      ) : null}
                      {row.cool_requested_at != null ? (
                        <p className="text-xs text-(--tgui--link_color)">Нажал «Я крутой»</p>
                      ) : null}
                    </div>
                    <Button
                      size="s"
                      mode="filled"
                      disabled={actionId != null}
                      onClick={() => void handleApprove(row.id)}
                    >
                      {actionId === row.id ? '…' : 'Одобрить'}
                    </Button>
                  </li>
                )
              })}
            </ul>
          </Section>
        )}
      </div>
    </div>
  )
}