package usage

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"time"
)

// Dataset is loaded once at startup and only read by request handlers.
type Dataset struct {
	records []Record
	catalog Catalog
	quality QualityReport
}

type sourceRecord struct {
	Date     string   `json:"date"`
	Service  string   `json:"service"`
	Region   string   `json:"region"`
	Requests *int64   `json:"requests"`
	Errors   *int64   `json:"errors"`
	P95MS    *float64 `json:"p95_ms"`
	CostUSD  *float64 `json:"cost_usd"`
}

type observationKey struct{ date, service, region string }
type candidate struct {
	record Record
	row    int
}

func Load(reader io.Reader) (*Dataset, error) {
	decoder := json.NewDecoder(reader)
	var rows []json.RawMessage
	if err := decoder.Decode(&rows); err != nil {
		return nil, fmt.Errorf("decode usage array: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("usage file must contain exactly one JSON array")
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("usage file contains no records")
	}

	dataset := &Dataset{records: []Record{}, quality: QualityReport{Issues: []Issue{}}}
	dataset.quality.SourceRows = len(rows)
	seen := map[string]bool{}
	groups := map[observationKey][]candidate{}
	services, regions := map[string]bool{}, map[string]bool{}
	for index, raw := range rows {
		row := index + 1
		var source sourceRecord
		if err := json.Unmarshal(raw, &source); err != nil {
			dataset.quality.InvalidRows++
			dataset.issue("invalid_record", row, Record{}, "", "Row has an invalid field type; excluded.")
			continue
		}
		record := Record{Date: source.Date, Service: strings.ToLower(strings.TrimSpace(source.Service)),
			Region: strings.ToLower(strings.TrimSpace(source.Region)), P95MS: source.P95MS, CostUSD: source.CostUSD}
		_, dateErr := time.Parse(time.DateOnly, source.Date)
		if dateErr != nil || record.Service == "" || record.Region == "" || source.Requests == nil || source.Errors == nil ||
			*source.Requests < 0 || *source.Errors < 0 || *source.Errors > *source.Requests {
			dataset.quality.InvalidRows++
			dataset.issue("invalid_record", row, record, "", "Invalid date, service, region, request count, or error count; excluded.")
			continue
		}
		record.Requests, record.Errors = *source.Requests, *source.Errors

		// Compare all source fields before any normalization or metric correction.
		canonical, _ := json.Marshal(source)
		if seen[string(canonical)] {
			dataset.quality.DuplicateRows++
			dataset.issue("duplicate_record", row, record, "", "Exact duplicate of an earlier row; excluded.")
			continue
		}
		seen[string(canonical)] = true
		if record.Service != source.Service {
			dataset.quality.NormalizedServiceNames++
			dataset.issue("normalized_service", row, record, "service", fmt.Sprintf("Normalized %q to %q.", source.Service, record.Service))
		}
		if record.Region != source.Region {
			dataset.issue("normalized_region", row, record, "region", fmt.Sprintf("Normalized %q to %q.", source.Region, record.Region))
		}
		if record.P95MS == nil || *record.P95MS < 0 {
			record.P95MS = nil
			dataset.issue("missing_latency", row, record, "p95_ms", "Missing or negative latency retained as null; other metrics remain usable.")
		}
		// Only nonnegative, cent-precision amounts are included in cost totals.
		if record.CostUSD == nil || *record.CostUSD < 0 || *record.CostUSD > 1e12 ||
			math.Abs(*record.CostUSD*100-math.Round(*record.CostUSD*100)) > 1e-7 {
			record.CostUSD = nil
			dataset.issue("invalid_cost", row, record, "cost_usd", "Missing, negative, out-of-range, or sub-cent cost retained as null; cost totals exclude it.")
		}

		services[record.Service], regions[record.Region] = true, true
		if dataset.catalog.DateRange.From == "" || record.Date < dataset.catalog.DateRange.From {
			dataset.catalog.DateRange.From = record.Date
		}
		if record.Date > dataset.catalog.DateRange.To {
			dataset.catalog.DateRange.To = record.Date
		}
		key := observationKey{record.Date, record.Service, record.Region}
		groups[key] = append(groups[key], candidate{record: record, row: row})
	}

	for _, group := range groups {
		if len(group) > 1 {
			for _, item := range group {
				dataset.quality.ConflictingRows++
				dataset.issue("conflicting_record", item.row, item.record, "", "Different rows share a date, service, and region; all conflicting rows excluded without guessing ownership.")
			}
			continue
		}
		record := group[0].record
		dataset.records = append(dataset.records, record)
		if record.P95MS == nil {
			dataset.quality.MissingLatencyRows++
		}
		if record.CostUSD == nil {
			dataset.quality.MissingCostRows++
		}
	}
	if len(dataset.records) == 0 {
		return nil, fmt.Errorf("usage file contains no usable records after validation")
	}
	dataset.quality.AcceptedRows = len(dataset.records)
	slices.SortFunc(dataset.records, func(a, b Record) int {
		if c := strings.Compare(a.Date, b.Date); c != 0 {
			return c
		}
		if c := strings.Compare(a.Service, b.Service); c != 0 {
			return c
		}
		return strings.Compare(a.Region, b.Region)
	})
	dataset.catalog.Services, dataset.catalog.Regions = sortedKeys(services), sortedKeys(regions)
	dataset.findMissingDays()
	slices.SortFunc(dataset.quality.Issues, func(a, b Issue) int {
		if a.Row != b.Row {
			return a.Row - b.Row
		}
		return strings.Compare(a.Date+a.Service+a.Code, b.Date+b.Service+b.Code)
	})
	return dataset, nil
}

func (dataset *Dataset) issue(code string, row int, record Record, field, message string) {
	dataset.quality.Issues = append(dataset.quality.Issues, Issue{
		Code: code, Row: row, Date: record.Date, Service: record.Service, Region: record.Region, Field: field, Message: message,
	})
}

func (dataset *Dataset) findMissingDays() {
	observed := map[string]bool{}
	for _, record := range dataset.records {
		observed[record.Date+"/"+record.Service] = true
	}
	from, _ := time.Parse(time.DateOnly, dataset.catalog.DateRange.From)
	to, _ := time.Parse(time.DateOnly, dataset.catalog.DateRange.To)
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		date := day.Format(time.DateOnly)
		for _, service := range dataset.catalog.Services {
			if !observed[date+"/"+service] {
				dataset.quality.MissingServiceDays++
				dataset.issue("missing_service_day", 0, Record{Date: date, Service: service}, "", "No usable observation for this service-day; not treated as zero traffic.")
			}
		}
	}
}

func sortedKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (dataset *Dataset) Catalog() Catalog       { return dataset.catalog }
func (dataset *Dataset) Quality() QualityReport { return dataset.quality }
