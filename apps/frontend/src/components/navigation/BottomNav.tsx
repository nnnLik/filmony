import { useQueryClient } from '@tanstack/react-query'
import { Home, Layers, Plus, Search, User } from 'lucide-react'
import type { ReactNode } from 'react'
import { useState } from 'react'
import { NavLink } from 'react-router'

import { useComposeFeedPost } from '../../compose/useComposeFeedPost'
import { CreateActionSheet } from '../feed/CreateActionSheet'
import { useBottomNavVisible } from '../../lib/bottomNavAutoHide'
import { prefetchPrimaryNavTargets } from '../../lib/prefetchNavTargets'

function NavIcon({
  active,
  children,
}: {
  active: boolean
  children: ReactNode
}) {
  return (
    <span
      className="block transition-[stroke,transform] duration-200 ease-out [&>svg]:block [&>svg]:size-[22px]"
      style={{ transform: active ? 'scale(1.05)' : 'scale(1)' }}
    >
      {children}
    </span>
  )
}

const itemBase =
  'group relative flex min-h-[52px] min-w-0 flex-1 flex-col items-center justify-center gap-0.5 rounded-2xl px-3 py-2 text-[11px] font-semibold tracking-tight no-underline transition-[color,background,box-shadow] duration-200 ease-out outline-none focus-visible:ring-2 focus-visible:ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_55%,transparent)] focus-visible:ring-offset-2 focus-visible:ring-offset-(--filmony-void,#0a1018)'

