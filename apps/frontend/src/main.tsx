import './instrument'

import { init, isTMA } from '@telegram-apps/sdk'
import { reactErrorHandler } from '@sentry/react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'

import App from './App'
import { applyEarlyStartParamPathReplace } from './lib/miniAppCardDeepLink'
import { injectApiPreconnect } from './lib/injectApiPreconnect'
import { warmAppCachesOnBoot } from './lib/warmAppCaches'
import './index.css'

injectApiPreconnect()
warmAppCachesOnBoot()

if (isTMA()) {
  init()
  applyEarlyStartParamPathReplace()
}

if (import.meta.env.DEV) {
  void import('eruda')
    .then((m) => {
      m.default.init()
    })
    .catch(() => {
      console.error('Failed to load Eruda')
    })
}

createRoot(document.getElementById('root')!, {
  onUncaughtError: reactErrorHandler((error, errorInfo) => {
    console.error('Uncaught error', error, errorInfo.componentStack)
  }),
  onCaughtError: reactErrorHandler(),
  onRecoverableError: reactErrorHandler(),
}).render(
  <StrictMode>
    <BrowserRouter>
      <App />
    </BrowserRouter>
  </StrictMode>,
)
