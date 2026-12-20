type ContainerEntry = { id: string; element: HTMLElement }

const registry = new Map<string, ContainerEntry>()

export function setScrollContainerEntry(id: string, element: HTMLElement): void {
  registry.set(id, { id, element })
}

export function deleteScrollContainerEntry(id: string): void {
  registry.delete(id)
}

export function getScrollContainerFromRegistry(id: string): HTMLElement | null {
  return registry.get(id)?.element ?? null
}

export function readMaxRegisteredContainerScrollTop(): number {
  let max = 0
  for (const entry of registry.values()) {
    max = Math.max(max, entry.element.scrollTop)
  }
  return max
}
