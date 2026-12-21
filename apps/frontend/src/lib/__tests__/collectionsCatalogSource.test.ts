import { describe, expect, it } from 'vitest'

import {
  applyCollectionsCatalogSourceToSearchParams,
  collectionKindForCatalogSource,
  collectionsCatalogEmptyMessage,
  collectionsCatalogSourceFromSearchParams,
  collectionsCatalogSourceLabel,
  collectionsCatalogSubtitle,
} from '../collectionsCatalogSource'

describe('collectionsCatalogSource', () => {
  it('maps letterboxd tab to evergreen kind', () => {
    expect(collectionKindForCatalogSource('letterboxd')).toBe('evergreen')
  })

  it('maps oscars tab to seasonal kind', () => {
    expect(collectionKindForCatalogSource('oscars')).toBe('seasonal')
  })

  it('maps directors tab to director kind', () => {
    expect(collectionKindForCatalogSource('directors')).toBe('director')
  })

  it('provides human labels', () => {
    expect(collectionsCatalogSourceLabel('letterboxd')).toBe('Letterboxd')
    expect(collectionsCatalogSourceLabel('oscars')).toBe('Оскары')
    expect(collectionsCatalogSourceLabel('directors')).toBe('Режиссёры')
  })

  it('provides tab-specific copy', () => {
    expect(collectionsCatalogEmptyMessage('letterboxd')).toContain('Letterboxd')
    expect(collectionsCatalogEmptyMessage('oscars')).toContain('Оскар')
    expect(collectionsCatalogEmptyMessage('directors')).toContain('режиссёров')
    expect(collectionsCatalogSubtitle('letterboxd')).toContain('Letterboxd')
    expect(collectionsCatalogSubtitle('oscars')).toContain('Оскар')
    expect(collectionsCatalogSubtitle('directors')).toContain('Фильмографии')
    expect(collectionsCatalogSubtitle('letterboxd')).toContain('закрывай')
  })

  it('reads source from URL search params', () => {
    expect(collectionsCatalogSourceFromSearchParams(new URLSearchParams())).toBe('letterboxd')
    expect(
      collectionsCatalogSourceFromSearchParams(new URLSearchParams('source=oscars')),
    ).toBe('oscars')
    expect(
      collectionsCatalogSourceFromSearchParams(new URLSearchParams('source=directors')),
    ).toBe('directors')
    expect(
      collectionsCatalogSourceFromSearchParams(new URLSearchParams('source=invalid')),
    ).toBe('letterboxd')
  })

  it('writes source to URL search params', () => {
    expect(
      applyCollectionsCatalogSourceToSearchParams(
        new URLSearchParams('foo=1'),
        'directors',
      ).toString(),
    ).toBe('foo=1&source=directors')
    expect(
      applyCollectionsCatalogSourceToSearchParams(
        new URLSearchParams('source=directors'),
        'letterboxd',
      ).toString(),
    ).toBe('')
  })
})
