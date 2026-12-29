package core

import (
	"testing"
	"time"
)

func TestFailsafeEngageAndRelease(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	fs := NewFailsafe(95, 87, 8, 3*time.Second, func() time.Time { return now })

	if eng, rel := fs.Evaluate(90, 80); eng || rel {
		t.Fatal("normal temps must not trigger failsafe")
	}
	if eng, _ := fs.Evaluate(95, 70); eng {
		t.Fatal("must not engage before 3s hold")
	}
	now = now.Add(2 * time.Second)
	if eng, _ := fs.Evaluate(96, 70); eng {
		t.Fatal("must not engage at 2s")
	}
	now = now.Add(1 * time.Second)
	if eng, _ := fs.Evaluate(95, 70); !eng || !fs.Active() {
		t.Fatal("expected failsafe engage at 3s")
	}

	// Must stay active until BOTH drop <= limit - 8 (CPU <= 87, GPU <= 79).
	if _, rel := fs.Evaluate(87, 80); rel {
		t.Fatal("must not release while GPU is above release threshold")
	}
	if _, rel := fs.Evaluate(88, 79); rel {
		t.Fatal("must not release while CPU is above release threshold")
	}
	if _, rel := fs.Evaluate(87, 79); !rel || fs.Active() {
		t.Fatal("expected failsafe release once both cooled")
	}
}
