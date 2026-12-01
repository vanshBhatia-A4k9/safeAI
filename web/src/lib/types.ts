export interface DateRange { from: string; to: string }
export interface Catalog {
  services: string[]
  regions: string[]
  date_range: DateRange
}
export interface Filters {
  service: string
  region: string
  from: string
  to: string
  q: string
}
export interface Metrics {
  records: number
  requests: number
  errors: number
  error_rate_pct: number | null
  cost_usd: number | null
  cost_samples: number
  avg_daily_p95_ms: number | null
  p95_samples: number
}
export interface DailyMetrics extends Metrics { date: string }
export interface ServiceMetrics extends Metrics { service: string; regions: string[] }
export interface QualitySummary {
  source_rows: number
  accepted_rows: number
  duplicate_rows: number
  conflicting_rows: number
  invalid_rows: number
  normalized_service_names: number
  missing_cost_rows: number
  missing_latency_rows: number
  missing_service_days: number
}
export interface QualityIssue {
  code: string
  row?: number
  date?: string
  service?: string
  region?: string
  field?: string
  message: string
}
export interface QualityReport extends QualitySummary { issues: QualityIssue[] }
export interface Insight {
  service: string
  metric: string
  previous_value: number
  current_value: number
  change_pct: number | null
  change_pp?: number
  previous_period: DateRange
  current_period: DateRange
  message: string
}
export interface Dashboard {
  filters: Partial<Filters>
  summary: Metrics
  daily: DailyMetrics[]
  services: ServiceMetrics[]
  insights: Insight[]
  data_quality: QualitySummary
}
