import '@telegram-apps/telegram-ui/dist/styles.css'

import { useEffect } from 'react'
import { ErrorBoundary } from '@sentry/react'
import { AppRoot } from '@telegram-apps/telegram-ui'
import { isTMA } from '@telegram-apps/sdk'

import { TelegramMiniAppStartParamRedirect } from './navigation/TelegramMiniAppStartParamRedirect'
import { AuthProvider } from './auth/AuthProvider'
import { AuthWarmQueries } from './auth/AuthWarmQueries'
import { useAuthStatus } from './auth/useAuthStatus'
import { MentionProfileLookupBootstrap } from './components/MentionProfileLookupBootstrap'
import { ComposeFeedPostProvider } from './compose/ComposeFeedPostProvider'
import { ScrollToTopFab } from './components/navigation/ScrollToTopFab'
import { ScrollRestoreProvider } from './features/scrollRestore/ScrollRestoreProvider'
import { getPendingStartParamRedirect } from './lib/miniAppCardDeepLink'
import { QueryProvider } from './providers/QueryProvider'
import { GatePendingPage } from './pages/GatePendingPage'
import { PageLoadingState } from './components/ui/PageLoadingState'
import { AppRoutes } from './routes'
import { getWebApp } from './lib/telegram/nativeControls'

function AppRoutesGate() {
  const auth = useAuthStatus()
  const pendingStartParam = isTMA() && auth.kind === 'loading' ? getPendingStartParamRedirect() : null

  if (auth.kind === 'gate_pending') {
    return <GatePendingPage />
  }

  if (pendingStartParam != null) {
    return <PageLoadingState message="Открываем…" className="min-h-dvh bg-(--tgui--bg_color)" />
  }

  return (
    <MentionProfileLookupBootstrap>
      <ComposeFeedPostProvider>
        <ScrollRestoreProvider>
          <AppRoutes />
        </ScrollRestoreProvider>
      </ComposeFeedPostProvider>
    </MentionProfileLookupBootstrap>
  )
}

export default function App() {
  useEffect(() => {
    if (getWebApp() != null) {
      document.documentElement.classList.add('tma-native-chrome')
    }
  }, [])

  return (
    <AppRoot appearance="dark">
      <ErrorBoundary fallback={<p className="p-4 text-(--tgui--text_color)">Что-то пошло не так.</p>}>
        <div className="filmony-theme min-h-dvh">
          <QueryProvider>
            <AuthProvider>
              <AuthWarmQueries />
              <TelegramMiniAppStartParamRedirect />
              <AppRoutesGate />
            </AuthProvider>
          </QueryProvider>
          <ScrollToTopFab />
        </div>
      </ErrorBoundary>
    </AppRoot>
  )
}
