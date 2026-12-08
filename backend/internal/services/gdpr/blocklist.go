package gdpr

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// ErasedUsers is the set of erased (tombstone) user ids. Access tokens are
// stateless and live up to 7 days, so the JWT check consults this set to
// reject tokens of erased users (config.JWTConfig.Blocklist). Contains is on
// the per-request path: one atomic load and a map lookup.
//
// Each instance reloads the set from the database periodically, so an
// erasure done on another instance takes effect within the refresh interval.
type ErasedUsers struct {
	ids  atomic.Pointer[map[string]struct{}]
	mu   sync.Mutex // serializes writers
	load func(ctx context.Context) ([]string, error)
}

// NewErasedUsers creates an empty set that reloads with load.
func NewErasedUsers(load func(ctx context.Context) ([]string, error)) *ErasedUsers {
	e := &ErasedUsers{load: load}
	empty := map[string]struct{}{}
	e.ids.Store(&empty)
	return e
}

// Contains reports whether userID was erased. Safe on a nil receiver.
func (e *ErasedUsers) Contains(userID string) bool {
	if e == nil {
		return false
	}
	m := e.ids.Load()
	if m == nil {
		return false
	}
	_, ok := (*m)[userID]
	return ok
}

// Add marks userID as erased on this instance right away.
func (e *ErasedUsers) Add(userID string) {
	if e == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	old := *e.ids.Load()
	next := make(map[string]struct{}, len(old)+1)
	for k := range old {
		next[k] = struct{}{}
	}
	next[userID] = struct{}{}
	e.ids.Store(&next)
}

// Reload replaces the set with the ids from the database.
func (e *ErasedUsers) Reload(ctx context.Context) error {
	ids, err := e.load(ctx)
	if err != nil {
		return err
	}
	next := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		next[id] = struct{}{}
	}
	e.mu.Lock()
	e.ids.Store(&next)
	e.mu.Unlock()
	return nil
}

// Run reloads the set every interval until ctx is done.
func (e *ErasedUsers) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := e.Reload(ctx); err != nil {
				slog.Error("gdpr: failed to reload erased users", "error", err)
			}
		}
	}
}
