//go:build !windows

package ui

import "io"

func enableVirtualTerminal(_ io.Writer) {}
