import { createContext, type RefObject } from 'react'

export type FeedCardGlobalAudioStateValue = {
  enabled: boolean
  playingCardId: number | null
  paused: boolean
}

export type FeedCardGlobalAudioActionsValue = {
  setFeedAudioEnabled: (next: boolean) => void
  toggleFeedAudioEnabled: () => void
  audioRef: RefObject<HTMLAudioElement | null>
  toggleCardAudio: (cardId: number, audioUrlRaw: string) => void
}

export type FeedCardGlobalAudioContextValue = FeedCardGlobalAudioStateValue &
  FeedCardGlobalAudioActionsValue

export const FeedCardGlobalAudioStateContext = createContext<FeedCardGlobalAudioStateValue | null>(
  null,
)
export const FeedCardGlobalAudioActionsContext =
  createContext<FeedCardGlobalAudioActionsValue | null>(null)

/** Merged legacy context — prefer split contexts in hot list items. */
export const FeedCardGlobalAudioContext = createContext<FeedCardGlobalAudioContextValue | null>(null)