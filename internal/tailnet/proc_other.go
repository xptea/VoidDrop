//go:build !windows

package tailnet

import "os/exec"

// quiet runs cmd without a window, which only Windows would open.
func quiet(*exec.Cmd) {}
