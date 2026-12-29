import { Button } from '@telegram-apps/telegram-ui'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router'

import { getMovieCardById, updateMovieCard, uploadUserCardAudio, deleteUserCardAudio } from '../api/cardApi'
import { ApiError, formatApiDetail } from '../api/client'
import { getMyCardCategories, getMyMovieCardTagStats, getMyProfile } from '../api/profileApi'
import type {
  CardCompany,
  CardMoodAfter,
  CardMoodBefore,
  MovieCard,
  MyMovieCardTagStatItem,
  MyUserCardCategory,
} from '../api/profileTypes'
import { CardVibeAudioSection } from '../components/cards/CardVibeAudioSection'
import { CardFormFields } from '../components/create/CardFormFields'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { copy } from '../lib/copy/ru'
import { clearMyProfileBundleCache, readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import {
  applyOptimisticMovieCardPatch,
  cancelQueriesForRoots,
  invalidateAfterRatingMutation,
  isLikelyNetworkError,
  ratingMutationSnapshotRoots,
  restoreQueries,
  snapshotQueries,
} from '../lib/optimisticQueryCache'
import {
  globalFeedQueryRootKey,
  myCardCategoriesQueryKey,
  myMovieCardTagStatsQueryKey,
} from '../feed/feedQueryKeys'
import { readCachedMyMovieCardTagStats } from '../lib/movieCardTagStatsStorage'
import { MAX_CUSTOM_TAG_LEN, normalizeRating } from '../lib/createCardBinding'
import { isNativeMainButtonAvailable, useNativeBackButton, useNativeMainButton } from '../lib/telegram/nativeControls'

export function EditMovieCardPage() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const { cardId } = useParams<{ cardId?: string }>()
  const [viewerId, setViewerId] = useState<string | null>(() => readMyProfileBundleCache()?.profile.id ?? null)
  const [card, setCard] = useState<MovieCard | null>(null)
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const [rating, setRating] = useState(7.5)
  const [company, setCompany] = useState<CardCompany>('alone')
  const [moodBefore, setMoodBefore] = useState<CardMoodBefore>('relax')
  const [moodAfter, setMoodAfter] = useState<CardMoodAfter>('enjoyed')
  const [customTags, setCustomTags] = useState<string[]>([])
  const [tagInput, setTagInput] = useState('')
  const [tagFieldError, setTagFieldError] = useState<string | null>(null)
  const [watchNote, setWatchNote] = useState('')
  /** Полка после загрузки списка категорий; в PATCH уходит только при успешной загрузке списка. */
  const [draftCategoryId, setDraftCategoryId] = useState<number | null>(null)

  const [audioUrl, setAudioUrl] = useState<string | null>(null)
  const [audioBusy, setAudioBusy] = useState(false)

  const shelvesQuery = useQuery({
    queryKey: myCardCategoriesQueryKey(),
    queryFn: getMyCardCategories,
    staleTime: 60_000,
    gcTime: 30 * 60_000,
  })

  const tagStatsQuery = useQuery({
    queryKey: myMovieCardTagStatsQueryKey(),
    queryFn: getMyMovieCardTagStats,
    staleTime: 2 * 60_000,
    gcTime: 60 * 60_000,
    placeholderData: () => readCachedMyMovieCardTagStats() ?? undefined,
  })

  const myTagStats: MyMovieCardTagStatItem[] = useMemo(
    () => tagStatsQuery.data?.items ?? [],
    [tagStatsQuery.data],
  )

  const shelfRows: MyUserCardCategory[] = useMemo(() => {
    const base = shelvesQuery.data?.items ?? []
    const curId = card?.category?.id
    const curNameRaw = typeof card?.category?.name === 'string' ? card.category.name.trim() : ''
    if (typeof curId === 'number' && curId >= 1 && curNameRaw !== '' && !base.some((r) => r.id === curId)) {
      return [...base, { id: curId, name: curNameRaw, created_at: '' }]
    }
    return base
  }, [card, shelvesQuery.data?.items])

  const shelfSelectBusy = shelvesQuery.isLoading && shelfRows.length === 0

  const shelfSelectControlId = useMemo(() => {
    if (
      draftCategoryId != null &&
      draftCategoryId >= 1 &&
      shelfRows.some((r) => r.id === draftCategoryId)
    ) {
      return draftCategoryId
    }
    const fallback = shelfRows[0]?.id
    return typeof fallback === 'number' && fallback >= 1 ? fallback : null
  }, [draftCategoryId, shelfRows])

  const parsedCardId = useMemo(() => {
    if (cardId == null) return null
    const value = Number(cardId)
    return Number.isInteger(value) && value > 0 ? value : null
  }, [cardId])

  const handleNavigateBack = useCallback(() => {
    if (parsedCardId == null) {
      void navigate('/profile')
      return
    }
    void navigate(-1)
  }, [navigate, parsedCardId])

  useNativeBackButton(handleNavigateBack)

  const isOwner =
    card != null && card.user_id != null && viewerId != null && card.user_id === viewerId
  const nativeMainVisible = isNativeMainButtonAvailable()

  useNativeMainButton({
    text: copy.rating.update,
    onClick: () => {
      void handleSave()
    },
    enabled: isOwner && !loading && !saving,
    loading: saving,
  })

  useEffect(() => {
    if (viewerId != null) return
    let alive = true
    void (async () => {
      try {
        const profile = await getMyProfile()
        if (!alive) return
        setViewerId(profile.id)
      } catch {
        // no-op: owner check will fail closed
      }
    })()
    return () => {
      alive = false
    }
  }, [viewerId])

  useEffect(() => {
    if (parsedCardId == null) return
    let alive = true
    void (async () => {
      setLoading(true)
      setError(null)
      try {
        const item = await getMovieCardById(parsedCardId)
        if (!alive) return
        if (item.is_planned === true) {
          void navigate(`/cards/${parsedCardId}/edit-planned`, { replace: true })
          return
        }
        setCard(item)
        setRating(item.rating)
        setCompany(item.company)
        setMoodBefore(item.mood_before)
        setMoodAfter(item.mood_after)
        setCustomTags(item.custom_tags)
        setWatchNote(item.watch_note ?? '')
        const cid = item.category?.id
        setDraftCategoryId(typeof cid === 'number' && cid >= 1 ? cid : null)
        const au = item.audio_url
        setAudioUrl(typeof au === 'string' && au.trim() !== '' ? au : null)
      } catch (e) {
        if (!alive) return
        if (e instanceof ApiError) {
          setError(formatApiDetail(e.detail))
        } else {
          setError('Не удалось загрузить карточку')
        }
      } finally {
        if (alive) setLoading(false)
      }
    })()
    return () => {
      alive = false
    }
  }, [parsedCardId, navigate])

  function addTag() {
    const trimmed = tagInput.trim()
    if (trimmed === '') return
    if (trimmed.length > MAX_CUSTOM_TAG_LEN) {
      setTagFieldError(`Тег не длиннее ${MAX_CUSTOM_TAG_LEN} символов`)
      return
    }
    const lowered = trimmed.toLowerCase()
    if (customTags.some((tag) => tag.toLowerCase() === lowered)) {
      setTagInput('')
      return
    }
    if (customTags.length >= 5) {
      setTagFieldError('Можно добавить не больше 5 тегов')
      return
    }
    setCustomTags((prev) => [...prev, trimmed])
    setTagInput('')
    setTagFieldError(null)
  }

  function addTagFromSuggestion(label: string) {
    const trimmed = label.trim()
    if (trimmed === '' || trimmed.length > MAX_CUSTOM_TAG_LEN) return
    const lowered = trimmed.toLowerCase()
    if (customTags.some((tag) => tag.toLowerCase() === lowered)) return
    if (customTags.length >= 5) {
      setTagFieldError('Можно добавить не больше 5 тегов')
      return
    }
    setCustomTags((prev) => [...prev, trimmed])
    setTagInput('')
    setTagFieldError(null)
  }

  function removeTag(tag: string) {
    setCustomTags((prev) => prev.filter((item) => item !== tag))
  }

  const handlePickAudioFile = useCallback(
    async (file: File) => {
      if (parsedCardId == null) return
      setAudioBusy(true)
      setError(null)
      try {
        const { url } = await uploadUserCardAudio(parsedCardId, file)
        setAudioUrl(url)
        await queryClient.invalidateQueries({ queryKey: globalFeedQueryRootKey, refetchType: 'active' })
      } catch (e) {
        if (e instanceof ApiError) {
          setError(formatApiDetail(e.detail))
        } else {
          setError('Не удалось загрузить аудио')
        }
      } finally {
        setAudioBusy(false)
      }
    },
    [parsedCardId, queryClient],
  )

  const handleRemoveAudio = useCallback(async () => {
    if (parsedCardId == null || audioBusy) return
    setAudioBusy(true)
    setError(null)
    try {
      await deleteUserCardAudio(parsedCardId)
      setAudioUrl(null)
      await queryClient.invalidateQueries({ queryKey: globalFeedQueryRootKey, refetchType: 'active' })
    } catch (e) {
      if (e instanceof ApiError) {
        setError(formatApiDetail(e.detail))
      } else {
        setError('Не удалось удалить аудио')
      }
    } finally {
      setAudioBusy(false)
    }
  }, [parsedCardId, audioBusy, queryClient])

  async function handleSave() {
    if (parsedCardId == null || saving) return
    setSaving(true)
    setError(null)
    const patch = {
      rating: normalizeRating(rating),
      company,
      mood_before: moodBefore,
      mood_after: moodAfter,
      custom_tags: customTags,
      watch_note: watchNote.trim(),
      category:
        shelvesQuery.isSuccess && draftCategoryId != null && draftCategoryId >= 1
          ? {
              id: draftCategoryId,
              name:
                shelfRows.find((row) => row.id === draftCategoryId)?.name ??
                card?.category?.name ??
                '',
            }
          : card?.category ?? null,
    }
    await cancelQueriesForRoots(queryClient, ratingMutationSnapshotRoots)
    const cacheSnapshot = snapshotQueries(queryClient, ratingMutationSnapshotRoots)
    applyOptimisticMovieCardPatch(queryClient, parsedCardId, patch)
    const shelfPatch =
      shelvesQuery.isSuccess && draftCategoryId != null && draftCategoryId >= 1
        ? { category_id: draftCategoryId }
        : {}
    try {
      await updateMovieCard(parsedCardId, {
        ...patch,
        ...shelfPatch,
      })
      const bundleUid = readMyProfileBundleCache()?.profile.id
      clearMyProfileBundleCache()
      await invalidateAfterRatingMutation(queryClient, bundleUid)
      void navigate(-1)
    } catch (e) {
      restoreQueries(queryClient, cacheSnapshot)
      if (isLikelyNetworkError(e)) {
        setError(copy.states.error.network)
      } else if (e instanceof ApiError) {
        setError(formatApiDetail(e.detail))
      } else {
        setError('Не удалось сохранить карточку')
      }
    } finally {
      setSaving(false)
    }
  }

  if (parsedCardId == null) {
    return (
      <PageErrorState
        message="Некорректный id карточки"
        backLabel="Вернуться в профиль"
        backHref="/profile"
      />
    )
  }

  if (loading) {
    return <PageLoadingState message="Загрузка…" className="bg-(--tgui--bg_color)" />
  }

  if (error != null && card == null) {
    return (
      <PageErrorState
        message={error}
        onRetry={() => {
          setLoading(true)
          setError(null)
          void getMovieCardById(parsedCardId)
            .then((item) => {
              if (item.is_planned === true) {
                void navigate(`/cards/${parsedCardId}/edit-planned`, { replace: true })
                return
              }
              setCard(item)
              setRating(item.rating)
              setCompany(item.company)
              setMoodBefore(item.mood_before)
              setMoodAfter(item.mood_after)
              setCustomTags(item.custom_tags)
              setWatchNote(item.watch_note ?? '')
              const cid = item.category?.id
              setDraftCategoryId(typeof cid === 'number' && cid >= 1 ? cid : null)
              const au = item.audio_url
              setAudioUrl(typeof au === 'string' && au.trim() !== '' ? au : null)
            })
            .catch((e) => {
              if (e instanceof ApiError) {
                setError(formatApiDetail(e.detail))
              } else {
                setError('Не удалось загрузить карточку')
              }
            })
            .finally(() => setLoading(false))
        }}
        backLabel="Вернуться в профиль"
        backHref="/profile"
      />
    )
  }

  if (card != null && !isOwner) {
    return (
      <PageErrorState
        message="Редактировать карточку может только ее владелец"
        backLabel="Вернуться к карточке"
        backHref={`/cards/${card.id}`}
      />
    )
  }

  return (
    <div className="min-h-full">
      <header className="sticky top-0 z-20 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] backdrop-blur-md">
        <div className="flex items-center justify-between px-4 pt-3 pb-2">
          <button
            type="button"
            onClick={handleNavigateBack}
            className="filmony-in-app-back flex size-10 items-center justify-center rounded-xl text-lg text-(--tgui--link_color) active:opacity-70"
            aria-label="Назад"
          >
            ←
          </button>
          <h1 className="text-base font-semibold tracking-tight text-(--tgui--text_color)">Редактирование карточки</h1>
          <span className="w-10" />
        </div>
      </header>

      <main className="mx-auto max-w-md p-4">
        {!loading && card != null && isOwner ? (
          <div className="space-y-4">
            <CardFormFields
              variant="edit"
              rating={rating}
              onRatingChange={setRating}
              company={company}
              onCompanyChange={setCompany}
              moodBefore={moodBefore}
              onMoodBeforeChange={setMoodBefore}
              moodAfter={moodAfter}
              onMoodAfterChange={setMoodAfter}
              viewerUserId={viewerId}
              watchNote={watchNote}
              onWatchNoteChange={setWatchNote}
              watchNoteDisabled={saving}
              shelf={{
                mode: 'edit',
                shelfRows,
                shelfSelectControlId,
                onShelfChange: setDraftCategoryId,
                shelfSelectBusy,
                shelvesError: shelvesQuery.isError,
                currentShelfName: card.category?.name,
                disabled: saving,
              }}
              tags={{
                customTags,
                tagInput,
                onTagInputChange: setTagInput,
                tagFieldError,
                onAddTag: addTag,
                onAddTagFromSuggestion: addTagFromSuggestion,
                onRemoveTag: removeTag,
                myTagStats,
                disabled: saving,
              }}
            />

            <section className="overflow-hidden rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color)">
              <div className="border-b border-(--tgui--divider_color) px-4 py-3">
                <h2 className="text-[15px] font-semibold tracking-tight text-(--tgui--text_color)">
                  Атмосфера (звук)
                </h2>
              </div>
              <div className="p-4">
                <CardVibeAudioSection
                  mode="edit"
                  cardId={parsedCardId}
                  audioUrl={audioUrl}
                  pendingFile={null}
                  busy={audioBusy}
                  disabled={saving}
                  onPickFile={(file) => void handlePickAudioFile(file)}
                  onRemove={() => void handleRemoveAudio()}
                />
              </div>
            </section>

            {nativeMainVisible ? null : (
              <Button stretched disabled={saving} onClick={() => void handleSave()}>
                {saving ? 'Сохраняем...' : copy.rating.update}
              </Button>
            )}
          </div>
        ) : null}

        {error != null ? (
          <div className="mt-4 rounded-xl border border-(--tgui--destructive_text_color) bg-[color-mix(in_srgb,var(--tgui--destructive_text_color)_10%,transparent)] px-3 py-2">
            <p className="text-sm text-(--tgui--destructive_text_color)">{error}</p>
          </div>
        ) : null}
      </main>
    </div>
  )
}
