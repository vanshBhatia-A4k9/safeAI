# SafeAI take-home

Operations dashboard built with Go, React, and TypeScript for the supplied
service-usage dataset. It shows request volume, weighted error rate, known cost,
and services getting worse, with a transparent account of imperfect data.

The dashboard includes interactive Recharts graphs for daily requests and error
rates, sortable service and daily-value tables, service/region/date/search filters,
CSV export, and an expandable data-quality report. Apply filters to update metrics,
both graphs, and tables together. Select a service name or a deterioration alert
to focus the view. Missing observations create graph gaps rather than zeros.

See [the API contract and data-handling decisions](docs/api.md) for endpoints,
examples, metric definitions, and known limitations.

## High level flow diagram

<img width="1120" height="400" alt="image" src="https://github.com/user-attachments/assets/aca16596-f960-449b-8d44-0c71f5288047" />

## Requirements

- Go 1.24+
- Node.js 22.12+ (Node 24 is pinned in `.nvmrc`) and npm
- Make for the convenience commands below

## Run locally

From the repository root:

```sh
make dev
```

This installs the locked npm dependencies and starts both servers:

- React with hot reload: http://localhost:5173
- Go API: http://127.0.0.1:8080/api/health

The API returns `{"status":"ok"}`. Vite proxies `/api` requests to Go, so the
frontend uses relative URLs without needing CORS configuration. Ctrl+C stops both
servers. Go changes require restarting; React changes reload automatically.
No second startup command is needed. The dashboard retries its initial API
connection for about 30 seconds while Go compiles and starts.

Without Make, run `npm ci` once, then `npm run dev`.

## Build and serve

```sh
npm run build
npm start
```

The build creates `web/dist/` and `bin/server`. Go serves the built frontend and
API together at http://127.0.0.1:8080. Run from the repository root; `web/dist/`
and `service-usage.json` must remain available alongside the binary.

## Check

```sh
npm test
```

Runs Go tests for data cleaning, aggregation, filtering, trends, API validation,
and frontend/API routing, frontend tests for graph gaps, date presets, unknown
metrics and CSV exports, then strict TypeScript checks. `go vet ./...` and
`go test -race ./...` are also available.

## Layout

```text
cmd/server/main.go             Server startup and graceful shutdown
internal/httpapi/router.go    API routes and production static serving
internal/httpapi/router_test.go
internal/usage/               Dataset validation, querying, aggregation, and trends
service-usage.json            Original assessment dataset (kept unchanged)
docs/api.md                   API contract and data-handling decisions
web/src/App.tsx               Dashboard layout, filters, and data loading
web/src/components/           Graphs, service table, and data-quality report
web/src/lib/api.ts            Typed API requests with startup retry
web/vite.config.ts            Development server and /api proxy
```

## Configuration

No environment files or secrets are required. Optional shell environment variables:

| Variable | Default | Purpose |
| --- | --- | --- |
| `ADDR` | `127.0.0.1:8080` | Go server listen address |
| `PORT` | unset | Host-provided port; binds all interfaces when `ADDR` is unset |
| `WEB_DIST_DIR` | `web/dist` | Built frontend directory |
| `DATA_FILE` | `service-usage.json` | Usage JSON file, read once at startup |

If you change the API port for development, also update the proxy target in
`web/vite.config.ts`. Use `ADDR=0.0.0.0:8080` to expose the built server outside
your machine.

The production layout supports a single hosting service: Go serves React and the
API on the same origin. No hosting provider or deployment is configured yet.

The supplied dataset has 241 source rows and 238 usable observations after exact
deduplication and conflict exclusion. Missing metrics remain null; partial cost
totals include coverage counts. Inspect `/api/data-quality` for details.


## Screenshots

<img width="1860" height="862" alt="image" src="https://github.com/user-attachments/assets/c7171703-c352-4787-ba9e-47b332a5524f" />
<img width="1772" height="601" alt="image" src="https://github.com/user-attachments/assets/ea45c417-d059-4f72-849b-8607b38675f8" />
<img width="1827" height="727" alt="image" src="https://github.com/user-attachments/assets/4706faea-5a4d-468d-97a5-8701e54756d6" />

