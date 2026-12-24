const moneyFormats = new Map<string, Intl.NumberFormat>()

// Prices come from the API in minor units (1999 = 19.99). Store prices of 0 read "Free"; documents pass free = false.
export function money(amount: number, currency = 'USD', free = true) {
  const code = currency.toUpperCase()
  let format = moneyFormats.get(code)
  if (!format) {
    format = new Intl.NumberFormat(undefined, { style: 'currency', currency: code })
    moneyFormats.set(code, format)
  }
  return amount === 0 && free ? 'Free' : format.format(amount / 100)
}

const dateFormat = new Intl.DateTimeFormat(undefined, { day: 'numeric', month: 'short', year: 'numeric' })

export function date(value?: string) {
  return value ? dateFormat.format(new Date(value)) : ''
}

export function year(value?: string) {
  return value ? new Date(value).getFullYear().toString() : ''
}

export function bytes(size: number) {
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0
  let n = size
  while (n >= 1024 && i < units.length - 1) {
    n /= 1024
    i++
  }
  return `${n.toFixed(i === 0 ? 0 : 1)} ${units[i]}`
}

export function plural(n: number, one: string, many = `${one}s`) {
  return `${n.toLocaleString()} ${n === 1 ? one : many}`
}

export function percent(share: number) {
  return `${Math.round(share * 100)}%`
}

const dateTimeFormat = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' })

export function dateTime(value?: string | null) {
  return value ? dateTimeFormat.format(new Date(value)) : ''
}

// Sentiment is scored 0 to 4 by Jev.
export function sentimentLabel(score: number) {
  if (score < 0.8) return 'Very negative'
  if (score < 1.6) return 'Negative'
  if (score < 2.4) return 'Mixed'
  if (score < 3.2) return 'Positive'
  return 'Very positive'
}
