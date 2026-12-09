package tailnet

import (
	"os/exec"
	"syscall"
)

// createNoWindow keeps Windows from opening a console for the command.
const createNoWindow = 0x08000000

// quiet runs cmd without a window. VoidDrop has no console, so Windows
// opened one for the tailscale command each time it ran: a terminal
// flashed up every few seconds, as the devices were read.
func quiet(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
