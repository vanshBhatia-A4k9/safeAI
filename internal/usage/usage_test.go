package usage

import (
	"encoding/json"
	"math"
	"net/url"
	"strings"
	"testing"
	"time"
)

func loadFixture(t *testing.T, data string) *Dataset {
	t.Helper()
	dataset, err := Load(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return dataset
}

func TestLoadCleansWithoutInventingValues(t *testing.T) {
	dataset := loadFixture(t, `[
		{"date":"2026-10-01","service":" Auth-API ","region":"ap-south-1","requests":100,"errors":1,"p95_ms":null,"cost_usd":-10},
		{"date":"2026-10-01","service":" Auth-API ","region":"ap-south-1","requests":100,"errors":1,"p95_ms":null,"cost_usd":-10},
		{"date":"2026-10-02","service":"auth-api","region":"ap-south-1","requests":200,"errors":2,"p95_ms":90,"cost_usd":1},
		{"date":"2026-10-02","service":"AUTH-API","region":"ap-south-1","requests":300,"errors":3,"p95_ms":95,"cost_usd":2},
		{"date":"2026-10-03","service":"auth-api","region":"ap-south-1","requests":100,"errors":1,"p95_ms":100,"cost_usd":0.20},
		{"date":"2026-02-30","service":"auth-api","region":"ap-south-1","requests":100,"errors":1}
	]`)
	want := QualitySummary{SourceRows: 6, AcceptedRows: 2, DuplicateRows: 1, ConflictingRows: 2,
		InvalidRows: 1, NormalizedServiceNames: 2, MissingCostRows: 1, MissingLatencyRows: 1, MissingServiceDays: 1}
	if got := dataset.Quality().QualitySummary; got != want {
		t.Fatalf("quality = %+v, want %+v", got, want)
	}
	rows := dataset.Usage(Filters{}).Data
	if len(rows) != 2 || rows[0].Service != "auth-api" || rows[0].Date != "2026-10-01" || rows[1].Date != "2026-10-03" {
		t.Fatalf("unexpected cleaned rows: %+v", rows)
	}
	if rows[0].CostUSD != nil || rows[0].P95MS != nil {
		t.Fatal("invalid cost and absent latency must remain null")
	}
	result := dataset.Dashboard(Filters{})
	if result.Summary.Requests != 200 || result.Summary.Errors != 2 {
		t.Fatalf("duplicate/conflicting records leaked into totals: %+v", result.Summary)
	}
	if len(result.Daily) != 2 {
		t.Fatal("missing day must not become a zero-valued observation")
	}
	foundGap := false
	for _, issue := range dataset.Quality().Issues {
		if issue.Code == "missing_service_day" && issue.Date == "2026-10-02" {
			foundGap = true
		}
	}
	if !foundGap {
		t.Fatal("conflict-created coverage gap was not reported")
	}
}

func TestLoadRejectsUnusableDocuments(t *testing.T) {
	for _, input := range []string{
		`not json`, `{}`, `[]`, `null`, `[null]`, `[] []`,
		`[{"date":"2026-10-01","service":"auth","region":"r","requests":1,"errors":2}]`,
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := Load(strings.NewReader(input)); err == nil {
				t.Fatal("expected malformed or unusable data to fail loading")
			}
		})
	}
}

func TestLoadRejectsInvalidCounters(t *testing.T) {
	good := `{"date":"2026-10-01","service":"auth","region":"r","requests":100,"errors":1}`
	for _, fields := range []string{
		`"requests":null,"errors":0`, `"requests":100`, `"requests":-1,"errors":0`,
		`"requests":100,"errors":-1`, `"requests":1,"errors":2`,
		`"requests":1.5,"errors":0`, `"requests":"100","errors":0`,
	} {
		t.Run(fields, func(t *testing.T) {
			bad := `{"date":"2026-10-02","service":"auth","region":"r",` + fields + `}`
			dataset := loadFixture(t, `[`+good+`,`+bad+`]`)
			if dataset.Quality().AcceptedRows != 1 || dataset.Quality().InvalidRows != 1 {
				t.Fatalf("invalid counters were accepted: %+v", dataset.Quality())
			}
		})
	}
}

func TestOptionalMetricsKeepZerosAndRejectInvalidValues(t *testing.T) {
	dataset := loadFixture(t, `[
		{"date":"2026-10-01","service":"auth","region":"r","requests":0,"errors":0,"p95_ms":0,"cost_usd":0},
		{"date":"2026-10-02","service":"auth","region":"r","requests":100,"errors":1,"p95_ms":-1,"cost_usd":-1},
		{"date":"2026-10-03","service":"auth","region":"r","requests":100,"errors":1,"cost_usd":0.000001}
	]`)
	rows := dataset.Usage(Filters{}).Data
	assertFloat(t, rows[0].CostUSD, 0)
	assertFloat(t, rows[0].P95MS, 0)
	if rows[1].CostUSD != nil || rows[1].P95MS != nil || rows[2].CostUSD != nil {
		t.Fatal("invalid optional metrics must become null")
	}
	metrics := dataset.Dashboard(Filters{}).Summary
	assertFloat(t, metrics.CostUSD, 0)
	if metrics.CostSamples != 1 || metrics.P95Samples != 1 || metrics.Requests != 200 {
		t.Fatalf("valid counters or zero metrics were lost: %+v", metrics)
	}
}

