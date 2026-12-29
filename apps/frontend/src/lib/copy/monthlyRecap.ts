export const monthlyRecapCopy = {
  volume: 'Объём',
  top: 'Топ месяца',
  taste: 'Вкус',
  people: 'Люди',
  rhythm: 'Ритм',
  compare: 'Сравнение',
  againstCrowd: 'Против толпы',
  surprise: 'Редкость',
  director: 'Режиссёр',
  actor: 'Актёр',
  share: 'Поделиться',
  copied: 'Ссылка скопирована',
  copyFailed: 'Не удалось скопировать',
  hide: 'Скрыть',
  showInProfile: 'Показать в профиле',
  close: 'Закрыть',
  back: 'Назад',
  next: 'Далее',
  done: 'Готово',
  weekdays: ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'] as const,
}

export function pickCopyVariant(seed: string, salt: string, variants: readonly string[]): string {
  if (variants.length === 0) return ''
  const index = hashSeed(`${seed}:${salt}`) % variants.length
  return variants[index] ?? variants[0] ?? ''
}

export function hashSeed(seed: string): number {
  let hash = 2166136261
  for (let i = 0; i < seed.length; i += 1) {
    hash ^= seed.charCodeAt(i)
    hash = Math.imul(hash, 16777619)
  }
  return hash >>> 0
}

export function monthlyRecapSeed(userId: string | null | undefined, year: number, month: number): string {
  return `${userId ?? 'anon'}:${year}:${String(month).padStart(2, '0')}`
}

export function coverLead(totalRated: number, seed: string): string {
  if (totalRated <= 1) {
    return pickCopyVariant(seed, 'cover-quiet', [
      'Один фильм — уже месяц.',
      'Тихий месяц. Одна оценка.',
      'Короткий месяц, зато свой.',
    ])
  }
  if (totalRated <= 3) {
    return pickCopyVariant(seed, 'cover-small', [
      'Небольшой месяц. Этого достаточно.',
      'Мало оценок, зато честно.',
      'Короткий список, ясный след.',
    ])
  }
  return pickCopyVariant(seed, 'cover-busy', [
    'Месяц уже сложился.',
    'Вот что осталось от этих недель.',
    'Оценки месяца на одном экране.',
  ])
}

export function volumeLead(totalRated: number, seed: string): string {
  if (totalRated <= 2) {
    return pickCopyVariant(seed, 'volume-quiet', [
      'Столько успели оценить.',
      'Тихий объём, без гонки.',
    ])
  }
  return pickCopyVariant(seed, 'volume-busy', [
    'Столько карточек закрыли в этом месяце.',
    'Объём месяца без сравнений.',
    'Цифра месяца.',
  ])
}

export function rhythmLead(peakWeekday: string, seed: string): string {
  return pickCopyVariant(seed, 'rhythm', [
    `Чаще всего оценки падали на ${peakWeekday}.`,
    `Пик недели — ${peakWeekday}.`,
    `${peakWeekday} собрал больше всего оценок.`,
  ])
}

export function compareLead(delta: number, seed: string): string {
  if (delta > 0) {
    return pickCopyVariant(seed, 'compare-up', [
      'Больше, чем в прошлом месяце.',
      'Этот месяц плотнее предыдущего.',
    ])
  }
  if (delta < 0) {
    return pickCopyVariant(seed, 'compare-down', [
      'Спокойнее, чем в прошлом месяце.',
      'Меньше оценок, чем месяцем раньше.',
    ])
  }
  return pickCopyVariant(seed, 'compare-same', [
    'Столько же, сколько в прошлом месяце.',
    'Объём совпал с прошлым месяцем.',
  ])
}

export function againstCrowdLead(avgDelta: number | null, seed: string): string {
  if (avgDelta != null && avgDelta >= 1) {
    return pickCopyVariant(seed, 'crowd-high', [
      'Вы ставили выше внешних оценок.',
      'Ваши оценки чаще были щедрее.',
    ])
  }
  if (avgDelta != null && avgDelta <= -1) {
    return pickCopyVariant(seed, 'crowd-low', [
      'Вы ставили строже внешних оценок.',
      'Ваши оценки чаще были ниже.',
    ])
  }
  return pickCopyVariant(seed, 'crowd-near', [
    'Ваши оценки близки к внешним.',
    'С толпой в этом месяце почти совпали.',
  ])
}

export function finaleQuestion(nextMonthLabel: string): string {
  return `Что посмотрим в ${nextMonthLabel.toLowerCase()}?`
}

export function nextMonthLabel(month: number): string {
  const names = [
    '',
    'январе',
    'феврале',
    'марте',
    'апреле',
    'мае',
    'июне',
    'июле',
    'августе',
    'сентябре',
    'октябре',
    'ноябре',
    'декабре',
  ]
  const next = month === 12 ? 1 : month + 1
  return names[next] ?? ''
}
