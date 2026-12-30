//go:build windows

package ipc

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"strings"
	"time"

	"github.com/Microsoft/go-winio"
)

func normalizePipePath(addr string) string {
	if strings.HasPrefix(addr, `\\.\pipe\`) {
		return addr
	}
	sum := sha256.Sum256([]byte(addr))
	return `\\.\pipe\timers-` + hex.EncodeToString(sum[:8])
}

func listenIPC(addr string) (net.Listener, error) {
	return winio.ListenPipe(normalizePipePath(addr), nil)
}

func dialIPC(addr string, timeout time.Duration) (net.Conn, error) {
	return winio.DialPipe(normalizePipePath(addr), &timeout)
}

func cleanupIPC(_ string) {}