func TestAggregateWeightsRatesAndPreservesCoverage(t *testing.T) {
	dataset := loadFixture(t, `[
		{"date":"2026-10-01","service":"auth","region":"r","requests":100,"errors":10,"p95_ms":100,"cost_usd":0.10},
		{"date":"2026-10-01","service":"search","region":"r","requests":900,"errors":0,"p95_ms":200,"cost_usd":0.20},
		{"date":"2026-10-02","service":"search","region":"r","requests":0,"errors":0,"p95_ms":null,"cost_usd":null}
	]`)
	result := dataset.Dashboard(Filters{})
	metrics := result.Summary
	assertFloat(t, metrics.ErrorRatePct, 1)
	assertFloat(t, metrics.CostUSD, 0.3)
	assertFloat(t, metrics.AvgDailyP95MS, 150)
	if metrics.Records != 3 || metrics.CostSamples != 2 || metrics.P95Samples != 2 {
		t.Fatalf("incorrect metric coverage: %+v", metrics)
	}
	zero := dataset.Dashboard(Filters{From: "2026-10-02"}).Summary
	if zero.ErrorRatePct != nil || zero.CostUSD != nil || zero.AvgDailyP95MS != nil {
		t.Fatalf("unavailable metrics must be null: %+v", zero)
	}
	empty := dataset.Dashboard(Filters{Service: "unknown"})
	if empty.Summary.Records != 0 || empty.Daily == nil || empty.Services == nil || empty.Insights == nil {
		t.Fatalf("empty selection must have empty arrays and zero counts: %+v", empty)
	}
}

func TestFiltersComposeAndDatesAreInclusive(t *testing.T) {
	dataset := loadFixture(t, `[
		{"date":"2026-10-01","service":"auth","region":"ap-south-1","requests":100,"errors":1},
		{"date":"2026-10-02","service":"auth","region":"ap-south-1","requests":200,"errors":2},
		{"date":"2026-10-02","service":"search","region":"eu-west-1","requests":300,"errors":3}
	]`)
	filters, err := ParseFilters(url.Values{"service": {" AUTH "}, "region": {"AP-SOUTH-1"},
		"from": {"2026-10-02"}, "to": {"2026-10-02"}, "q": {"SOUTH"}})
	if err != nil {
		t.Fatal(err)
	}
	result := dataset.Usage(filters)
	if result.Count != 1 || result.Data[0].Requests != 200 {
		t.Fatalf("filters did not compose: %+v", result)
	}
	if got := dataset.Dashboard(filters).Summary.Requests; got != 200 {
		t.Fatalf("usage and dashboard disagree: %d requests", got)
	}
	if dataset.Usage(Filters{Q: "search"}).Count != 1 {
		t.Fatal("search must match service names")
	}
	if dataset.Usage(Filters{From: "2027-01-01"}).Count != 0 {
		t.Fatal("out-of-range selection must be empty")
	}
}

func TestParseFiltersRejectsInvalidQueries(t *testing.T) {
	for _, query := range []url.Values{
		{"sort": {"name"}}, {"service": {"a", "b"}}, {"q": {" "}},
		{"from": {"2026-02-30"}}, {"to": {"2026-1-01"}},
		{"from": {"2026-10-10"}, "to": {"2026-10-01"}},
	} {
		if _, err := ParseFilters(query); err == nil {
			t.Fatalf("accepted invalid query: %v", query)
		}
	}
}

func TestTrendsRequireComparableWindows(t *testing.T) {
	start, _ := time.Parse(time.DateOnly, "2026-10-17")
	rows := make([]Record, 0, 14)
	for day := 0; day < 14; day++ {
		errors, latency := int64(5), 100.0
		if day >= 7 {
			errors, latency = 50, 150
		}
		rows = append(rows, Record{Date: start.AddDate(0, 0, day).Format(time.DateOnly),
			Service: "search", Region: "r", Requests: 1000, Errors: errors, P95MS: pointer(latency), CostUSD: pointer(1)})
	}
	encoded, _ := json.Marshal(rows)
	dataset := loadFixture(t, string(encoded))
	insights := dataset.Dashboard(Filters{}).Insights
	if len(insights) != 2 || insights[0].CurrentPeriod.From != "2026-10-24" || insights[0].PreviousPeriod.To != "2026-10-23" {
		t.Fatalf("expected two correctly anchored trends: %+v", insights)
	}
	assertFloat(t, insights[0].ChangePP, 4.5)
	if got := dataset.Dashboard(Filters{From: "2026-10-18"}).Insights; len(got) != 0 {
		t.Fatal("must not compare incomplete windows")
	}
	rows[0].P95MS = nil
	if got := trends("search", rows, "2026-10-30"); len(got) != 1 || got[0].Metric != "error_rate_pct" {
		t.Fatal("missing latency must suppress latency insight without suppressing valid error insight")
	}
	if got := trends("search", rows[1:], "2026-10-30"); len(got) != 0 {
		t.Fatal("a missing observation day must suppress comparisons")
	}
	for index := range rows {
		rows[index].Errors = 5
		rows[index].P95MS = pointer(100)
	}
	if got := trends("search", rows, "2026-10-30"); len(got) != 0 {
		t.Fatal("stable metrics must not generate alerts")
	}
}

func assertFloat(t *testing.T, got *float64, want float64) {
	t.Helper()
	if got == nil || math.Abs(*got-want) > 1e-9 {
		t.Fatalf("got %v, want %g", got, want)
	}
}