export function BottomNav() {
  const queryClient = useQueryClient()
  const navVisible = useBottomNavVisible()
  const { openCompose } = useComposeFeedPost()
  const [createSheetOpen, setCreateSheetOpen] = useState(false)

  const warmNav = () => {
    prefetchPrimaryNavTargets(queryClient)
  }

  return (
    <div
      className={`pointer-events-none fixed inset-x-0 bottom-0 z-30 flex justify-center px-3 pt-2 pb-[max(10px,calc(8px+env(safe-area-inset-bottom)))] transition-transform duration-200 ease-out motion-reduce:transition-none motion-reduce:duration-0 ${
        navVisible
          ? 'translate-y-0'
          : 'translate-y-[calc(100%+max(10px,env(safe-area-inset-bottom)))]'
      }`}
    >
      <nav
        className="pointer-events-auto relative w-full max-w-md overflow-visible rounded-[26px] border border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_18%,transparent)] bg-[color-mix(in_srgb,var(--filmony-surface,#111b27)_78%,transparent)] p-1.5 shadow-[0_12px_48px_rgba(0,0,0,.45),0_0_0_1px_rgba(94,234,212,.06),inset_0_1px_0_rgba(255,255,255,.04)] backdrop-blur-2xl backdrop-saturate-150"
        style={{ WebkitBackdropFilter: 'blur(24px) saturate(1.4)' }}
        aria-label="Основные разделы"
      >
        <div
          className="pointer-events-none absolute inset-x-8 top-0 h-px bg-linear-to-r from-transparent via-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_35%,transparent)] to-transparent opacity-80"
          aria-hidden
        />
        <div className="relative flex items-end gap-0.5">
          <NavLink
            to="/"
            end
            onPointerEnter={warmNav}
            onTouchStart={warmNav}
            className={({ isActive }) =>
              `${itemBase} ${isActive ? 'text-(--filmony-mint,#5eead4)' : 'text-(--filmony-muted,#7f95ab)'}`
            }
          >
            {({ isActive }) => (
              <>
                {isActive ? (
                  <span
                    className="absolute inset-0 rounded-2xl bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)] shadow-[inset_0_0_0_1px_color-mix(in_srgb,var(--filmony-mint,#5eead4)_22%,transparent)]"
                    aria-hidden
                  />
                ) : null}
                <span className="relative z-1 flex flex-col items-center gap-0.5">
                  <NavIcon active={isActive}>
                    <Home aria-hidden strokeWidth={isActive ? 2.25 : 1.55} />
                  </NavIcon>
                  Лента
                </span>
              </>
            )}
          </NavLink>
          <NavLink
            to="/search"
            onPointerEnter={warmNav}
            onTouchStart={warmNav}
            className={({ isActive }) =>
              `${itemBase} ${isActive ? 'text-(--filmony-mint,#5eead4)' : 'text-(--filmony-muted,#7f95ab)'}`
            }
          >
            {({ isActive }) => (
              <>
                {isActive ? (
                  <span
                    className="absolute inset-0 rounded-2xl bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)] shadow-[inset_0_0_0_1px_color-mix(in_srgb,var(--filmony-mint,#5eead4)_22%,transparent)]"
                    aria-hidden
                  />
                ) : null}
                <span className="relative z-1 flex flex-col items-center gap-0.5">
                  <NavIcon active={isActive}>
                    <Search aria-hidden strokeWidth={isActive ? 2.35 : 1.65} />
                  </NavIcon>
                  Поиск
                </span>
              </>
            )}
          </NavLink>
          <button
            type="button"
            onClick={() => setCreateSheetOpen(true)}
            className={`${itemBase} text-(--filmony-mint,#5eead4)`}
            aria-label="Создать"
          >
            <span className="relative z-1 -mt-5 flex flex-col items-center justify-end gap-0.5">
              <span
                className="flex size-[52px] shrink-0 items-center justify-center rounded-full bg-(--filmony-mint,#5eead4) text-(--filmony-void,#0a1018) shadow-[0_8px_24px_rgba(94,234,212,.35),0_0_0_1px_color-mix(in_srgb,var(--filmony-mint,#5eead4)_40%,transparent)] transition-transform duration-200 ease-out group-active:scale-95 motion-reduce:transition-none"
                aria-hidden
              >
                <Plus className="block size-[26px]" strokeWidth={2.5} />
              </span>
              Создать
            </span>
          </button>
          <NavLink
            to="/collections"
            onPointerEnter={warmNav}
            onTouchStart={warmNav}
            className={({ isActive }) =>
              `${itemBase} ${isActive ? 'text-(--filmony-mint,#5eead4)' : 'text-(--filmony-muted,#7f95ab)'}`
            }
          >
            {({ isActive }) => (
              <>
                {isActive ? (
                  <span
                    className="absolute inset-0 rounded-2xl bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)] shadow-[inset_0_0_0_1px_color-mix(in_srgb,var(--filmony-mint,#5eead4)_22%,transparent)]"
                    aria-hidden
                  />
                ) : null}
                <span className="relative z-1 flex flex-col items-center gap-0.5">
                  <NavIcon active={isActive}>
                    <Layers aria-hidden strokeWidth={isActive ? 2.25 : 1.55} />
                  </NavIcon>
                  Коллекции
                </span>
              </>
            )}
          </NavLink>
          <NavLink
            to="/profile"
            onPointerEnter={warmNav}
            onTouchStart={warmNav}
            className={({ isActive }) =>
              `${itemBase} ${isActive ? 'text-(--filmony-amber,#e8b86d)' : 'text-(--filmony-muted,#7f95ab)'}`
            }
          >
            {({ isActive }) => (
              <>
                {isActive ? (
                  <span
                    className="absolute inset-0 rounded-2xl bg-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_16%,transparent)] shadow-[inset_0_0_0_1px_color-mix(in_srgb,var(--filmony-amber,#e8b86d)_28%,transparent)]"
                    aria-hidden
                  />
                ) : null}
                <span className="relative z-1 flex flex-col items-center gap-0.5">
                  <NavIcon active={isActive}>
                    <User aria-hidden strokeWidth={isActive ? 2.25 : 1.55} />
                  </NavIcon>
                  Профиль
                </span>
              </>
            )}
          </NavLink>
        </div>
      </nav>

      {createSheetOpen ? (
        <CreateActionSheet
          onClose={() => setCreateSheetOpen(false)}
          onOpenCompose={() => openCompose()}
        />
      ) : null}
    </div>
  )
}
