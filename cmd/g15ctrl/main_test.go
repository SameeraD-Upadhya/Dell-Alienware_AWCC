package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestDispatchVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	code := dispatch([]string{"version"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr: %s)", code, errOut.String())
	}
	if !strings.HasPrefix(out.String(), "g15ctrl ") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestDispatchHelp(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"-h"}, {"--help"}} {
		var out, errOut bytes.Buffer
		if code := dispatch(args, &out, &errOut); code != 0 {
			t.Fatalf("args %v: expected exit 0, got %d", args, code)
		}
		if !strings.Contains(out.String(), "version") {
			t.Fatalf("args %v: expected usage listing version, got %q", args, out.String())
		}
	}
}

func TestDispatchNoArgsLaunchesDefault(t *testing.T) {
	prev := noArgRunner
	called := false
	noArgRunner = func(_, _ io.Writer) int {
		called = true
		return 0
	}
	t.Cleanup(func() { noArgRunner = prev })

	var out, errOut bytes.Buffer
	if code := dispatch([]string{}, &out, &errOut); code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !called {
		t.Fatal("expected no-arg launch to invoke default tray runner instead of printing usage")
	}
}

func TestDispatchUnknown(t *testing.T) {
	var out, errOut bytes.Buffer
	code := dispatch([]string{"bogus"}, &out, &errOut)
	if code == 0 {
		t.Fatalf("expected non-zero exit code for unknown command")
	}
	if !strings.Contains(errOut.String(), "unknown command: bogus") {
		t.Fatalf("unexpected stderr: %q", errOut.String())
	}
}
