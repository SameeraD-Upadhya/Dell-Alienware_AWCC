package safety

import (
	"sync"
	"testing"
)

func TestWatchShutdownStopIdempotent(t *testing.T) {
	var once sync.Once
	var called int
	stop := WatchShutdown(func() {
		once.Do(func() { called++ })
	})
	stop()
	stop()
	if called != 0 {
		t.Fatalf("unexpected shutdown call on Stop: %d", called)
	}
}
