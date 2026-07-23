// Package keyedmutex provides a mutex per key, letting callers serialize
// operations on the same resource while operations on different resources
// run fully in parallel.
package keyedmutex

import "sync"

// Map is a set of mutexes keyed by an arbitrary string. Entries are
// created on first use and removed once nothing references them, so the
// map doesn't grow unbounded over the process lifetime.
type Map struct {
	mu    sync.Mutex
	locks map[string]*entry
}

type entry struct {
	mu       sync.Mutex
	refCount int
}

// New returns an empty Map.
func New() *Map {
	return &Map{locks: make(map[string]*entry)}
}

// Lock acquires the lock for key, blocking until it's available, and
// returns an unlock function the caller must call exactly once to release
// it.
func (m *Map) Lock(key string) (unlock func()) {
	m.mu.Lock()
	e, ok := m.locks[key]
	if !ok {
		e = &entry{}
		m.locks[key] = e
	}
	e.refCount++
	m.mu.Unlock()

	e.mu.Lock()

	var unlocked bool
	return func() {
		if unlocked {
			panic("keyedmutex: unlock called more than once")
		}
		unlocked = true

		e.mu.Unlock()

		m.mu.Lock()
		e.refCount--
		if e.refCount == 0 {
			delete(m.locks, key)
		}
		m.mu.Unlock()
	}
}
