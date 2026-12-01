import type { DailyMetrics, DateRange, ServiceMetrics } from './types'

const numberFormat = new Intl.NumberFormat('en-US')
const compactFormat = new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 2 })
const moneyFormat = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' })
export const number = (value: number) => numberFormat.format(value)
export const compact = (value: number) => compactFormat.format(value)
export const money = (value: number | null) => value === null ? '—' : moneyFormat.format(value)
export const percent = (value: number | null) => value === null ? '—' : `${value.toFixed(2)}%`
export const latency = (value: number | null) => value === null ? '—' : `${number(Math.round(value))} ms`
export function dateLabel(value: string, full = false) {
  return new Intl.DateTimeFormat('en-US', {
    month: 'short', day: 'numeric', ...(full ? { year: 'numeric' } as const : {}), timeZone: 'UTC',
  }).format(new Date(`${value}T00:00:00Z`))
}
export function dayCount(range: DateRange) {
  return Math.round((Date.parse(range.to) - Date.parse(range.from)) / 86_400_000) + 1
}
export function recentRange(range: DateRange, days: number): DateRange {
  const start = new Date(`${range.to}T00:00:00Z`)
  start.setUTCDate(start.getUTCDate() - days + 1)
  return { from: [range.from, start.toISOString().slice(0, 10)].sort()[1], to: range.to }
}

// Calendar padding makes absent observations visible as gaps, never zero traffic.
export function chartDays(daily: DailyMetrics[], range: DateRange) {
  const byDate = new Map(daily.map(day => [day.date, day]))
  const points = []
  for (const day = new Date(`${range.from}T00:00:00Z`); day.toISOString().slice(0, 10) <= range.to; day.setUTCDate(day.getUTCDate() + 1)) {
    const date = day.toISOString().slice(0, 10)
    const observation = byDate.get(date)
    points.push({ date, requests: observation?.requests ?? null, error_rate_pct: observation?.error_rate_pct ?? null })
  }
  return points
}

export function servicesCSV(services: ServiceMetrics[], range: DateRange) {
  const columns = ['service', 'regions', 'requests', 'errors', 'error_rate_pct', 'avg_daily_p95_ms', 'p95_samples', 'cost_usd', 'cost_samples', 'records', 'from', 'to']
  const escape = (value: unknown) => {
    let text = value === null ? '' : String(value)
    if (/^[=+\-@]/.test(text)) text = `'${text}`
    return `"${text.replaceAll('"', '""')}"`
  }
  const rows = services.map(row => [row.service, row.regions.join('; '), row.requests, row.errors, row.error_rate_pct,
    row.avg_daily_p95_ms, row.p95_samples, row.cost_usd, row.cost_samples, row.records, range.from, range.to])
  return [columns, ...rows].map(row => row.map(escape).join(',')).join('\r\n')
}

export function exportServices(services: ServiceMetrics[], range: DateRange) {
  const csv = servicesCSV(services, range)
  const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `service-usage-${range.from}-to-${range.to}.csv`
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
