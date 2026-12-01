import { useState } from 'react'
import type { Insight, Metrics, ServiceMetrics } from '../lib/types'
import { latency, money, number, percent } from '../lib/format'
import { Icon } from './Icon'

type SortKey = 'service' | 'requests' | 'error_rate_pct' | 'avg_daily_p95_ms' | 'cost_usd'
const columns: { key: SortKey; label: string }[] = [
  { key: 'service', label: 'Service' }, { key: 'requests', label: 'Requests' },
  { key: 'error_rate_pct', label: 'Error rate' }, { key: 'avg_daily_p95_ms', label: 'Avg. daily p95' },
  { key: 'cost_usd', label: 'Known cost' },
]

function Cost({ metrics }: { metrics: Metrics }) {
  return <>{money(metrics.cost_usd)}{metrics.cost_samples < metrics.records && <span className="cell-note">{metrics.cost_samples}/{metrics.records} reported</span>}</>
}

export function ServiceTable({ services, summary, insights, onSelect }: {
  services: ServiceMetrics[]; summary: Metrics; insights: Insight[]; onSelect: (service: string) => void
}) {
  const [sort, setSort] = useState<{ key: SortKey; ascending: boolean }>({ key: 'error_rate_pct', ascending: false })
  const flagged = new Set(insights.map(insight => insight.service))
  const sorted = [...services].sort((a, b) => {
    const left = a[sort.key], right = b[sort.key]
    if (left === null) return right === null ? 0 : 1
    if (right === null) return -1
    const compare = typeof left === 'string' && typeof right === 'string' ? left.localeCompare(right) : Number(left) - Number(right)
    return (sort.ascending ? compare : -compare) || a.service.localeCompare(b.service)
  })
  return <section id="services" className="panel services-panel">
    <div className="panel-heading"><div><h2>Service breakdown <span className="count-badge">{services.length}</span></h2><p>Select a service to focus the entire dashboard.</p></div><span className="secondary-label">Sorted by {columns.find(column => column.key === sort.key)?.label.toLowerCase()}</span></div>
    <div className="table-scroll"><table className="service-table"><caption className="sr-only">Service usage, reliability, latency, and cost. Column headers sort the table.</caption>
      <thead><tr>{columns.map(column => <th key={column.key} scope="col" aria-sort={sort.key === column.key ? (sort.ascending ? 'ascending' : 'descending') : 'none'}><button className={sort.key === column.key ? 'sort-button active' : 'sort-button'} onClick={() => setSort({ key: column.key, ascending: sort.key === column.key ? !sort.ascending : column.key === 'service' })}>{column.label}<Icon name="sort" size={13} /></button></th>)}<th scope="col">Trend signal</th></tr></thead>
      <tbody>{sorted.map(service => <tr key={service.service} className={flagged.has(service.service) ? 'flagged-row' : ''}>
        <th scope="row"><button className="service-link" onClick={() => onSelect(service.service)}>{service.service}</button><span className="service-region">{service.regions.join(', ')}</span></th>
        <td>{number(service.requests)}</td><td className={flagged.has(service.service) ? 'attention-value' : ''}>{percent(service.error_rate_pct)}</td>
        <td>{latency(service.avg_daily_p95_ms)}{service.p95_samples < service.records && <span className="cell-note">{service.p95_samples}/{service.records} reported</span>}</td>
        <td><Cost metrics={service} /></td><td>{flagged.has(service.service) ? <span className="badge warning"><Icon name="pulse" size={13} />Worsening</span> : <span className="no-signal">No signal</span>}</td>
      </tr>)}</tbody>
      <tfoot><tr><th scope="row">Selection total</th><td>{number(summary.requests)}</td><td>{percent(summary.error_rate_pct)}</td><td>{latency(summary.avg_daily_p95_ms)}</td><td><Cost metrics={summary} /></td><td>{summary.records} records</td></tr></tfoot>
    </table></div>
    <div className="table-footnote">Error rates are weighted by requests. Average daily p95 is a mean of reported daily percentiles, not a period-wide p95.</div>
  </section>
}
