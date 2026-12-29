import { QueryClient } from '@tanstack/react-query'
import { describe, expect, it } from 'vitest'

import {
  restoreQueries,
  snapshotQueries,
} from '../optimisticQueryCache'
import { globalFeedQueryRootKey } from '../../feed/feedQueryKeys'

describe('optimisticQueryCache snapshot + restore', () => {
  it('restores previous data after a cache mutation', () => {
    const qc = new QueryClient()
    const key = [...globalFeedQueryRootKey, 'all', false] as const
    const before = {
      pages: [{ items: [{ kind: 'movie_card', id: 1 }], next_cursor: null }],
      pageParams: [null],
    }
    qc.setQueryData(key, before)

    const snapshot = snapshotQueries(qc, [globalFeedQueryRootKey])
    qc.setQueryData(key, {
      pages: [{ items: [{ kind: 'movie_card', id: 999 }], next_cursor: null }],
      pageParams: [null],
    })

    restoreQueries(qc, snapshot)
    expect(qc.getQueryData(key)).toEqual(before)
  })
})
