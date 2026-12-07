/** Sanitize post-login redirect target — blocks open redirects. */
export function sanitizeReturnTo(raw: string | null): string {
  if (!raw) {
    return '/'
  }
  // Reject backslashes and control characters: `/\evil.com` and `%5C` tricks
  // resolve to a cross-origin URL in some parsers.
  // eslint-disable-next-line no-control-regex
  if (/[\\\u0000-\u001f]/.test(raw)) {
    return '/'
  }
  if (!raw.startsWith('/') || raw.startsWith('//')) {
    return '/'
  }
  let url: URL
  try {
    url = new URL(raw, window.location.origin)
  } catch {
    return '/'
  }
  if (url.origin !== window.location.origin) {
    return '/'
  }
  return `${url.pathname}${url.search}${url.hash}`
}