import { init, reactRouterV6BrowserTracingIntegration, replayIntegration } from '@sentry/react'
import { useEffect } from 'react'
import {
  createRoutesFromChildren,
  matchRoutes,
  useLocation,
  useNavigationType,
} from 'react-router'

const dsn = import.meta.env.VITE_SENTRY_DSN?.trim() ?? ''

function apiOrigin(): string {
  return import.meta.env.VITE_API_ORIGIN?.trim().replace(/\/$/, '') ?? ''
}

function apiTraceTargets(): (string | RegExp)[] {
  const origin = apiOrigin()
  const targets: (string | RegExp)[] = [/^\//]
  if (origin !== '') {
    targets.push(origin)
  }
  return targets
}

function sentryTunnelPath(): string | undefined {
  const origin = apiOrigin()
  if (origin !== '') {
    return `${origin}/api/sentry-tunnel`
  }
  return '/api/sentry-tunnel'
}

if (dsn !== '') {
  const isProd = import.meta.env.PROD
  init({
    dsn,
    environment: isProd ? 'production' : 'development',
    release: import.meta.env.VITE_SENTRY_RELEASE?.trim() || undefined,
    tunnel: sentryTunnelPath(),
    integrations: [
      reactRouterV6BrowserTracingIntegration({
        useEffect,
        useLocation,
        useNavigationType,
        createRoutesFromChildren,
        matchRoutes,
      }),
      replayIntegration(),
    ],
    tracesSampleRate: isProd ? 0.1 : 1,
    replaysSessionSampleRate: isProd ? 0.05 : 0,
    replaysOnErrorSampleRate: isProd ? 1 : 0,
    tracePropagationTargets: apiTraceTargets(),
  })
}

export function isSentryEnabled(): boolean {
  return dsn !== ''
}