//go:build !windows

package sound

import "os/exec"

func hideWindow(_ *exec.Cmd) {}
