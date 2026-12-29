//go:build linux

package ipc

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestPeerPolicy(t *testing.T) {
	pol := PeerPolicy{
		AllowRoot:   true,
		AllowedUIDs: map[uint32]bool{1000: true},
		AllowedGIDs: map[uint32]bool{200: true},
	}
	if !pol.Allow(0, 0) {
		t.Fatal("expected root allowed")
	}
	if !pol.Allow(1000, 999) {
		t.Fatal("expected allowed UID accepted")
	}
	if !pol.Allow(999, 200) {
		t.Fatal("expected allowed GID accepted")
	}
	if pol.Allow(999, 999) {
		t.Fatal("expected unknown UID/GID rejected")
	}
}

func TestReadPeerCredSelf(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "cred.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	done := make(chan struct{})
	var gotUID, gotGID uint32
	var gotPID int32
	var gotErr error

	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			gotErr = err
			return
		}
		defer conn.Close()
		gotUID, gotGID, gotPID, gotErr = ReadPeerCred(conn.(*net.UnixConn))
	}()

	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	<-done

	if gotErr != nil {
		t.Fatalf("ReadPeerCred: %v", gotErr)
	}
	if int(gotUID) != os.Geteuid() || int(gotGID) != os.Getegid() || int(gotPID) != os.Getpid() {
		t.Fatalf("got (uid=%d gid=%d pid=%d), want (%d %d %d)",
			gotUID, gotGID, gotPID, os.Geteuid(), os.Getegid(), os.Getpid())
	}
}
