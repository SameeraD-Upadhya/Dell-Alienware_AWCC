//go:build linux

package ipc

import (
	"net"
	"time"
)

// Send connects to socketPath, sends req, and reads a single Response.
func Send(socketPath string, req Request) (Response, error) {
	if socketPath == "" {
		socketPath = DefaultSocketPath
	}
	conn, err := net.DialTimeout("unix", socketPath, ioTimeout)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(ioTimeout))

	if err := WriteJSON(conn, req); err != nil {
		return Response{}, err
	}
	var resp Response
	if err := ReadJSON(conn, &resp); err != nil {
		return Response{}, err
	}
	return resp, nil
}
