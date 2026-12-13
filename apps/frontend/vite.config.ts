import path from 'node:path'
import { sentryVitePlugin } from '@sentry/bundler-plugins/vite'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

import { cloudflare } from '@cloudflare/vite-plugin'
import type { PluginOption } from 'vite'

const envDir = path.resolve(import.meta.dirname, '../vars')

const DEFAULT_DEV_API_PROXY_TARGET = 'http://filmony-api.localhost:5080'

function normalizeApiOrigin(raw: string | undefined): string {
  return (raw ?? '')
    .replace(/^\uFEFF/, '')
    .trim()
    .replace(/\/$/, '')
}

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, envDir, '')
  const clientOrigin = normalizeApiOrigin(env.VITE_API_ORIGIN)
  const proxyTarget = clientOrigin || DEFAULT_DEV_API_PROXY_TARGET

  const plugins: PluginOption[] = [react(), tailwindcss(), cloudflare()]
  const sentryAuth = env.SENTRY_AUTH_TOKEN?.trim() ?? ''
  if (sentryAuth !== '') {
    plugins.push(
      sentryVitePlugin({
        org: 'homelab-infra',
        project: 'filmony-frontend',
        authToken: sentryAuth,
        release: env.VITE_SENTRY_RELEASE
          ? { name: env.VITE_SENTRY_RELEASE }
          : undefined,
      }),
    )
  }

  const proxy = {
    '/api': {
      target: proxyTarget,
      changeOrigin: true,
      secure: false,
    },
  }

  return {
    envDir,
    plugins,
    build: {
      chunkSizeWarningLimit: 550,
      rollupOptions: {
        output: {
          manualChunks(id) {
            if (!id.includes('node_modules')) return undefined
            if (id.includes('react-router')) return 'vendor-router'
            if (id.includes('@tanstack/react-query')) return 'vendor-query'
            if (id.includes('@telegram-apps')) return 'vendor-telegram'
            if (id.includes('react-dom') || id.includes('scheduler')) return 'vendor-react'
            if (id.includes('/node_modules/react/') || id.includes('\\node_modules\\react\\')) {
              return 'vendor-react'
            }
            return undefined
          },
        },
      },
    },
    server: {
      proxy,
      host: true,
      port: 5176,
      allowedHosts: ['localhost', '127.0.0.1', 'filmony.localhost']
    },
    preview: { proxy },
  };
})
