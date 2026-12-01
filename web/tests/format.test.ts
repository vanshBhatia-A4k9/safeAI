import assert from 'node:assert/strict'
import test from 'node:test'
import { chartDays, dateLabel, dayCount, money, percent, recentRange, servicesCSV } from '../src/lib/format.ts'
import type { DailyMetrics, ServiceMetrics } from '../src/lib/types.ts'

const metrics = { records: 1, requests: 0, errors: 0, error_rate_pct: null,
  cost_usd: null, cost_samples: 0, avg_daily_p95_ms: null, p95_samples: 0 }

test('graphs distinguish a missing day from a reported zero', () => {
  const days: DailyMetrics[] = [
    { ...metrics, date: '2026-10-18', requests: 100, errors: 1, error_rate_pct: 1 },
    { ...metrics, date: '2026-10-20', requests: 0 },
  ]
  assert.deepEqual(chartDays(days, { from: '2026-10-18', to: '2026-10-20' }), [
    { date: '2026-10-18', requests: 100, error_rate_pct: 1 },
    { date: '2026-10-19', requests: null, error_rate_pct: null },
    { date: '2026-10-20', requests: 0, error_rate_pct: null },
  ])
})

test('presets count inclusive calendar days and stay inside the dataset', () => {
  assert.deepEqual(recentRange({ from: '2026-10-01', to: '2026-10-30' }, 7), { from: '2026-10-24', to: '2026-10-30' })
  assert.deepEqual(recentRange({ from: '2026-10-28', to: '2026-10-30' }, 7), { from: '2026-10-28', to: '2026-10-30' })
  assert.deepEqual(recentRange({ from: '2026-09-01', to: '2026-10-02' }, 7), { from: '2026-09-26', to: '2026-10-02' })
  assert.equal(dayCount({ from: '2026-10-01', to: '2026-10-30' }), 30)
  assert.equal(dateLabel('2026-10-01'), 'Oct 1')
})

test('unknown metrics stay visibly different from real zero values', () => {
  assert.equal(percent(null), '—')
  assert.equal(percent(0), '0.00%')
  assert.equal(money(null), '—')
  assert.equal(money(0), '$0.00')
})

test('CSV preserves nulls, coverage, reporting dates, and escaped service names', () => {
  const service: ServiceMetrics = { ...metrics, service: '=untrusted,"service"', regions: ['ap-south-1'], requests: 100 }
  const lines = servicesCSV([service], { from: '2026-10-01', to: '2026-10-30' }).split('\r\n')
  assert.equal(lines.length, 2)
  assert.ok(lines[0].includes('"cost_samples","records","from","to"'))
  assert.ok(lines[1].startsWith('"\'=untrusted,""service""","ap-south-1","100","0","","","0","","0","1"'))
  assert.ok(lines[1].endsWith('"2026-10-01","2026-10-30"'))
})
