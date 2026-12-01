# pulsecheck

A hands-on Go learning project: a **concurrent HTTP uptime monitor, REST API, and webhook alerter**, built milestone-by-milestone using Test-Driven Learning (AI writes the spec & tests, **you** write the Go).

## Why this project?

`pulsecheck` bridges the gap from basic Go syntax to **production Go** by building a realistic service from scratch with the standard library:

- Modern Go 1.22+ `net/http` routing, middleware, and `log/slog`
- `context.Context` cancellation and timeouts everywhere
- Real worker pools, bounded concurrency, and `-race` testing
- Clean interfaces & dependency injection (swapping in-memory storage for SQL without touching HTTP handlers)
- Graceful shutdown and outbound retry logic

## Your Daily Learning Loop

1. **Read the current milestone** in `ROADMAP.md`.
2. **Run the tests** to see what's failing:
   ```bash
   go test -v -race ./...
   ```
3. **Implement the `TODO`s yourself** (try to keep AI autocomplete off and use official docs at `pkg.go.dev` or your notes first).
4. **Ask T3 Code for a Staff-Engineer PR Review** of your `git diff` (thanks to `AGENTS.md`, it will critique idioms, concurrency, and edge cases without spoiling code).
5. **Run a Bug-Injection Drill** (optional, super effective): ask T3 to create a branch with 2–3 subtle Go bugs and hunt them down yourself.
6. **Commit your milestone** and ask T3 to scaffold the next milestone's failing test suite!

## Useful Commands

```bash
# Run all tests with the Go race detector enabled (always use -race!)
go test -v -race ./...

# Run a single test by name
go test -v -race ./internal/monitor -run TestMemoryStore_CreateAndGet

# Static analysis built into Go
go vet ./...

# Format code
gofmt -w .
```
