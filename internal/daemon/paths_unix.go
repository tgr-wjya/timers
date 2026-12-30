//go:build !windows

package daemon

import (
	"fmt"
	"os"
	"path/filepath"
)

func DefaultSocketPath() string {
	if env := os.Getenv("TIMER_SOCKET"); env != "" {
		return env
	}
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = filepath.Join(os.TempDir(), fmt.Sprintf("timer-%d", os.Getuid()))
	}
	return filepath.Join(runtimeDir, "timer.sock")
}
