package httpapi

import (
	"encoding/json"
	"net/http"
	"net/url"

	"safeai-take-home/internal/usage"
)

// NewHandler wires API routes and serves the built frontend in production.
func NewHandler(webDir string, dataset *usage.Dataset) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/api/health", "/api/services", "/api/usage", "/api/dashboard", "/api/data-quality":
		default:
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeError(w, http.StatusMethodNotAllowed, "only GET and HEAD are supported")
			return
		}
		// URL.Query silently drops malformed query components; report those instead.
		query, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			writeError(w, http.StatusBadRequest, "malformed query string")
			return
		}
		var result any
		switch r.URL.Path {
		case "/api/usage", "/api/dashboard":
			filters, err := usage.ParseFilters(query)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			if r.URL.Path == "/api/usage" {
				result = dataset.Usage(filters)
			} else {
				result = dataset.Dashboard(filters)
			}
		default:
			if len(query) != 0 {
				writeError(w, http.StatusBadRequest, "this endpoint does not accept query parameters")
				return
			}
			switch r.URL.Path {
			case "/api/health":
				result = map[string]string{"status": "ok"}
			case "/api/services":
				result = dataset.Catalog()
			case "/api/data-quality":
				result = dataset.Quality()
			}
		}
		if r.Method != http.MethodHead {
			_ = json.NewEncoder(w).Encode(result)
		}
	})
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	return mux
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
