//go:build linux

package ipc

import (
	"path/filepath"
	"testing"
)

func TestUnixSocketRoundTrip(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "g15ctrl.sock")
	srv, err := Listen(sock, func(req Request) Response {
		if req.Cmd == "status" {
			return Response{OK: true, Profile: 0xA0, Temps: map[byte]int{1: 55}}
		}
		return Response{OK: false, Error: "unknown"}
	})
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer srv.Close()
	go func() { _ = srv.Serve() }()

	resp, err := Send(sock, Request{Cmd: "status"})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if !resp.OK || resp.Profile != 0xA0 || resp.Temps[1] != 55 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
