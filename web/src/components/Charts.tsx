import { Area, AreaChart, CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import type { DailyMetrics, DateRange } from '../lib/types'
import { chartDays, compact, dateLabel, money, number, percent } from '../lib/format'

const axis = { tickLine: false, axisLine: false, tick: { fill: '#758196', fontSize: 12 }, minTickGap: 26 }
const tooltipStyle = { background: '#142138', border: 'none', borderRadius: 8, color: '#fff', fontSize: 14, padding: '10px 14px' }

export function Charts({ daily, range }: { daily: DailyMetrics[]; range: DateRange }) {
  const points = chartDays(daily, range)
  return <>
    <section className="charts-grid" aria-label="Daily usage charts">
      <article className="panel chart-panel">
        <div className="panel-heading"><div><h2>Request volume</h2><p>Daily requests across your selection</p></div><span className="legend"><i className="legend-swatch blue" />Requests</span></div>
        <div className="chart" aria-label="Daily request volume graph">
          <ResponsiveContainer width="100%" height="100%" minWidth={0}>
            <AreaChart data={points} syncId="usage" margin={{ top: 14, right: 12, bottom: 4, left: -10 }} accessibilityLayer>
              <defs><linearGradient id="requests-fill" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stopColor="#4676ed" stopOpacity={0.2} /><stop offset="100%" stopColor="#4676ed" stopOpacity={0.01} /></linearGradient></defs>
              <CartesianGrid vertical={false} stroke="#edf0f5" strokeDasharray="3 4" />
              <XAxis dataKey="date" interval="preserveStartEnd" tickFormatter={value => dateLabel(String(value))} {...axis} />
              <YAxis tickFormatter={value => compact(Number(value))} {...axis} />
              <Tooltip contentStyle={tooltipStyle} itemStyle={{ color: '#fff' }} labelStyle={{ color: '#b9c9e1', marginBottom: 4 }} labelFormatter={value => dateLabel(String(value), true)} formatter={value => [number(Number(value)), 'Requests']} />
              <Area type="linear" dataKey="requests" stroke="#4676ed" strokeWidth={2.5} fill="url(#requests-fill)" connectNulls={false} isAnimationActive={false} activeDot={{ r: 5, stroke: '#fff', strokeWidth: 2 }} />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </article>
      <article className="panel chart-panel">
        <div className="panel-heading"><div><h2>Error rate</h2><p>Errors as a percentage of daily requests</p></div><span className="legend"><i className="legend-swatch rose" />Error rate</span></div>
        <div className="chart" aria-label="Daily error rate graph">
          <ResponsiveContainer width="100%" height="100%" minWidth={0}>
            <LineChart data={points} syncId="usage" margin={{ top: 14, right: 12, bottom: 4, left: -10 }} accessibilityLayer>
              <CartesianGrid vertical={false} stroke="#edf0f5" strokeDasharray="3 4" />
              <XAxis dataKey="date" interval="preserveStartEnd" tickFormatter={value => dateLabel(String(value))} {...axis} />
              <YAxis domain={[0, 'auto']} tickFormatter={value => `${Number(value).toFixed(1)}%`} {...axis} />
              <Tooltip contentStyle={tooltipStyle} itemStyle={{ color: '#fff' }} labelStyle={{ color: '#b9c9e1', marginBottom: 4 }} labelFormatter={value => dateLabel(String(value), true)} formatter={value => [percent(Number(value)), 'Error rate']} />
              <Line type="linear" dataKey="error_rate_pct" stroke="#c46473" strokeWidth={2.5} dot={points.length === 1} connectNulls={false} isAnimationActive={false} activeDot={{ r: 5, stroke: '#fff', strokeWidth: 2 }} />
            </LineChart>
          </ResponsiveContainer>
        </div>
      </article>
    </section>
    <details className="daily-details">
      <summary>View daily values <span>Daily totals use available records; days with no data are gaps.</span><span className="details-plus" aria-hidden="true">+</span></summary>
      <div className="table-scroll"><table><caption className="sr-only">Daily totals for the selected services and dates</caption><thead><tr><th scope="col">Date</th><th scope="col">Requests</th><th scope="col">Errors</th><th scope="col">Error rate</th><th scope="col">Known cost</th><th scope="col">Cost coverage</th></tr></thead><tbody>{daily.map(day => <tr key={day.date}><th scope="row">{dateLabel(day.date, true)}</th><td>{number(day.requests)}</td><td>{number(day.errors)}</td><td>{percent(day.error_rate_pct)}</td><td>{money(day.cost_usd)}</td><td>{day.cost_samples}/{day.records} records</td></tr>)}</tbody></table></div>
    </details>
  </>
}
