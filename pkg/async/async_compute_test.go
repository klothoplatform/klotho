package async

import (
	"testing"
	"time"
)

func TestConcurrentMapComputeDeleteNoDeadlock(t *testing.T) {
	m := ConcurrentMap[string, int]{}
	m.Set("k", 1)

	done := make(chan struct{})
	go func() {
		m.Compute("k", func(_ string, _ int) (int, bool) {
			return 0, false
		})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("ConcurrentMap.Compute deadlocked when computeFunc returned ok=false")
	}

	if _, ok := m.Get("k"); ok {
		t.Fatal("expected key 'k' to be deleted")
	}
}
