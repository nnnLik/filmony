const MONTH_NAMES_NOMINATIVE = [
  '',
  'январь',
  'февраль',
  'март',
  'апрель',
  'май',
  'июнь',
  'июль',
  'август',
  'сентябрь',
  'октябрь',
  'ноябрь',
  'декабрь',
] as const

const MONTH_NAMES_SHORT = [
  '',
  'янв',
  'фев',
  'мар',
  'апр',
  'май',
  'июн',
  'июл',
  'авг',
  'сен',
  'окт',
  'ноя',
  'дек',
] as const

export function yearRecapMonthNominative(month: number): string {
  if (month < 1 || month > 12) return String(month)
  return MONTH_NAMES_NOMINATIVE[month] ?? String(month)
}

export function yearRecapMonthShort(month: number): string {
  if (month < 1 || month > 12) return String(month)
  return MONTH_NAMES_SHORT[month] ?? String(month)
}