import { Button } from '@telegram-apps/telegram-ui'
import { useCallback, useEffect, useMemo, useRef, useState, type ChangeEvent } from 'react'

import { MovieCardAudioPlayer } from './MovieCardAudioPlayer'

export const CARD_VIBE_AUDIO_ACCEPT =
  'audio/mpeg,audio/mp4,audio/ogg,audio/wav,audio/webm,.mp3,.m4a,.ogg,.wav,.webm'

const MAX_AUDIO_BYTES = 8 * 1024 * 1024

const FILE_TOO_LARGE_MESSAGE = 'Файл слишком большой. Максимум — 8 МБ.'

export type CardVibeAudioSectionProps = {
  cardId: number | null
  audioUrl: string | null
  pendingFile: File | null
  busy?: boolean
  disabled?: boolean
  mode: 'create' | 'edit'
  onPickFile: (file: File) => void
  onRemove: () => void
  error?: string | null
  onReject?: (message: string) => void
}

export function CardVibeAudioSection({
  cardId,
  audioUrl,
  pendingFile,
  busy = false,
  disabled = false,
  mode,
  onPickFile,
  onRemove,
  error = null,
  onReject,
}: CardVibeAudioSectionProps) {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [localError, setLocalError] = useState<string | null>(null)

  const pendingObjectUrl = useMemo(() => {
    if (pendingFile == null) return null
    return URL.createObjectURL(pendingFile)
  }, [pendingFile])

  useEffect(() => {
    if (pendingObjectUrl == null) return
    return () => {
      URL.revokeObjectURL(pendingObjectUrl)
    }
  }, [pendingObjectUrl])

  const hasSavedAudio = audioUrl != null && audioUrl.trim() !== ''
  const hasPendingAudio = pendingFile != null
  const hasAudio = hasSavedAudio || hasPendingAudio
  const controlsDisabled = disabled || busy

  const hintText =
    mode === 'edit'
      ? 'MP3, M4A, OGG, WAV или WebM, до 8 МБ. Файл сохраняется сразу после выбора.'
      : 'MP3, M4A, OGG, WAV или WebM, до 8 МБ. Файл загрузится после создания карточки.'

  const statusText = hasAudio ? 'Аудио прикреплено.' : 'Пока без звука.'

  const pickButtonLabel = busy
    ? 'Загрузка...'
    : hasAudio
      ? 'Заменить файл'
      : 'Загрузить аудио'

  const displayError = error ?? localError

  const handleFileChange = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      const file = event.target.files?.[0]
      event.target.value = ''
      if (file == null) return

      setLocalError(null)

      if (file.size > MAX_AUDIO_BYTES) {
        if (onReject != null) {
          onReject(FILE_TOO_LARGE_MESSAGE)
        } else {
          setLocalError(FILE_TOO_LARGE_MESSAGE)
        }
        return
      }

      onPickFile(file)
    },
    [onPickFile, onReject],
  )

  const trimmedAudioUrl = audioUrl?.trim() ?? ''
  const showPlayer = cardId != null && trimmedAudioUrl !== ''
  const showPendingPreview = cardId == null && pendingObjectUrl != null

  return (
    <div className="space-y-3">
      <p className="text-xs text-(--tgui--hint_color)">{hintText}</p>
      <p className="text-xs text-(--tgui--text_color)">{statusText}</p>

      {showPlayer ? (
        <MovieCardAudioPlayer cardId={cardId} audioUrl={trimmedAudioUrl} />
      ) : null}

      {showPendingPreview ? (
        <audio controls src={pendingObjectUrl} className="w-full" />
      ) : null}

      <div className="flex flex-wrap gap-2">
        <Button
          mode="gray"
          size="s"
          disabled={controlsDisabled}
          onClick={() => fileInputRef.current?.click()}
        >
          {pickButtonLabel}
        </Button>
        {hasAudio ? (
          <Button mode="gray" size="s" disabled={controlsDisabled} onClick={onRemove}>
            Удалить аудио
          </Button>
        ) : null}
      </div>

      <input
        ref={fileInputRef}
        type="file"
        accept={CARD_VIBE_AUDIO_ACCEPT}
        className="hidden"
        onChange={handleFileChange}
      />

      {displayError != null && displayError.trim() !== '' ? (
        <p className="text-sm text-(--tgui--destructive_text_color)">{displayError}</p>
      ) : null}
    </div>
  )
}
