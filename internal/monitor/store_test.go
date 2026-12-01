package monitor

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func validMonitor(id string) Monitor {
	return Monitor{
		ID:       id,
		Name:     "API Health",
		URL:      "https://example.com/healthz",
		Interval: 30 * time.Second,
		Timeout:  5 * time.Second,
	}
}

func TestMonitor_Validate(t *testing.T) {
	tests := []struct {
		name    string
		monitor Monitor
		wantErr bool
	}{
		{
			name:    "valid https monitor",
			monitor: validMonitor("mon-1"),
			wantErr: false,
		},
		{
			name: "valid http monitor",
			monitor: Monitor{
				ID:       "mon-2",
				Name:     "Local Service",
				URL:      "http://localhost:8080/health",
				Interval: time.Second,
				Timeout:  time.Second,
			},
			wantErr: false,
		},
		{
			name: "missing ID",
			monitor: Monitor{
				ID:       "",
				Name:     "No ID",
				URL:      "https://example.com",
				Interval: 10 * time.Second,
				Timeout:  2 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "whitespace-only ID",
			monitor: Monitor{
				ID:       "   ",
				Name:     "Blank ID",
				URL:      "https://example.com",
				Interval: 10 * time.Second,
				Timeout:  2 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "missing name",
			monitor: Monitor{
				ID:       "mon-3",
				Name:     "  ",
				URL:      "https://example.com",
				Interval: 10 * time.Second,
				Timeout:  2 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "url missing scheme",
			monitor: Monitor{
				ID:       "mon-4",
				Name:     "Bad URL",
				URL:      "example.com/health",
				Interval: 10 * time.Second,
				Timeout:  2 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "url unsupported scheme",
			monitor: Monitor{
				ID:       "mon-5",
				Name:     "FTP URL",
				URL:      "ftp://example.com/file",
				Interval: 10 * time.Second,
				Timeout:  2 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "url missing host",
			monitor: Monitor{
				ID:       "mon-6",
				Name:     "No Host",
				URL:      "https://",
				Interval: 10 * time.Second,
				Timeout:  2 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "interval below 1 second",
			monitor: Monitor{
				ID:       "mon-7",
				Name:     "Too Fast",
				URL:      "https://example.com",
				Interval: 500 * time.Millisecond,
				Timeout:  200 * time.Millisecond,
			},
			wantErr: true,
		},
		{
			name: "zero timeout",
			monitor: Monitor{
				ID:       "mon-8",
				Name:     "No Timeout",
				URL:      "https://example.com",
				Interval: 10 * time.Second,
				Timeout:  0,
			},
			wantErr: true,
		},
		{
			name: "timeout greater than interval",
			monitor: Monitor{
				ID:       "mon-9",
				Name:     "Timeout Exceeds Interval",
				URL:      "https://example.com",
				Interval: 5 * time.Second,
				Timeout:  10 * time.Second,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.monitor.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !errors.Is(err, ErrInvalidMonitor) {
					t.Fatalf("expected error wrapping ErrInvalidMonitor, got: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestMemoryStore_CreateGetListDelete(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()

	// Empty list initially.
	initial, err := store.List(ctx)
	if err != nil {
		t.Fatalf("List() on empty store failed: %v", err)
	}
	if len(initial) != 0 {
		t.Fatalf("expected 0 monitors, got %d", len(initial))
	}

	// Create two monitors out of alphabetical order.
	mB := validMonitor("b-api")
	mA := validMonitor("a-web")

	if err := store.Create(ctx, mB); err != nil {
		t.Fatalf("Create(b-api) failed: %v", err)
	}
	if err := store.Create(ctx, mA); err != nil {
		t.Fatalf("Create(a-web) failed: %v", err)
	}

	// Duplicate ID must return ErrDuplicateID.
	if err := store.Create(ctx, mA); !errors.Is(err, ErrDuplicateID) {
		t.Fatalf("expected ErrDuplicateID, got: %v", err)
	}

	// Invalid monitor must return ErrInvalidMonitor.
	if err := store.Create(ctx, Monitor{ID: "bad"}); !errors.Is(err, ErrInvalidMonitor) {
		t.Fatalf("expected ErrInvalidMonitor, got: %v", err)
	}

	// Get returns stored monitor with CreatedAt populated.
	got, err := store.Get(ctx, "a-web")
	if err != nil {
		t.Fatalf("Get(a-web) failed: %v", err)
	}
	if got.ID != "a-web" || got.URL != mA.URL {
		t.Fatalf("Get(a-web) mismatch: got %+v", got)
	}
	if got.CreatedAt.IsZero() {
		t.Fatalf("expected CreatedAt to be populated automatically")
	}

	// Missing monitor returns ErrNotFound.
	if _, err := store.Get(ctx, "does-not-exist"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}

	// List returns monitors sorted by ID ascending.
	list, err := store.List(ctx)
	if err != nil {
		t.Fatalf("List() failed: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 monitors, got %d", len(list))
	}
	if list[0].ID != "a-web" || list[1].ID != "b-api" {
		t.Fatalf("expected sorted IDs [a-web, b-api], got [%s, %s]", list[0].ID, list[1].ID)
	}

	// Delete removes the monitor.
	if err := store.Delete(ctx, "a-web"); err != nil {
		t.Fatalf("Delete(a-web) failed: %v", err)
	}
	if _, err := store.Get(ctx, "a-web"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got: %v", err)
	}
	if err := store.Delete(ctx, "a-web"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got: %v", err)
	}
}

func TestMemoryStore_Checks(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()

	// Recording or listing checks for a missing monitor must return ErrNotFound.
	if err := store.RecordCheck(ctx, CheckResult{MonitorID: "missing", Status: StatusUp}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for RecordCheck on missing monitor, got: %v", err)
	}
	if _, err := store.ListChecks(ctx, "missing", 10); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for ListChecks on missing monitor, got: %v", err)
	}

	if err := store.Create(ctx, validMonitor("api-1")); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Record 3 checks in chronological order.
	checks := []CheckResult{
		{MonitorID: "api-1", Status: StatusUp, StatusCode: 200, Latency: 40 * time.Millisecond},
		{MonitorID: "api-1", Status: StatusDown, StatusCode: 503, Latency: 120 * time.Millisecond, Error: "service unavailable"},
		{MonitorID: "api-1", Status: StatusUp, StatusCode: 200, Latency: 35 * time.Millisecond},
	}
	for i, c := range checks {
		if err := store.RecordCheck(ctx, c); err != nil {
			t.Fatalf("RecordCheck[%d] failed: %v", i, err)
		}
	}

	// limit <= 0 returns all checks, newest first.
	all, err := store.ListChecks(ctx, "api-1", 0)
	if err != nil {
		t.Fatalf("ListChecks(all) failed: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 checks, got %d", len(all))
	}
	if all[0].Latency != 35*time.Millisecond || all[1].StatusCode != 503 || all[2].Latency != 40*time.Millisecond {
		t.Fatalf("expected newest-first order, got: %+v", all)
	}
	if all[0].CheckedAt.IsZero() {
		t.Fatalf("expected CheckedAt to be populated automatically")
	}

	// limit > 0 caps the returned slice to the N most recent checks.
	limited, err := store.ListChecks(ctx, "api-1", 2)
	if err != nil {
		t.Fatalf("ListChecks(limit=2) failed: %v", err)
	}
	if len(limited) != 2 {
		t.Fatalf("expected 2 checks, got %d", len(limited))
	}
	if limited[0].Latency != 35*time.Millisecond || limited[1].StatusCode != 503 {
		t.Fatalf("unexpected limited results: %+v", limited)
	}

	// Defensive copy check: mutating the returned slice must not mutate stored data.
	limited[0].Error = "mutated by caller"
	again, err := store.ListChecks(ctx, "api-1", 1)
	if err != nil {
		t.Fatalf("ListChecks(re-read) failed: %v", err)
	}
	if again[0].Error != "" {
		t.Fatalf("store internal state was mutated by caller: got Error=%q", again[0].Error)
	}

	// Deleting a monitor must clear its check history too.
	if err := store.Delete(ctx, "api-1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if err := store.Create(ctx, validMonitor("api-1")); err != nil {
		t.Fatalf("re-Create failed: %v", err)
	}
	afterRecreate, err := store.ListChecks(ctx, "api-1", 0)
	if err != nil {
		t.Fatalf("ListChecks after recreate failed: %v", err)
	}
	if len(afterRecreate) != 0 {
		t.Fatalf("expected 0 checks after delete+recreate, got %d", len(afterRecreate))
	}
}

func TestMemoryStore_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	store := NewMemoryStore()
	if err := store.Create(ctx, validMonitor("mon-ctx")); !errors.Is(err, context.Canceled) {
		t.Fatalf("Create with canceled ctx: expected context.Canceled, got: %v", err)
	}
	if _, err := store.Get(ctx, "mon-ctx"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Get with canceled ctx: expected context.Canceled, got: %v", err)
	}
}

func TestMemoryStore_ConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()

	const workers = 10
	const iterations = 25

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				id := fmt.Sprintf("w%d-m%d", workerID, i)
				if err := store.Create(ctx, validMonitor(id)); err != nil {
					t.Errorf("Create(%s) error: %v", id, err)
					return
				}
				if _, err := store.Get(ctx, id); err != nil {
					t.Errorf("Get(%s) error: %v", id, err)
				}
				if err := store.RecordCheck(ctx, CheckResult{
					MonitorID:  id,
					Status:     StatusUp,
					StatusCode: 200,
					Latency:    10 * time.Millisecond,
				}); err != nil {
					t.Errorf("RecordCheck(%s) error: %v", id, err)
				}
				if _, err := store.ListChecks(ctx, id, 5); err != nil {
					t.Errorf("ListChecks(%s) error: %v", id, err)
				}
				if _, err := store.List(ctx); err != nil {
					t.Errorf("List() error: %v", err)
				}
				if i%2 == 0 {
					if err := store.Delete(ctx, id); err != nil {
						t.Errorf("Delete(%s) error: %v", id, err)
					}
				}
			}
		}(w)
	}

	wg.Wait()
}
