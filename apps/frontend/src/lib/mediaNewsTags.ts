/**
 * Теги для карточек СМИ-новостей (источник + тип материала по заголовку).
 */

const TOPIC_RULES: ReadonlyArray<{ needle: string; tag: string }> = [
  { needle: 'трейлер', tag: 'трейлер' },
  { needle: 'тизер', tag: 'трейлер' },
  { needle: 'теaser', tag: 'трейлер' },
  { needle: 'trailer', tag: 'трейлер' },
  { needle: 'реклама', tag: 'трейлер' },
  { needle: 'реценз', tag: 'рецензия' },
  { needle: 'обзор', tag: 'рецензия' },
  { needle: 'интервью', tag: 'интервью' },
  { needle: 'премьер', tag: 'премьера' },
  { needle: 'фестивал', tag: 'фестиваль' },
  { needle: 'касс', tag: 'прокат' },
  { needle: 'прокат', tag: 'прокат' },
  { needle: 'сериал', tag: 'сериал' },
  { needle: 'сезон', tag: 'сериал' },
]

/** Slug источника → короткий тег в нижнем регистре. */
export function mediaNewsSourceTag(sourceSlug: string): string {
  const slug = sourceSlug.trim().toLowerCase()
  switch (slug) {
    case 'kinopoisk':
      return 'kinopoisk'
    case 'film_ru':
      return 'film.ru'
    case 'kg_portal':
      return 'kg-portal'
    default:
      return slug.replaceAll('_', '-')
  }
}

function topicTagFromTitle(title: string): string | null {
  const lower = title.trim().toLowerCase()
  if (lower === '') return null
  for (const rule of TOPIC_RULES) {
    if (lower.includes(rule.needle)) {
      return rule.tag
    }
  }
  return null
}

const PRIMARY_TYPE_LABELS: Record<string, string> = {
  трейлер: 'Трейлер',
  рецензия: 'Рецензия',
  интервью: 'Интервью',
  премьера: 'Премьера',
  фестиваль: 'Фестиваль',
  прокат: 'Прокат',
  сериал: 'Сериал',
}

/** Single content-type label for feed header (Трейлер / Новость / …). */
export function mediaNewsPrimaryTypeLabel(title: string): string {
  const topic = topicTagFromTitle(title)
  if (topic != null && PRIMARY_TYPE_LABELS[topic] != null) {
    return PRIMARY_TYPE_LABELS[topic]
  }
  return 'Новость'
}

export function mediaNewsSourceDisplayLabel(
  sourceSlug: string,
  sourceLabel?: string | null,
): string {
  const fromApi = sourceLabel?.trim()
  if (fromApi != null && fromApi !== '') {
    return fromApi
  }
  const slug = mediaNewsSourceTag(sourceSlug)
  if (slug === 'kinopoisk') return 'Кинопоиск'
  if (slug === 'film.ru') return 'Film.ru'
  if (slug === 'kg-portal') return 'KG Portal'
  return slug
}

/** Теги для UI: всегда «новость», источник, опционально тема из заголовка. */
export function mediaNewsDisplayTags(sourceSlug: string, title: string): string[] {
  const tags = ['новость', mediaNewsSourceTag(sourceSlug)]
  const topic = topicTagFromTitle(title)
  if (topic != null && !tags.includes(topic)) {
    tags.push(topic)
  }
  return tags
}
