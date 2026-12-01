import type { QualityReport } from '../lib/types'
import { dateLabel, number } from '../lib/format'
import { Icon } from './Icon'

const issueNames: Record<string, string> = {
  duplicate_record: 'Duplicate observation', conflicting_record: 'Conflicting observation',
  normalized_service: 'Service name normalized', normalized_region: 'Region normalized',
  missing_latency: 'Latency unavailable', invalid_cost: 'Cost unavailable',
  missing_service_day: 'Missing service-day', invalid_record: 'Invalid observation',
}

export function DataQuality({ quality }: { quality: QualityReport }) {
  const excluded = quality.duplicate_rows + quality.conflicting_rows + quality.invalid_rows
  return <section id="data-quality" className="panel quality-panel">
    <details>
      <summary className="quality-summary"><span className="quality-icon"><Icon name="shield" size={23} /></span><span><span className="summary-title">A clear view of imperfect data <span className="badge neutral">{quality.issues.length} notes</span></span><span className="summary-description">{number(quality.accepted_rows)} of {number(quality.source_rows)} records used · {excluded} excluded · {quality.missing_service_days} missing service-days</span></span><span className="quality-expand">Review data notes <Icon name="chevron" size={17} /></span></summary>
      <div className="quality-body">
        <p className="quality-scope">Entire dataset. This report stays the same when you filter the dashboard.</p>
        <div className="quality-cards">
          <div><strong>{quality.duplicate_rows + quality.conflicting_rows}</strong><span>duplicate or conflicting rows excluded</span></div>
          <div><strong>{quality.missing_cost_rows + quality.missing_latency_rows}</strong><span>metric values unavailable; kept as unknown</span></div>
          <div><strong>{quality.missing_service_days}</strong><span>service-days without usable observations</span></div>
        </div>
        <div className="table-scroll"><table className="quality-table"><caption className="sr-only">Data issues and how each was handled</caption><thead><tr><th scope="col">Issue</th><th scope="col">Date / service</th><th scope="col">Source row</th><th scope="col">How it was handled</th></tr></thead><tbody>{quality.issues.map((issue, index) => <tr key={`${issue.code}-${issue.row}-${index}`}><th scope="row">{issueNames[issue.code] ?? issue.code}</th><td>{issue.date ? dateLabel(issue.date) : '—'}<span className="cell-note">{issue.service ?? '—'}</span></td><td>{issue.row ?? '—'}</td><td>{issue.message}</td></tr>)}</tbody></table></div>
        <p className="quality-scope">Source rows refer to positions in the original JSON array. Missing observations are never assumed to mean zero traffic.</p>
      </div>
    </details>
  </section>
}
