package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCLICommands(t *testing.T) {
	tmpDir := t.TempDir()
	binName := "timer_bin"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(tmpDir, binName)
	runtimeDir := filepath.Join(tmpDir, "runtime")
	dataDir := filepath.Join(tmpDir, "data")

	// 1. Build binary
	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	buildCmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build binary: %v, output: %s", err, string(out))
	}

	runCLI := func(args ...string) (string, error) {
		cmd := exec.Command(binPath, args...)
		cmd.Env = append(os.Environ(),
			"XDG_RUNTIME_DIR="+runtimeDir,
			"XDG_DATA_HOME="+dataDir,
		)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	// 2. Test --help & --version
	out, err := runCLI("--help")
	if err != nil {
		t.Fatalf("failed to run --help: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "Usage:") || !strings.Contains(out, "--title") {
		t.Fatalf("expected usage info in help, got: %s", out)
	}

	out, err = runCLI("--version")
	if err != nil {
		t.Fatalf("failed to run --version: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "timer ") {
		t.Fatalf("expected version output, got: %s", out)
	}

	// 3. Test daemon status BEFORE starting: must be inactive and NOT auto-spawn!
	out, err = runCLI("daemon", "status")
	if err != nil {
		t.Fatalf("failed to run daemon status: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "inactive") {
		t.Fatalf("expected daemon status to be inactive, got: %s", out)
	}

	// 4. Test start timer with -t title and -m (mute)
	out, err = runCLI("1s", "-t", "CLI Test", "-m")
	if err != nil {
		t.Fatalf("failed to start timer: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "CLI Test") || !strings.Contains(out, "started") {
		t.Fatalf("expected started confirmation, got: %s", out)
	}

	// 5. Test daemon status AFTER starting: must now be active!
	out, err = runCLI("daemon", "status")
	if err != nil {
		t.Fatalf("failed to run daemon status: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "active") {
		t.Fatalf("expected daemon status to be active, got: %s", out)
	}

	// 6. Test pomodoro flags
	out, err = runCLI("pomodoro", "Focus", "--work", "1s", "--break", "1s", "--long", "2s", "--rounds", "2", "-m")
	if err != nil {
		t.Fatalf("failed to start pomodoro: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "Pomodoro started") || !strings.Contains(out, "Round 1/2") {
		t.Fatalf("expected pomodoro confirmation with 2 rounds, got: %s", out)
	}

	// 7. Test start another and cancel all
	out, err = runCLI("10m", "Cancel Me", "-m")
	if err != nil {
		t.Fatalf("failed to start second timer: %v, output: %s", err, out)
	}
	out, err = runCLI("cancel", "all")
	if err != nil {
		t.Fatalf("failed to cancel all: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "All active timers cancelled") {
		t.Fatalf("expected cancel all confirmation, got: %s", out)
	}

	// 8. Test log with -l limit
	out, err = runCLI("log", "--today", "-l", "5")
	if err != nil {
		t.Fatalf("failed to query log: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "CLI Test") {
		t.Fatalf("expected 'CLI Test' in log, got: %s", out)
	}

	// 9. Test stats
	out, err = runCLI("stats")
	if err != nil {
		t.Fatalf("failed to query stats: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "Focus Summary") {
		t.Fatalf("expected focus summary in stats, got: %s", out)
	}

	// 10. Test stop daemon and wait until inactive (important on Windows so SQLite handles release before TempDir cleanup)
	out, err = runCLI("daemon", "stop")
	if err != nil {
		t.Fatalf("failed to stop daemon: %v, output: %s", err, out)
	}
	if !strings.Contains(out, "shutting down") && !strings.Contains(out, "stopped") {
		t.Fatalf("expected daemon stop confirmation, got: %s", out)
	}

	inactive := false
	for i := 0; i < 20; i++ {
		time.Sleep(100 * time.Millisecond)
		out, _ = runCLI("daemon", "status")
		if strings.Contains(out, "inactive") {
			inactive = true
			break
		}
	}
	if !inactive {
		t.Fatalf("expected status inactive after stop, got: %s", out)
	}
}
