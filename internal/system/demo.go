package system

import (
	"context"
	"os"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// Demo is VoidDrop for showing off, VOIDDROP_DEMO=1: sample devices that
// take sends as the demo plays them, sample folders, a made-up This
// computer, and nothing kept or changed on the computer. Ctrl+Shift+A
// shows the prompt a new device of another account brings up.
//
// VOIDDROP_DEMO=no-tailscale, stopped, signed-out or no-devices shows
// VoidDrop as it is without Tailscale, or with no other devices.
func DemoMode() bool { return os.Getenv("VOIDDROP_DEMO") != "" }

// demoPlatform keeps nothing and starts nothing at login.
type demoPlatform struct{ *Desktop }

func (demoPlatform) SavePrefs(app.Prefs) error { return nil }
func (demoPlatform) OpenAtLogin() bool         { return true }
func (demoPlatform) SetOpenAtLogin(bool) error { return nil }
func (demoPlatform) Version() string           { return "0.1.0" }
func (demoPlatform) CheckForUpdates()          {}

// SetUpDemo makes st the demo's. Its devices and folders are app.New's.
func SetUpDemo(st *app.State, d *Desktop) {
	st.Platform = demoPlatform{d}
	status := tailnet.Status{State: tailnet.Running, HostName: "seth-desktop", OS: "linux",
		DNSName: "seth-desktop.tail1234.ts.net", IPv4: "100.82.0.4", Account: "seth@example.com",
		Version: "1.106.4", UserID: 7}
	switch os.Getenv("VOIDDROP_DEMO") {
	case "no-tailscale":
		status = tailnet.Status{State: tailnet.NotInstalled}
	case "stopped":
		status = tailnet.Status{State: tailnet.Stopped}
	case "signed-out":
		status = tailnet.Status{State: tailnet.NeedsLogin}
	case "no-devices":
		st.Devices.Set(nil)
		st.KeepTarget()
	}
	st.ReadTailnet = func(context.Context) (tailnet.Status, error) { return status, nil }
	st.UseTrust(receiver.NewTrust([]receiver.Known{
		{ID: "nAlex", Name: "alex-laptop", Login: "alex@example.com", Allowed: true},
		{ID: "nJordan", Name: "jordan-pc", Login: "jordan@example.com"},
	}))
	st.DemoAsk = func() {
		go st.AskToReceive(context.Background(), tailnet.Peer{
			ID: "nSam", Name: "sam-macbook", Login: "sam@example.com", OS: "macOS"})
	}
}
