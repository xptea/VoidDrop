// Package tailnet reads this computer's place on Tailscale: whether it
// runs, its name and addresses, and the account it is logged in to.
package tailnet

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// State is how Tailscale is on this computer.
type State int

const (
	Unknown      State = iota // not read yet
	NotInstalled              // no tailscale command
	Stopped                   // installed, not connected
	NeedsLogin                // connected to nothing: log in first
	Running
)

// Status is this computer on the tailnet.
type Status struct {
	State    State
	HostName string // as Tailscale names it, "seth-desktop"
	DNSName  string // its MagicDNS name, "seth-desktop.tail1234.ts.net"
	IPv4     string // 100.x.y.z
	IPv6     string
	Account  string // the login of the tailnet's account
	OS       string
	Version  string
	UserID   int64 // the account this computer is logged in as
}

// raw is the part of `tailscale status --json` VoidDrop reads.
type raw struct {
	Version      string
	BackendState string
	Self         *struct {
		UserID       int64
		HostName     string
		DNSName      string
		OS           string
		TailscaleIPs []string
	}
	CurrentTailnet *struct{ Name string }
}

// command is the tailscale command: on the PATH, or where Tailscale's
// installer puts it. VoidDrop looks there too because its PATH is the one
// it started with: on Windows, installing Tailscale while VoidDrop runs
// adds it to the PATH of programs started later, and "Check again" never
// found it until VoidDrop restarted.
func command() string {
	if p, err := exec.LookPath("tailscale"); err == nil {
		return p
	}
	for _, p := range installedAt() {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "tailscale"
}

// installedAt is where Tailscale's installer puts the command.
func installedAt() []string {
	switch runtime.GOOS {
	case "darwin":
		return []string{"/Applications/Tailscale.app/Contents/MacOS/Tailscale"}
	case "windows":
		var at []string
		for _, env := range []string{"ProgramW6432", "ProgramFiles"} {
			if dir := os.Getenv(env); dir != "" {
				at = append(at, filepath.Join(dir, "Tailscale", "tailscale.exe"))
			}
		}
		return append(at, `C:\Program Files\Tailscale\tailscale.exe`)
	}
	return []string{"/usr/bin/tailscale", "/usr/local/bin/tailscale", "/usr/sbin/tailscale"}
}

// tailscale runs the tailscale command with args and returns its output.
//
// On macOS the command is often the Tailscale app's own binary, which is
// both the app and the CLI. Run from Terminal it acts as the CLI; run from
// an app opened in Finder it starts as the app and prints nothing, so
// VoidDrop thought Tailscale was off. TAILSCALE_BE_CLI=1 makes it the CLI.
func tailscale(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, command(), args...)
	cmd.Env = append(os.Environ(), "TAILSCALE_BE_CLI=1")
	quiet(cmd)
	return cmd.Output()
}

// Read asks Tailscale for this computer's status.
func Read(ctx context.Context) (Status, error) {
	out, err := tailscale(ctx, "status", "--json")
	var ee *exec.Error
	if errors.As(err, &ee) || errors.Is(err, fs.ErrNotExist) {
		// No tailscale command, nor the macOS app.
		return Status{State: NotInstalled}, nil
	}
	if len(out) == 0 && err != nil {
		// No answer from the daemon: installed but not running.
		return Status{State: Stopped}, nil
	}
	return Parse(out)
}

// Parse reads the JSON of `tailscale status --json`.
func Parse(data []byte) (Status, error) {
	var r raw
	if err := json.Unmarshal(data, &r); err != nil {
		return Status{State: Stopped}, err
	}
	st := Status{Version: strings.SplitN(r.Version, "-", 2)[0]}
	switch r.BackendState {
	case "Running":
		st.State = Running
	case "NeedsLogin", "NeedsMachineAuth":
		st.State = NeedsLogin
	default:
		st.State = Stopped
	}
	if s := r.Self; s != nil {
		st.HostName, st.OS, st.UserID = s.HostName, s.OS, s.UserID
		st.DNSName = strings.TrimSuffix(s.DNSName, ".")
		for _, ip := range s.TailscaleIPs {
			if strings.Contains(ip, ":") {
				st.IPv6 = ip
			} else {
				st.IPv4 = ip
			}
		}
	}
	if t := r.CurrentTailnet; t != nil {
		st.Account = t.Name
	}
	return st, nil
}
