import { Suspense, type ReactNode } from 'react'

/** Lazy chunks load without a blocking full-page spinner (perf-first). */
export function LazyRoute({ children }: { children: ReactNode }) {
  return <Suspense fallback={null}>{children}</Suspense>
}