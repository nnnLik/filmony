export function coverMosaicFromPayload(
  slides: { kind: string; data: Record<string, unknown> }[],
): string[] {
  const cover = slides.find((item) => item.kind === 'cover')
  const raw = cover?.data.mosaic_posters
  if (!Array.isArray(raw)) return []
  return raw.filter((url): url is string => typeof url === 'string' && url.length > 0)
}