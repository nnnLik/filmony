import { describe, expect, it } from 'vitest'

import { shouldReportApiHttpErrorToSentry } from './shouldReportApiHttpErrorToSentry'

describe('shouldReportApiHttpErrorToSentry', () => {
  it('skips 503 service unavailable', () => {
    expect(shouldReportApiHttpErrorToSentry(503)).toBe(false)
  })

  it('reports other 5xx', () => {
    expect(shouldReportApiHttpErrorToSentry(500)).toBe(true)
    expect(shouldReportApiHttpErrorToSentry(502)).toBe(true)
    expect(shouldReportApiHttpErrorToSentry(504)).toBe(true)
  })

  it('does not report sub-500', () => {
    expect(shouldReportApiHttpErrorToSentry(404)).toBe(false)
    expect(shouldReportApiHttpErrorToSentry(499)).toBe(false)
  })
})
