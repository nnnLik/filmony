import { useContext, useMemo } from 'react'

import {
  FeedCardGlobalAudioActionsContext,
  FeedCardGlobalAudioStateContext,
  type FeedCardGlobalAudioContextValue,
} from '../context/feedCardGlobalAudioContext'

function useMergedFeedCardGlobalAudio(): FeedCardGlobalAudioContextValue | null {
  const state = useContext(FeedCardGlobalAudioStateContext)
  const actions = useContext(FeedCardGlobalAudioActionsContext)
  return useMemo(() => {
    if (state == null || actions == null) {
      return null
    }
    return { ...state, ...actions }
  }, [actions, state])
}

export function useFeedCardGlobalAudio(): FeedCardGlobalAudioContextValue {
  const v = useMergedFeedCardGlobalAudio()
  if (v == null) {
    throw new Error('useFeedCardGlobalAudio must be used within FeedCardGlobalAudioProvider')
  }
  return v
}

/** For UI (FAB) outside feed cards: no-op when the provider is absent. */
export function useOptionalFeedCardGlobalAudio(): FeedCardGlobalAudioContextValue | null {
  return useMergedFeedCardGlobalAudio()
}

export function useFeedCardGlobalAudioState() {
  const state = useContext(FeedCardGlobalAudioStateContext)
  if (state == null) {
    throw new Error('useFeedCardGlobalAudioState must be used within FeedCardGlobalAudioProvider')
  }
  return state
}

export function useFeedCardGlobalAudioActions() {
  const actions = useContext(FeedCardGlobalAudioActionsContext)
  if (actions == null) {
    throw new Error('useFeedCardGlobalAudioActions must be used within FeedCardGlobalAudioProvider')
  }
  return actions
}