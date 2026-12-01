package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"safeai-take-home/internal/usage"
)

func TestHealth(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler(t.TempDir(), testDataset(t)).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type = %q, want application/json", got)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "ok" {
		t.Fatalf("status = %q, want ok", body.Status)
	}
}

func TestFrontendAndAPIRouting(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>Starter</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(dir, testDataset(t))
	for _, tc := range []struct {
		path string
		code int
	}{
		{path: "/", code: http.StatusOK},
		{path: "/api/not-implemented", code: http.StatusNotFound},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if response.Code != tc.code {
				t.Fatalf("status = %d, want %d", response.Code, tc.code)
			}
		})
	}
}

func testDataset(t *testing.T) *usage.Dataset {
	t.Helper()
	dataset, err := usage.Load(strings.NewReader(`[
		{"date":"2026-10-01","service":"auth-api","region":"ap-south-1","requests":100,"errors":2,"p95_ms":90,"cost_usd":0.10},
		{"date":"2026-10-02","service":"search","region":"eu-west-1","requests":900,"errors":9,"p95_ms":null,"cost_usd":0.20}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	return dataset
}

func TestAPIEndpoints(t *testing.T) {
	handler := NewHandler(t.TempDir(), testDataset(t))
	for _, endpoint := range []string{"/api/services", "/api/usage", "/api/dashboard", "/api/data-quality"} {
		t.Run(endpoint, func(t *testing.T) {
			t.Parallel()
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, endpoint, nil))
			if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
			if !json.Valid(response.Body.Bytes()) {
				t.Fatalf("invalid JSON: %s", response.Body.String())
			}
		})
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/services", nil))
	var catalog usage.Catalog
	if err := json.NewDecoder(response.Body).Decode(&catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Services) != 2 || catalog.Services[0] != "auth-api" || catalog.DateRange.To != "2026-10-02" {
		t.Fatalf("incorrect filter catalog: %+v", catalog)
	}
}

func TestAPIUsageAndDashboardFilters(t *testing.T) {
	handler := NewHandler(t.TempDir(), testDataset(t))
	for _, tc := range []struct {
		query string
		count int
	}{
		{"service=SEARCH&from=2026-10-02&to=2026-10-02&q=WEST", 1},
		{"region=ap-south-1", 1},
		{"service=unknown", 0},
		{"from=2027-01-01", 0},
	} {
		t.Run(tc.query, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/usage?"+tc.query, nil))
			var rows usage.UsageResponse
			if err := json.NewDecoder(response.Body).Decode(&rows); err != nil {
				t.Fatal(err)
			}
			if response.Code != http.StatusOK || rows.Count != tc.count || rows.Data == nil {
				t.Fatalf("unexpected usage response: %d %+v", response.Code, rows)
			}
			response = httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/dashboard?"+tc.query, nil))
			var dashboard usage.Dashboard
			if err := json.NewDecoder(response.Body).Decode(&dashboard); err != nil {
				t.Fatal(err)
			}
			if dashboard.Summary.Records != tc.count || dashboard.DataQuality.AcceptedRows != 2 {
				t.Fatalf("dashboard count or dataset-wide quality changed unexpectedly: %+v", dashboard)
			}
		})
	}
}

func TestAPIErrorsAreJSON(t *testing.T) {
	handler := NewHandler(t.TempDir(), testDataset(t))
	for _, tc := range []struct {
		method string
		path   string
		code   int
	}{
		{http.MethodGet, "/api/usage?from=2026-02-30", http.StatusBadRequest},
		{http.MethodGet, "/api/dashboard?from=2026-10-02&to=2026-10-01", http.StatusBadRequest},
		{http.MethodGet, "/api/usage?service=a&service=b", http.StatusBadRequest},
		{http.MethodGet, "/api/usage?service=", http.StatusBadRequest},
		{http.MethodGet, "/api/usage?unknown=true", http.StatusBadRequest},
		{http.MethodGet, "/api/usage?q=bad%ZZ", http.StatusBadRequest},
		{http.MethodGet, "/api/services?q=auth", http.StatusBadRequest},
		{http.MethodGet, "/api/data-quality?service=auth", http.StatusBadRequest},
		{http.MethodGet, "/api/unknown", http.StatusNotFound},
		{http.MethodPost, "/api/usage", http.StatusMethodNotAllowed},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(tc.method, tc.path, nil))
			var body struct{ Error string }
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if response.Code != tc.code || body.Error == "" {
				t.Fatalf("response = %d %s, want %d and an error", response.Code, response.Body, tc.code)
			}
			if tc.code == http.StatusMethodNotAllowed && response.Header().Get("Allow") != "GET, HEAD" {
				t.Fatal("missing Allow header")
			}
		})
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodHead, "/api/health", nil))
	if response.Code != http.StatusOK || response.Body.Len() != 0 {
		t.Fatal("HEAD must succeed without a response body")
	}
}
