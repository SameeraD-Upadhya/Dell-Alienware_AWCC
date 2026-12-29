//go:build linux

package ipc

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"
)

const ioTimeout = 2 * time.Second

// Handler processes a single IPC request and returns a response.
type Handler func(req Request) Response

// Server serves newline-delimited JSON requests over a Unix domain socket.
type Server struct {
	listener net.Listener
	path     string
	handler  Handler
	policy   PeerPolicy
}

func Listen(socketPath string, handler Handler) (*Server, error) {
	return ListenWithPolicy(socketPath, PeerPolicy{
		AllowRoot:   true,
		AllowedUIDs: map[uint32]bool{uint32(os.Geteuid()): true},
	}, handler)
}

func ListenWithPolicy(socketPath string, policy PeerPolicy, handler Handler) (*Server, error) {
	if socketPath == "" {
		socketPath = DefaultSocketPath
	}
	if err := os.MkdirAll(filepath.Dir(socketPath), 0o755); err != nil {
		return nil, err
	}
	_ = os.Remove(socketPath)

	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(socketPath, 0o660); err != nil {
		_ = ln.Close()
		return nil, err
	}
	return &Server{listener: ln, path: socketPath, handler: handler, policy: policy}, nil
}

func (s *Server) Serve() error {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			continue
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(ioTimeout))

	if uc, ok := conn.(*net.UnixConn); ok {
		uid, gid, _, err := ReadPeerCred(uc)
		if err != nil || !s.policy.Allow(uid, gid) {
			_ = WriteJSON(conn, Response{OK: false, Error: "peer credential denied"})
			return
		}
	}

	var req Request
	if err := ReadJSON(conn, &req); err != nil {
		_ = WriteJSON(conn, Response{OK: false, Error: err.Error()})
		return
	}
	resp := s.handler(req)
	_ = WriteJSON(conn, resp)
}

func (s *Server) Close() error {
	err := s.listener.Close()
	_ = os.Remove(s.path)
	return err
}
