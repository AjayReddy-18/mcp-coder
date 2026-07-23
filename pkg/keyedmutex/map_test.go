package keyedmutex

import (
	"sync"
	"testing"
	"time"
)

func TestMap_SameKeySerializes(t *testing.T) {
	m := New()

	unlock1 := m.Lock("repo-a")

	acquired := make(chan struct{})
	go func() {
		unlock2 := m.Lock("repo-a")
		close(acquired)
		unlock2()
	}()

	select {
	case <-acquired:
		t.Fatal("second Lock on the same key returned before the first was released")
	case <-time.After(50 * time.Millisecond):
	}

	unlock1()

	select {
	case <-acquired:
	case <-time.After(time.Second):
		t.Fatal("second Lock never acquired after the first was released")
	}
}

func TestMap_DifferentKeysRunConcurrently(t *testing.T) {
	m := New()

	unlock1 := m.Lock("repo-a")
	defer unlock1()

	acquired := make(chan struct{})
	go func() {
		unlock2 := m.Lock("repo-b")
		close(acquired)
		unlock2()
	}()

	select {
	case <-acquired:
	case <-time.After(time.Second):
		t.Fatal("Lock on a different key blocked on an unrelated key's lock")
	}
}

func TestMap_CleansUpEntryAfterUnlock(t *testing.T) {
	m := New()

	unlock := m.Lock("repo-a")
	unlock()

	m.mu.Lock()
	_, exists := m.locks["repo-a"]
	m.mu.Unlock()
	if exists {
		t.Error("entry for \"repo-a\" should be removed once no one holds or awaits it")
	}
}

func TestMap_DoubleUnlockPanics(t *testing.T) {
	m := New()
	unlock := m.Lock("repo-a")
	unlock()

	defer func() {
		if recover() == nil {
			t.Error("second call to unlock: want panic")
		}
	}()
	unlock()
}

func TestMap_ManyGoroutinesSameKeyNeverOverlap(t *testing.T) {
	m := New()
	var active int
	var maxActive int
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unlock := m.Lock("shared")
			defer unlock()

			mu.Lock()
			active++
			if active > maxActive {
				maxActive = active
			}
			mu.Unlock()

			time.Sleep(time.Millisecond)

			mu.Lock()
			active--
			mu.Unlock()
		}()
	}
	wg.Wait()

	if maxActive != 1 {
		t.Errorf("maxActive = %d, want 1 (same-key critical sections must never overlap)", maxActive)
	}
}
