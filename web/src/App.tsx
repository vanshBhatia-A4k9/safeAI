import { lazy, Suspense, useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { getCatalog, getDashboard, getQuality } from './lib/api'
import type { Catalog, Dashboard, Filters, Insight, QualityReport } from './lib/types'
import { compact, dateLabel, dayCount, exportServices, latency, money, number, percent, recentRange } from './lib/format'
import { Icon } from './components/Icon'
import { ServiceTable } from './components/ServiceTable'
import { DataQuality } from './components/DataQuality'
import './App.css'

const emptyFilters: Filters = { service: '', region: '', from: '', to: '', q: '' }
const Charts = lazy(() => import('./components/Charts').then(module => ({ default: module.Charts })))
const errorMessage = (error: unknown) => error instanceof Error ? error.message : 'The Go API could not be reached.'

function InsightPanel({ insights, days, onSelect }: { insights: Insight[]; days: number; onSelect: (service: string) => void }) {
  if (insights.length === 0) return <section className="quiet-insight"><Icon name={days < 14 ? 'pulse' : 'check'} size={18} /><strong>{days < 14 ? 'More days needed for trend comparison' : 'No worsening trends flagged'}</strong><span>{days < 14 ? 'Select at least 14 days to compare two complete weeks.' : 'Comparisons require two complete seven-day windows.'}</span></section>
  const services = [...new Set(insights.map(insight => insight.service))]
  return <section className="insights" aria-label="Services needing attention">{services.map(service => {
    const signals = insights.filter(insight => insight.service === service)
    const period = signals[0]
    return <article className="insight-card" key={service}>
      <div className="insight-main"><span className="insight-icon"><Icon name="pulse" size={24} /></span><div><p className="eyebrow attention-label">WORTH A CLOSER LOOK</p><h2>{service} is getting worse</h2><p>Start with error logs and recent changes. {dateLabel(period.current_period.from)}–{dateLabel(period.current_period.to)} compared with {dateLabel(period.previous_period.from)}–{dateLabel(period.previous_period.to)}.</p></div><button className="button focus-button" onClick={() => onSelect(service)}>Focus on {service}</button></div>
      <div className="insight-signals">{signals.map(signal => <div className="insight-signal" key={signal.metric}><span>{signal.metric === 'error_rate_pct' ? 'Error rate' : 'Average daily p95'}</span><strong>{signal.metric === 'error_rate_pct' ? percent(signal.previous_value) : latency(signal.previous_value)}<span className="value-separator">to</span>{signal.metric === 'error_rate_pct' ? percent(signal.current_value) : latency(signal.current_value)}</strong><span className="signal-change">{signal.change_pp !== undefined ? `+${signal.change_pp.toFixed(2)} pp` : signal.change_pct !== null ? `+${Math.round(signal.change_pct)}%` : 'New increase'}</span></div>)}</div>
    </article>
  })}</section>
}

function App() {
  const [catalog, setCatalog] = useState<Catalog | null>(null)
  const [quality, setQuality] = useState<QualityReport | null>(null)
  const [dashboard, setDashboard] = useState<Dashboard | null>(null)
  const [draft, setDraft] = useState<Filters>(emptyFilters)
  const [applied, setApplied] = useState<Filters>(emptyFilters)
  const [bootstrapError, setBootstrapError] = useState('')
  const [dashboardError, setDashboardError] = useState('')
  const [validationError, setValidationError] = useState('')
  const [bootstrapVersion, setBootstrapVersion] = useState(0)
  const [requestVersion, setRequestVersion] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    setBootstrapError('')
    Promise.all([getCatalog(controller.signal), getQuality(controller.signal)])
      .then(([options, report]) => {
        if (controller.signal.aborted) return
        setCatalog(options)
        setQuality(report)
        const filters = { ...emptyFilters, ...options.date_range }
        setDraft(filters)
        setApplied(filters)
      })
      .catch(error => { if (!controller.signal.aborted) setBootstrapError(errorMessage(error)) })
    return () => controller.abort()
  }, [bootstrapVersion])

  useEffect(() => {
    if (!catalog) return
    const controller = new AbortController()
    setDashboard(null)
    setDashboardError('')
    getDashboard(applied, controller.signal)
      .then(data => { if (!controller.signal.aborted) setDashboard(data) })
      .catch(error => { if (!controller.signal.aborted) setDashboardError(errorMessage(error)) })
    return () => controller.abort()
  }, [catalog, applied, requestVersion])

  const apply = (filters: Filters) => {
    if (filters.from && filters.to && filters.from > filters.to) { setValidationError('Start date must be on or before end date.'); return }
    setValidationError('')
    setDashboard(null)
    setDraft(filters)
    setApplied(filters)
  }
  const reset = () => { if (catalog) apply({ ...emptyFilters, ...catalog.date_range }) }
  const selectService = (service: string) => {
    apply({ ...applied, service, q: '' })
    document.getElementById('overview')?.scrollIntoView({ block: 'start' })
  }
  const submit = (event: FormEvent<HTMLFormElement>) => { event.preventDefault(); apply(draft) }
  const dirty = JSON.stringify(draft) !== JSON.stringify(applied)
  const range = catalog ? { from: applied.from || catalog.date_range.from, to: applied.to || catalog.date_range.to } : null
  const loading = !bootstrapError && !dashboardError && !dashboard

  return <>
    <a className="skip-link" href="#overview">Skip to dashboard</a>
    <header className="topbar"><div className="topbar-inner"><a className="brand" href="#overview" aria-label="SafeAI operations overview"><span className="brand-symbol"><Icon name="pulse" size={26} /></span><span>safe<span className="brand-ai">ai</span></span><span className="brand-divider" /><span className="brand-product">Operations</span></a><nav aria-label="Dashboard sections"><a className="nav-active" href="#overview">Overview</a><a href="#services">Services</a><a href="#data-quality">Data quality</a></nav><span className="dataset-label">{catalog ? `${dayCount(catalog.date_range)}-day usage snapshot` : 'Usage snapshot'}</span></div></header>
    <main id="overview" className="dashboard">
      <div className="page-heading"><div><p className="eyebrow">SERVICE INTELLIGENCE</p><h1>Service overview</h1><p>Usage, reliability, and cost. Know where to look next.</p></div><div className="heading-actions">{catalog && <span className="reporting-date">Reporting through<strong>{dateLabel(catalog.date_range.to, true)}</strong></span>}<button className="button" disabled={!dashboard || dashboard.summary.records === 0 || !range} onClick={() => { if (dashboard && range) exportServices(dashboard.services, range) }}><Icon name="download" size={17} />Export CSV</button></div></div>

      {catalog && <section className="filter-panel" aria-label="Filter dashboard"><form onSubmit={submit}>
        <div className="filter-fields"><label>Service<div className="select-wrap"><select aria-label="Service" value={draft.service} onChange={event => setDraft({ ...draft, service: event.target.value })}><option value="">All services</option>{catalog.services.map(service => <option key={service}>{service}</option>)}</select><Icon name="chevron" size={16} /></div></label>
          <label>Region<div className="select-wrap"><select aria-label="Region" value={draft.region} onChange={event => setDraft({ ...draft, region: event.target.value })}><option value="">All regions</option>{catalog.regions.map(region => <option key={region}>{region}</option>)}</select><Icon name="chevron" size={16} /></div></label>
          <label className="search-field">Search<div className="search-wrap"><Icon name="search" size={17} /><input type="search" aria-label="Search services or regions" placeholder="Service or region" value={draft.q} onChange={event => setDraft({ ...draft, q: event.target.value })} /></div></label>
          <label>From<input type="date" aria-label="From date" min={catalog.date_range.from} max={catalog.date_range.to} value={draft.from} onChange={event => setDraft({ ...draft, from: event.target.value })} /></label><label>To<input type="date" aria-label="To date" min={catalog.date_range.from} max={catalog.date_range.to} value={draft.to} onChange={event => setDraft({ ...draft, to: event.target.value })} /></label>
          <button type="submit" className="button primary" disabled={loading}>Apply filters</button></div>
        <div className="filter-bottom"><div className="period-presets"><span>Period</span>{[0, 14, 7].map(days => {
          const preset = days ? recentRange(catalog.date_range, days) : catalog.date_range
          return <button type="button" key={days} className={applied.from === preset.from && applied.to === preset.to ? 'preset active' : 'preset'} aria-pressed={applied.from === preset.from && applied.to === preset.to} onClick={() => apply({ ...draft, ...preset })}>{days ? `Last ${days} days` : 'Full period'}</button>
        })}</div><div className="filter-feedback">{dirty && <span>Unapplied changes</span>}<button type="button" className="text-button" onClick={reset}>Reset filters</button></div></div>
        {validationError && <p className="validation-error" role="alert">{validationError}</p>}
      </form></section>}

      {(bootstrapError || dashboardError) && <section className="state-panel error-panel" role="alert"><Icon name="alert" size={28} /><h2>Couldn’t load the dashboard</h2><p>{bootstrapError || dashboardError}</p><p>Check the API output in the terminal running make dev.</p><button className="button" onClick={() => bootstrapError ? setBootstrapVersion(value => value + 1) : setRequestVersion(value => value + 1)}><Icon name="refresh" size={17} />Try again</button></section>}
      {loading && <section className="loading-state" role="status" aria-live="polite"><span className="loading-bar" /><h2>Preparing your service overview</h2><p>Loading validated usage from the Go API…</p></section>}
      {dashboard && range && (dashboard.summary.records === 0 ? <section className="state-panel"><Icon name="search" size={30} /><h2>No observations match these filters</h2><p>Try a different service, region, search term, or date range.</p><button className="button primary" onClick={reset}>Reset filters</button></section> : <>
        <div className="selection-heading"><p><strong>{applied.service || 'All services'}</strong><span className="selection-divider">/</span>{dateLabel(range.from)} – {dateLabel(range.to, true)}</p><span>{number(dashboard.summary.records)} usable records · {dashboard.services.length} {dashboard.services.length === 1 ? 'service' : 'services'}</span></div>
        <section className="metric-grid" aria-label="Key metrics">
          <article className="metric-card"><div className="metric-label"><span>Total requests</span><span className="metric-icon requests-icon"><Icon name="pulse" size={19} /></span></div><strong className="metric-value">{compact(dashboard.summary.requests)}</strong><p>{number(dashboard.summary.requests)} requests across {dashboard.services.length} {dashboard.services.length === 1 ? 'service' : 'services'}</p></article>
          <article className="metric-card"><div className="metric-label"><span>Error rate</span><span className="metric-icon errors-icon"><Icon name="shield" size={19} /></span></div><strong className="metric-value">{percent(dashboard.summary.error_rate_pct)}</strong><p>{number(dashboard.summary.errors)} errors · weighted by request volume</p></article>
          <article className="metric-card"><div className="metric-label"><span>Known cost {dashboard.summary.cost_samples < dashboard.summary.records && <span className="badge warning">Partial</span>}</span><span className="metric-icon cost-icon"><Icon name="cost" size={19} /></span></div><strong className="metric-value">{money(dashboard.summary.cost_usd)}</strong><p>{dashboard.summary.cost_samples}/{dashboard.summary.records} records with reported costs · USD</p></article>
        </section>
        <InsightPanel insights={dashboard.insights} days={dayCount(range)} onSelect={selectService} />
        <Suspense fallback={<div className="chart-loading" role="status">Loading charts…</div>}><Charts daily={dashboard.daily} range={range} /></Suspense>
        <ServiceTable services={dashboard.services} summary={dashboard.summary} insights={dashboard.insights} onSelect={selectService} />
      </>)}
      {quality && <DataQuality quality={quality} />}
      <footer className="page-footer"><span><Icon name="shield" size={15} />Built from validated observations. Missing values stay unknown.</span><span>SafeAI · Operations dashboard</span></footer>
    </main>
  </>
}

export default App
