package logutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRotatingWriter(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "g15ctrl.log")

	w, err := NewRotatingWriter(path, 20, 2)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer w.Close()

	for _, msg := range []string{"line-one-123\n", "line-two-456\n", "line-three-7\n"} {
		if _, err := w.Write([]byte(msg)); err != nil {
			t.Fatalf("write %q: %v", msg, err)
		}
	}

	cur, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read current: %v", err)
	}
	if !strings.Contains(string(cur), "line-three-7") {
		t.Fatalf("unexpected current log: %q", string(cur))
	}

	b1, err := os.ReadFile(path + ".1")
	if err != nil {
		t.Fatalf("read backup 1: %v", err)
	}
	if !strings.Contains(string(b1), "line-two-456") {
		t.Fatalf("unexpected backup 1: %q", string(b1))
	}

	b2, err := os.ReadFile(path + ".2")
	if err != nil {
		t.Fatalf("read backup 2: %v", err)
	}
	if !strings.Contains(string(b2), "line-one-123") {
		t.Fatalf("unexpected backup 2: %q", string(b2))
	}
}

func TestRotatingWriterInvalidArgs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.log")
	if _, err := NewRotatingWriter(path, 0, 1); err == nil {
		t.Fatal("expected error for zero maxSize")
	}
	if _, err := NewRotatingWriter(path, 100, -1); err == nil {
		t.Fatal("expected error for negative backups")
	}
}
