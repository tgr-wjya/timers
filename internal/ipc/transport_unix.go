//go:build !windows

package ipc

import (
	"net"
	"os"
	"path/filepath"
	"time"
)

func listenIPC(addr string) (net.Listener, error) {
	dir := filepath.Dir(addr)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	_ = os.Remove(addr)

	l, err := net.Listen("unix", addr)
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(addr, 0600)
	return l, nil
}

func dialIPC(addr string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("unix", addr, timeout)
}

func cleanupIPC(addr string) {
	_ = os.Remove(addr)
}
