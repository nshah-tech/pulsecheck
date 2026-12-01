package monitor

import (
	"context"
	"errors"
	"sync"
)

var errNotImplemented = errors.New("not implemented yet")

// Store defines persistence operations for monitors and their check history.
// Keeping this interface small allows swapping MemoryStore for SQLite/Postgres
// in Milestone 6 without changing any HTTP handler or scheduler code.
type Store interface {
	Create(ctx context.Context, m Monitor) error
	Get(ctx context.Context, id string) (Monitor, error)
	List(ctx context.Context) ([]Monitor, error)
	Delete(ctx context.Context, id string) error
	RecordCheck(ctx context.Context, result CheckResult) error
	ListChecks(ctx context.Context, monitorID string, limit int) ([]CheckResult, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu       sync.RWMutex
	monitors map[string]Monitor
	checks   map[string][]CheckResult
}

// Compile-time check that *MemoryStore satisfies Store.
var _ Store = (*MemoryStore)(nil)

// NewMemoryStore initializes and returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	// TODO(Milestone 1): initialize the maps.
	return &MemoryStore{}
}

// Create validates and stores a new monitor.
//   - Respects ctx cancellation (return ctx.Err() if canceled).
//   - Validates m via m.Validate().
//   - Returns ErrDuplicateID if m.ID already exists.
//   - Sets m.CreatedAt to time.Now().UTC() if m.CreatedAt.IsZero().
func (s *MemoryStore) Create(ctx context.Context, m Monitor) error {
	// TODO(Milestone 1): implement Create.
	return errNotImplemented
}

// Get returns a single monitor by ID, or ErrNotFound if it does not exist.
// Respects ctx cancellation.
func (s *MemoryStore) Get(ctx context.Context, id string) (Monitor, error) {
	// TODO(Milestone 1): implement Get.
	return Monitor{}, errNotImplemented
}

// List returns all monitors sorted by ID ascending.
// Respects ctx cancellation.
func (s *MemoryStore) List(ctx context.Context) ([]Monitor, error) {
	// TODO(Milestone 1): implement List.
	return nil, errNotImplemented
}

// Delete removes a monitor and its associated check history.
// Returns ErrNotFound if the monitor does not exist.
// Respects ctx cancellation.
func (s *MemoryStore) Delete(ctx context.Context, id string) error {
	// TODO(Milestone 1): implement Delete.
	return errNotImplemented
}

// RecordCheck appends a check result to an existing monitor's history.
//   - Returns ErrNotFound if result.MonitorID does not exist.
//   - Sets result.CheckedAt to time.Now().UTC() if result.CheckedAt.IsZero().
//   - Respects ctx cancellation.
func (s *MemoryStore) RecordCheck(ctx context.Context, result CheckResult) error {
	// TODO(Milestone 1): implement RecordCheck.
	return errNotImplemented
}

// ListChecks returns check results for monitorID in newest-first order.
//   - Returns ErrNotFound if monitorID does not exist.
//   - If limit > 0, returns at most limit most recent checks.
//   - If limit <= 0, returns all checks.
//   - Must return a defensive copy so caller mutations do not affect stored data.
//   - Respects ctx cancellation.
func (s *MemoryStore) ListChecks(ctx context.Context, monitorID string, limit int) ([]CheckResult, error) {
	// TODO(Milestone 1): implement ListChecks.
	return nil, errNotImplemented
}
