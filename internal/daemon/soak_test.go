package daemon

import (
	"runtime"
	"testing"
	"time"

	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/core"
	"github.com/SameeraD-Upadhya/Dell-Alienware_AWCC/internal/hal"
)

func TestDaemonSoakMemoryAndGoroutines(t *testing.T) {
	m := hal.NewMock()
	svc := NewService(m, m.Caps, 10*time.Millisecond, func() (string, bool, error) {
		return "", false, nil
	}, nil)
	c := core.DefaultCurve()
	c.Enabled = true
	svc.ConfigureThermal(c, 95, 87, 8)

	// Warm up before taking baseline measurements.
	for i := 0; i < 25; i++ {
		m.Temps[0x01] = 55 + (i % 25)
		m.Temps[0x06] = 45 + (i % 20)
		svc.pollOnce(false)
		_ = svc.LatestStatus()
	}

	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	gBefore := runtime.NumGoroutine()

	for i := 0; i < 500; i++ {
		m.Temps[0x01] = 50 + (i % 35)
		m.Temps[0x06] = 40 + (i % 30)
		svc.pollOnce(false)
		_ = svc.LatestStatus()
	}

	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	gAfter := runtime.NumGoroutine()

	const maxHeapGrowth = 2 * 1024 * 1024
	if after.HeapAlloc > before.HeapAlloc && after.HeapAlloc-before.HeapAlloc > maxHeapGrowth {
		t.Fatalf("excessive heap growth: before=%d after=%d", before.HeapAlloc, after.HeapAlloc)
	}
	if gAfter-gBefore > 2 {
		t.Fatalf("goroutine leak: before=%d after=%d", gBefore, gAfter)
	}
}
