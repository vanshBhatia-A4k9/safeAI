# Usage API

The server loads `service-usage.json` from the repository root once at startup.
Use `DATA_FILE=/absolute/path/to/file.json` to select another file. Restart the
server after changing the file. The original file is never modified.

All endpoints are read-only and accept `GET` and `HEAD`. Errors are JSON objects
such as `{"error":"from must be a valid YYYY-MM-DD date"}`. Unsupported methods
return `405`, unknown API routes return `404`, and invalid queries return `400`.

## Endpoints

| Endpoint | Response |
| --- | --- |
| `/api/health` | `{"status":"ok"}`; server only starts after data loads successfully |
| `/api/services` | Sorted `services`, sorted `regions`, and dataset `date_range` (`from`, `to`) for filter controls |
| `/api/usage` | `filters`, `count`, and cleaned observations in `data`, sorted by date, service, region |
| `/api/dashboard` | `filters`, overall `summary`, `daily` totals, `services` breakdown, `insights`, and dataset-wide `data_quality` counts |
| `/api/data-quality` | Dataset-wide quality counts and `issues`, including source row numbers and explanations |

`/api/usage` and `/api/dashboard` accept the same optional filters. The other
endpoints do not accept query parameters.

| Parameter | Meaning |
| --- | --- |
| `service` | Exact service name, case-insensitive; surrounding whitespace ignored |
| `region` | Exact region, case-insensitive; surrounding whitespace ignored |
| `from` | Inclusive start date in `YYYY-MM-DD` format |
| `to` | Inclusive end date in `YYYY-MM-DD` format |
| `q` | Case-insensitive substring search of service name or region |

Filters combine with AND. Omitted dates leave that side unbounded. Unknown service
or region values and out-of-range dates return an empty selection (`200`), not an
error. Empty parameter values, repeated parameters, unknown parameters, malformed
dates, and reversed date ranges are errors. Empty arrays are `[]`, never `null`.

```sh
curl http://127.0.0.1:8080/api/services
curl 'http://127.0.0.1:8080/api/usage?service=auth-api&from=2026-10-01&to=2026-10-07'
curl 'http://127.0.0.1:8080/api/dashboard?service=search'
curl http://127.0.0.1:8080/api/data-quality
```

## Metrics and coverage

Each overall, daily, and per-service metrics object includes:

| Field | Definition |
| --- | --- |
| `records` | Number of usable daily service/region observations in this selection |
| `requests`, `errors` | Sums of validated counts |
| `error_rate_pct` | `100 * total errors / total requests`; `null` for zero total requests |
| `cost_usd` | Sum of known, nonnegative costs, accumulated in integer cents; `null` when no costs are known |
| `cost_samples` | Number of observations included in the cost sum |
| `avg_daily_p95_ms` | Arithmetic mean of known daily service/region p95 values; **not** a p95 calculated over the whole period |
| `p95_samples` | Number of observations included in the latency mean |

Cost and latency coverage are explicit: compare their sample counts with `records`
before presenting a total or mean as complete. A partial cost sum is a known-cost
subtotal, not an estimate of the missing cost. Actual zero costs remain zero.

Daily results contain observed dates only; no zero-valued rows are invented for
missing days. The catalog date range and data-quality report help identify gaps.
Quality counts and issues always describe the whole dataset; filters only change
observations, aggregates, and insights.

## Data handling decisions

- Validate dates, nonempty service/region, nonnegative integer requests/errors,
  and `errors <= requests`. Rows failing required-field validation are excluded.
  Wrong JSON field types also exclude a row.
- Remove exact duplicates by comparing all known source fields before normalization.
- Trim and lowercase service names and regions. Report every normalization.
- Use `(date, normalized service, normalized region)` as the observation key.
  If distinct source rows collide on that key, exclude **all** of them and report
  the conflict. Source order does not decide which observation wins.
- Keep missing or negative latency as `null`; retain its other valid metrics.
- Keep missing/negative costs as `null`; retain its other valid metrics. Sub-cent
  costs and costs above $1 trillion per observation are also rejected rather than
  silently rounded into totals.
- Report unobserved service-days across the dataset's inclusive date range for
  every observed service. This assumes daily reporting for this dataset and does
  not imply a service had zero traffic. Region completeness is not inferred.
- Fail startup on unreadable/malformed JSON, an empty file/array, trailing JSON,
  or a dataset with no usable rows.

For the supplied file: **241 source rows → 238 usable rows**. One exact duplicate
is removed. `Payments-API` on October 19 normalizes to `payments-api`, colliding
with another different observation that day; both are excluded. Its metrics look
unusual, but there is no evidence sufficient to relabel it as another service.
This leaves two unobserved service-days (payments and web-gateway on October 19).
Two usable observations lack latency, and one has negative cost. Source row
numbers in `issues` are one-based JSON array positions.

## Worsening-service insights

Compare the latest seven calendar days with the preceding seven, ending at the
earlier of the dataset's last date and the requested `to`. All observations must
also satisfy the active filters. A service needs at least one usable observation
on every day in both windows; incomplete comparisons are skipped.

- Flag error rate when it increases at least 50% **and** 0.2 percentage points.
- Flag average daily p95 when it increases at least 25%; all observations in both
  windows must have latency values.

Responses include the two periods, previous/current values, relative `change_pct`,
and `change_pp` for error-rate changes. Relative change is `null` for a zero
baseline. These are relative deterioration signals, not SLO/incident claims.
The supplied data flags `search` for increasing error rate and latency.

## Tradeoffs

The dataset is small, so filtering and aggregation run over an immutable in-memory
snapshot; there is no database, pagination, authentication, or background refresh.
With more time, resolve the ambiguous source rows with the data owner and add an
explicit expected-reporting inventory so coverage can be assessed per region too.
