/** Sticky mini header on film detail after the poster scrolls away. */
export function shouldShowStickyBar(scrollY: number, posterHeight: number): boolean {
  if (posterHeight <= 0) {
    return scrollY > 0
  }
  return scrollY > posterHeight
}
