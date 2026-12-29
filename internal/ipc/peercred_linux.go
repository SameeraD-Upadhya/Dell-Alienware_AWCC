//go:build linux

package ipc

import (
	"fmt"
	"net"
	"syscall"
)

// PeerPolicy decides which Unix socket peer credentials may send commands.
type PeerPolicy struct {
	AllowRoot   bool
	AllowedUIDs map[uint32]bool
	AllowedGIDs map[uint32]bool
}

func (p PeerPolicy) Allow(uid, gid uint32) bool {
	if p.AllowRoot && uid == 0 {
		return true
	}
	if p.AllowedUIDs[uid] {
		return true
	}
	if p.AllowedGIDs[gid] {
		return true
	}
	return false
}

// ReadPeerCred retrieves the peer UID, GID, and PID via SO_PEERCRED.
func ReadPeerCred(conn *net.UnixConn) (uid, gid uint32, pid int32, err error) {
	rc, err := conn.SyscallConn()
	if err != nil {
		return 0, 0, 0, err
	}
	var cred *syscall.Ucred
	var sockErr error
	if err := rc.Control(func(fd uintptr) {
		cred, sockErr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return 0, 0, 0, err
	}
	if sockErr != nil {
		return 0, 0, 0, fmt.Errorf("getsockopt SO_PEERCRED: %w", sockErr)
	}
	return cred.Uid, cred.Gid, cred.Pid, nil
}
