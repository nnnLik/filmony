import { Button } from '@telegram-apps/telegram-ui'
import { useMemo, useState } from 'react'
import { Link } from 'react-router'

import { ApiError, formatApiDetail } from '../../api/client'
import { patchMyProfile } from '../../api/profileApi'
import type { MovieCard, ProfileShowcaseFilm } from '../../api/profileTypes'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'

type ProfileShowcaseSectionProps = {
  showcaseFilmIds?: number[]
  showcaseFilms?: ProfileShowcaseFilm[]
  ratedCards?: MovieCard[]
  editable?: boolean
  onUpdated?: () => void
}

function posterSrc(url: string | null | undefined): string | undefined {
  if (url == null || url.trim() === '') return undefined
  const t = url.trim()
  if (t.startsWith('http')) return t
  return resolveApiMediaUrl(t)
}

export function ProfileShowcaseSection({
  showcaseFilmIds = [],
  showcaseFilms,
  ratedCards = [],
  editable = false,
  onUpdated,
}: ProfileShowcaseSectionProps) {
  const [picking, setPicking] = useState(false)
  const [draftIds, setDraftIds] = useState<number[]>([])
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState<string | null>(null)

  const displayFilms = useMemo(() => {
    if (showcaseFilms != null && showcaseFilms.length > 0) {
      return showcaseFilms
    }
    const ids = showcaseFilmIds
    if (ids.length !== 3) {
      return []
    }
    return ids
      .map((filmId) => {
        const card = ratedCards.find((c) => c.film_id === filmId)
        if (card == null) return null
        return {
          film_id: filmId,
          title: card.film_title,
          year: card.film_year,
          poster_url: card.film_poster_url,
        }
      })
      .filter((row): row is ProfileShowcaseFilm => row != null)
  }, [ratedCards, showcaseFilmIds, showcaseFilms])

  const startPick = () => {
    setDraftIds(showcaseFilmIds.length === 3 ? [...showcaseFilmIds] : [])
    setPicking(true)
    setErr(null)
  }

  const toggleDraft = (filmId: number) => {
    setDraftIds((prev) => {
      if (prev.includes(filmId)) {
        return prev.filter((id) => id !== filmId)
      }
      if (prev.length >= 3) {
        return prev
      }
      return [...prev, filmId]
    })
  }

  const save = async () => {
    setBusy(true)
    setErr(null)
    try {
      await patchMyProfile({
        showcase_film_ids: draftIds.length === 3 ? draftIds : [],
      })
      setPicking(false)
      onUpdated?.()
    } catch (e) {
      setErr(e instanceof ApiError ? formatApiDetail(e.detail) : 'Не удалось сохранить витрину')
    } finally {
      setBusy(false)
    }
  }

  if (!editable && displayFilms.length === 0) {
    return null
  }

  return (
    <section className="mt-4 rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_90%,transparent)] p-3.5">
      <div className="flex items-center justify-between gap-2">
        <p className="text-sm font-semibold text-(--tgui--text_color)">Три фильма про меня</p>
        {editable ? (
          <button
            type="button"
            className="text-xs font-medium text-(--tgui--link_color)"
            onClick={() => (picking ? setPicking(false) : startPick())}
          >
            {picking ? 'Отмена' : displayFilms.length === 3 ? 'Изменить' : 'Выбрать'}
          </button>
        ) : null}
      </div>
      {displayFilms.length === 3 && !picking ? (
        <div className="mt-3 grid grid-cols-3 gap-2">
          {displayFilms.map((film) => {
            const src = posterSrc(film.poster_url)
            return (
              <Link
                key={film.film_id}
                to={`/films/${film.film_id}`}
                className="block overflow-hidden rounded-lg no-underline"
              >
                <div className="aspect-2/3 bg-(--tgui--secondary_bg_color)">
                  {src != null ? (
                    <img src={src} alt="" className="size-full object-cover" loading="lazy" />
                  ) : null}
                </div>
              </Link>
            )
          })}
        </div>
      ) : null}
      {picking ? (
        <div className="mt-3">
          <p className="text-xs text-(--tgui--hint_color)">Выберите ровно 3 фильма ({draftIds.length}/3)</p>
          <ul className="mt-2 max-h-48 list-none space-y-1 overflow-y-auto p-0">
            {ratedCards
              .filter((c) => c.film_id != null && c.film_id > 0)
              .slice(0, 40)
              .map((card) => {
                const filmId = card.film_id!
                const selected = draftIds.includes(filmId)
                return (
                  <li key={card.id}>
                    <button
                      type="button"
                      className={`w-full rounded-lg px-2 py-1.5 text-left text-sm ${
                        selected
                          ? 'bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)] text-(--tgui--text_color)'
                          : 'text-(--tgui--hint_color)'
                      }`}
                      onClick={() => toggleDraft(filmId)}
                    >
                      {card.film_title}
                    </button>
                  </li>
                )
              })}
          </ul>
          <Button
            className="mt-3"
            stretched
            disabled={busy || (draftIds.length !== 0 && draftIds.length !== 3)}
            onClick={() => void save()}
          >
            {busy ? 'Сохраняем…' : 'Сохранить витрину'}
          </Button>
        </div>
      ) : null}
      {editable && displayFilms.length === 0 && !picking ? (
        <p className="mt-2 text-xs text-(--tgui--hint_color)">Покажите три любимых фильма на витрине профиля.</p>
      ) : null}
      {err != null ? <p className="mt-2 text-xs text-(--tgui--destructive_text_color)">{err}</p> : null}
    </section>
  )
}
