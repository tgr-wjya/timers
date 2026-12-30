package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"os/exec"

	"github.com/tgr-wjya/timers/internal/ipc"
)

func DefaultDBPath() string {
	if env := os.Getenv("TIMER_DB"); env != "" {
		return env
	}
	if dataDir := os.Getenv("XDG_DATA_HOME"); dataDir != "" {
		return filepath.Join(dataDir, "timer", "timers.db")
	}
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
			return filepath.Join(cfgDir, "timer", "timers.db")
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "timer", "timers.db")
}

func defaultLogPath(_ string, dbPath string) string {
	return filepath.Join(filepath.Dir(dbPath), "daemon.log")
}

func EnsureDaemonRunning(socketPath, dbPath string) (*ipc.Client, error) {
	if socketPath == "" {
		socketPath = DefaultSocketPath()
	}
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}

	// 1. Try to connect directly
	client, err := ipc.Dial(socketPath)
	if err == nil && client.Ping() {
		return client, nil
	}
	if client != nil {
		_ = client.Close()
	}

	// 2. Dead/stale socket cleanup (named pipes on Windows are kernel-managed)
	isPipe := strings.HasPrefix(socketPath, `\\.\pipe\`)
	if !isPipe {
		_ = os.Remove(socketPath)
		_ = os.MkdirAll(filepath.Dir(socketPath), 0700)
	}
	_ = os.MkdirAll(filepath.Dir(dbPath), 0700)

	// 3. Spawn detached daemon process
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("unable to determine binary path: %w", err)
	}

	cmd := exec.Command(exe, "daemon", "--socket", socketPath, "--db", dbPath)
	logPath := defaultLogPath(socketPath, dbPath)
	logFile, logErr := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if logErr == nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
		defer logFile.Close()
	}

	cmd.SysProcAttr = detachedSysProcAttr()

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to auto-spawn daemon: %w", err)
	}

	// 4. Poll socket until ready
	var readyClient *ipc.Client
	for i := 0; i < 40; i++ {
		time.Sleep(30 * time.Millisecond)
		c, err := ipc.Dial(socketPath)
		if err == nil && c.Ping() {
			readyClient = c
			break
		}
		if c != nil {
			_ = c.Close()
		}
	}

	if readyClient == nil {
		daemonLog, _ := os.ReadFile(logPath)
		return nil, fmt.Errorf("daemon started but socket %s was not ready in time (log: %s)", socketPath, string(daemonLog))
	}

	return readyClient, nil
}
