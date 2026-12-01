package usage

import (
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
)

// ParseFilters rejects malformed or ambiguous parameters rather than ignoring them.
func ParseFilters(query url.Values) (Filters, error) {
	for key, values := range query {
		switch key {
		case "service", "region", "from", "to", "q":
		default:
			return Filters{}, fmt.Errorf("unknown query parameter %q", key)
		}
		if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
			return Filters{}, fmt.Errorf("%s must have one nonempty value", key)
		}
	}
	filters := Filters{Service: strings.ToLower(strings.TrimSpace(query.Get("service"))),
		Region: strings.ToLower(strings.TrimSpace(query.Get("region"))),
		From:   query.Get("from"), To: query.Get("to"), Q: strings.TrimSpace(query.Get("q"))}
	for _, value := range []struct{ field, date string }{{"from", filters.From}, {"to", filters.To}} {
		if value.date != "" {
			if _, err := time.Parse(time.DateOnly, value.date); err != nil {
				return Filters{}, fmt.Errorf("%s must be a valid YYYY-MM-DD date", value.field)
			}
		}
	}
	if filters.From != "" && filters.To != "" && filters.From > filters.To {
		return Filters{}, fmt.Errorf("from must be on or before to")
	}
	return filters, nil
}

func (dataset *Dataset) Usage(filters Filters) UsageResponse {
	records := make([]Record, 0)
	search := strings.ToLower(filters.Q)
	for _, record := range dataset.records {
		if (filters.Service != "" && record.Service != filters.Service) ||
			(filters.Region != "" && record.Region != filters.Region) ||
			(filters.From != "" && record.Date < filters.From) ||
			(filters.To != "" && record.Date > filters.To) ||
			(search != "" && !strings.Contains(record.Service, search) && !strings.Contains(record.Region, search)) {
			continue
		}
		records = append(records, record)
	}
	return UsageResponse{Filters: filters, Count: len(records), Data: records}
}

func (dataset *Dataset) Dashboard(filters Filters) Dashboard {
	records := dataset.Usage(filters).Data
	result := Dashboard{Filters: filters, Summary: aggregate(records), Daily: []DailyMetrics{},
		Services: []ServiceMetrics{}, Insights: []Insight{}, DataQuality: dataset.quality.QualitySummary}
	byDay, byService := map[string][]Record{}, map[string][]Record{}
	for _, record := range records {
		byDay[record.Date] = append(byDay[record.Date], record)
		byService[record.Service] = append(byService[record.Service], record)
	}
	for _, day := range groupKeys(byDay) {
		result.Daily = append(result.Daily, DailyMetrics{Date: day, Metrics: aggregate(byDay[day])})
	}
	for _, service := range groupKeys(byService) {
		serviceRows := byService[service]
		regions := map[string]bool{}
		for _, row := range serviceRows {
			regions[row.Region] = true
		}
		result.Services = append(result.Services, ServiceMetrics{Service: service, Regions: sortedKeys(regions), Metrics: aggregate(serviceRows)})
	}
	end := dataset.catalog.DateRange.To
	if filters.To != "" && filters.To < end {
		end = filters.To
	}
	for _, service := range groupKeys(byService) {
		result.Insights = append(result.Insights, trends(service, byService[service], end)...)
	}
	return result
}

func aggregate(records []Record) Metrics {
	result := Metrics{Records: len(records)}
	var cents int64
	var latency float64
	for _, record := range records {
		result.Requests += record.Requests
		result.Errors += record.Errors
		if record.CostUSD != nil {
			cents += int64(math.Round(*record.CostUSD * 100))
			result.CostSamples++
		}
		if record.P95MS != nil {
			latency += *record.P95MS
			result.P95Samples++
		}
	}
	if result.Requests > 0 {
		result.ErrorRatePct = pointer(float64(result.Errors) / float64(result.Requests) * 100)
	}
	if result.CostSamples > 0 {
		result.CostUSD = pointer(float64(cents) / 100)
	}
	if result.P95Samples > 0 {
		result.AvgDailyP95MS = pointer(latency / float64(result.P95Samples))
	}
	return result
}

func groupKeys(groups map[string][]Record) []string {
	keys := map[string]bool{}
	for key := range groups {
		keys[key] = true
	}
	return sortedKeys(keys)
}

func pointer(value float64) *float64 { return &value }

// Compare two complete seven-calendar-day windows within the filtered data.
func trends(service string, rows []Record, end string) []Insight {
	insights := []Insight{}
	to, _ := time.Parse(time.DateOnly, end)
	current := DateRange{From: to.AddDate(0, 0, -6).Format(time.DateOnly), To: end}
	previous := DateRange{From: to.AddDate(0, 0, -13).Format(time.DateOnly), To: to.AddDate(0, 0, -7).Format(time.DateOnly)}
	var priorRows, currentRows []Record
	priorDays, currentDays := map[string]bool{}, map[string]bool{}
	for _, row := range rows {
		switch {
		case row.Date >= current.From && row.Date <= current.To:
			currentRows = append(currentRows, row)
			currentDays[row.Date] = true
		case row.Date >= previous.From && row.Date <= previous.To:
			priorRows = append(priorRows, row)
			priorDays[row.Date] = true
		}
	}
	if len(priorDays) != 7 || len(currentDays) != 7 {
		return insights
	}
	prior, latest := aggregate(priorRows), aggregate(currentRows)
	add := func(metric, message string, old, now float64, pp *float64) {
		var change *float64
		if old > 0 {
			change = pointer((now/old - 1) * 100)
		}
		insights = append(insights, Insight{Service: service, Metric: metric, PreviousValue: old,
			CurrentValue: now, ChangePct: change, ChangePP: pp, PreviousPeriod: previous, CurrentPeriod: current, Message: message})
	}
	if prior.ErrorRatePct != nil && latest.ErrorRatePct != nil {
		old, now := *prior.ErrorRatePct, *latest.ErrorRatePct
		if now >= old*1.5 && now-old >= 0.2 {
			add("error_rate_pct", fmt.Sprintf("%s error rate increased from %.2f%% to %.2f%% across the last two complete weeks.", service, old, now), old, now, pointer(now-old))
		}
	}
	if prior.P95Samples == prior.Records && latest.P95Samples == latest.Records &&
		prior.AvgDailyP95MS != nil && latest.AvgDailyP95MS != nil && *prior.AvgDailyP95MS > 0 &&
		*latest.AvgDailyP95MS >= *prior.AvgDailyP95MS*1.25 {
		add("avg_daily_p95_ms", fmt.Sprintf("%s average daily p95 increased from %.0f ms to %.0f ms across the last two complete weeks.", service, *prior.AvgDailyP95MS, *latest.AvgDailyP95MS),
			*prior.AvgDailyP95MS, *latest.AvgDailyP95MS, nil)
	}
	return insights
}
