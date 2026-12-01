package monitor

import (
	"errors"
	"time"
)

// Status represents the health state of a monitored endpoint.
type Status string

const (
	StatusUnknown Status = "unknown"
	StatusUp      Status = "up"
	StatusDown    Status = "down"
)

// Sentinel errors returned by the monitor package.
// Callers should check these with errors.Is rather than comparing error strings.
var (
	ErrNotFound       = errors.New("monitor not found")
	ErrInvalidMonitor = errors.New("invalid monitor")
	ErrDuplicateID    = errors.New("monitor already exists")
)

// Monitor defines an HTTP endpoint to check on a recurring interval.
type Monitor struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	URL       string        `json:"url"`
	Interval  time.Duration `json:"interval"`
	Timeout   time.Duration `json:"timeout"`
	CreatedAt time.Time     `json:"created_at"`
}

// CheckResult captures the outcome of a single health check execution.
type CheckResult struct {
	MonitorID  string        `json:"monitor_id"`
	Status     Status        `json:"status"`
	StatusCode int           `json:"status_code,omitempty"`
	Latency    time.Duration `json:"latency"`
	Error      string        `json:"error,omitempty"`
	CheckedAt  time.Time     `json:"checked_at"`
}

// Validate checks that a Monitor has valid fields.
//
// Rules to enforce (Milestone 1):
//   - ID must be non-empty (after trimming whitespace).
//   - Name must be non-empty (after trimming whitespace).
//   - URL must parse cleanly, use "http" or "https" scheme, and have a non-empty Host.
//   - Interval must be at least 1 second (time.Second).
//   - Timeout must be > 0 and <= Interval.
//
// Return an error wrapping ErrInvalidMonitor (using fmt.Errorf("%w: ...", ErrInvalidMonitor))
// when any rule fails.
func (m Monitor) Validate() error {
	// TODO(Milestone 1): implement validation rules.
	return errors.New("TODO: implement Monitor.Validate")
}
