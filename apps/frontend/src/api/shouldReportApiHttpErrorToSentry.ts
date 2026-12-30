/**
 * HTTP 503 from our API means a dependency/readiness gap (DB, proxy, etc.), not a frontend defect.
 */
export function shouldReportApiHttpErrorToSentry(status: number): boolean {
  return status >= 500 && status !== 503
}
