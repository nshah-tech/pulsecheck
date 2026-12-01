# pulsecheck — Go Learning Roadmap

Each milestone builds directly on the last. Every milestone starts with **failing tests** and ends with `go test -race ./...` passing + a code review.

---

## Milestone 1: Domain Models, Sentinel Errors & Thread-Safe Store *(Current)*
**Files to implement:**
- `internal/monitor/model.go`
- `internal/monitor/store.go`

**Tests to pass:**
- `internal/monitor/store_test.go`

**Go concepts drilled:**
- Struct design, value vs. pointer receivers, zero values
- Custom sentinel errors (`errors.New`, `errors.Is`, `fmt.Errorf("...: %w", err)`)
- URL validation (`net/url`)
- `sync.RWMutex` protecting a `map` under concurrent reads and writes
- Defensive copying (preventing callers from mutating internal store state without a lock!)
- Table-driven tests & `go test -race`

**Definition of done:**
- All tests in `internal/monitor/store_test.go` pass under `go test -v -race ./...`.
- Zero data races under concurrent creates/reads/writes/deletes.

---

## Milestone 2: Idiomatic `net/http` REST API & Middleware
**Package:** `internal/api`

**Endpoints:**
- `GET /healthz`
- `POST /monitors`
- `GET /monitors`
- `GET /monitors/{id}`
- `DELETE /monitors/{id}`
- `GET /monitors/{id}/checks`

**Go concepts drilled:**
- Go 1.22+ `http.ServeMux` (`"GET /monitors/{id}"`, `r.PathValue("id")`)
- Strict JSON decoding (`json.NewDecoder`, `DisallowUnknownFields`, request body size limit with `http.MaxBytesReader`)
- Consistent JSON error responses mapping domain errors (`ErrNotFound` → `404`, `ErrInvalidMonitor` → `400`, `ErrDuplicateID` → `409`)
- Writing composable `http.Handler` middleware: structured request logging (`log/slog`), panic recovery, and request IDs
- Testing HTTP handlers with `net/http/httptest` (`httptest.NewRecorder`)

---

## Milestone 3: Outbound HTTP Checker & `context.Context`
**Package:** `internal/checker`

**Go concepts drilled:**
- Configuring a custom `*http.Client` (never rely on `http.DefaultClient` in production!)
- `http.NewRequestWithContext` + `context.WithTimeout`
- Measuring check latency cleanly with `time.Now()` / `time.Since()`
- Properly closing and draining `resp.Body` so TCP connections are reused
- Mocking real HTTP servers cleanly with `httptest.NewServer` (200 OK, 500 Error, slow timeout, connection refused)

---

## Milestone 4: Concurrent Worker Pool & Scheduler
**Package:** `internal/scheduler`

**Go concepts drilled:**
- Fixed-size worker pool (channels + `sync.WaitGroup`)
- `time.NewTicker` (and why you must `defer ticker.Stop()` instead of `time.Tick`)
- Fan-out check jobs without spawning unbounded goroutines
- Clean cancellation using `select` + `<-ctx.Done()`
- Preventing goroutine leaks and verifying concurrency under `-race`

---

## Milestone 5: Webhook Alerts, Retries & Graceful Shutdown
**Packages:** `internal/alerter`, `cmd/pulsecheck`

**Go concepts drilled:**
- Detecting state transitions (`UP` → `DOWN`, `DOWN` → `UP`) without alert spam
- Retrying failed webhook deliveries with exponential backoff + jitter while respecting `ctx.Done()`
- Wiring everything cleanly in `cmd/pulsecheck/main.go` (constructor injection, env config, `log/slog`)
- Graceful shutdown with `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` and `http.Server.Shutdown`

---

## Milestone 6: Swap In-Memory Store for SQL (Real Persistence)
**Package:** `internal/storage/sqlite` (or Postgres with `pgx` + `sqlc`)

**Go concepts drilled:**
- Implementing the exact same `monitor.Store` interface with a real SQL database
- `database/sql` connection pooling, `QueryContext` / `ExecContext`, `defer rows.Close()`, `rows.Err()`
- Swapping storage in `main.go` with **zero changes** to HTTP handlers or scheduler logic
- Optional: comparing `net/http` vs `chi` router and `database/sql` vs `sqlc`
