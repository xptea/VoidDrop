package views

import (
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/tailnet"
	"github.com/xptea/voiddrop/internal/theme"
)

// The This computer page: this computer as Tailscale sees it, which is how
// your other devices reach it, and whether VoidDrop takes their sends.
// Devices of your own Tailscale account can send to it; another
// account's device asks once (ask.go), and the answer is listed here.

var (
	netCard = s.Of(s.Gap(12), s.Align(s.Center), s.Padding(12), s.Radius(12),
		s.Background(s.Palette.Text.Alpha(0.04)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	infoLine  = s.Of(s.Gap(10), s.Align(s.Center), s.Height(32))
	infoLabel = s.Of(s.Width(80), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	infoValue = s.Of(s.Grow(1), s.Basis(0), s.FontSize(14), s.SingleLine(true))
	codeLine  = s.Of(s.Gap(8), s.Align(s.Center), s.PaddingX(10), s.Height(34), s.Radius(8),
		s.Background(s.Palette.Text.Alpha(0.06)))
)

func thisComputerPage(st *app.State) {
	n := st.Net
	status := n.Status.Get
	state := func() tailnet.State { return n.Status.Get().State }
	// Read Tailscale as the page opens: posted, so it runs as a handler,
	// which may write, after this render.
	ui.Current().Post(st.ReadNet)

	ui.Row().Style(netCard).Children(func() {
		ui.Icon(func() *ui.SVG { return icons.ForDevice(iconOfOS(status().OS)) }).Style(s.Width(28), s.Height(28))
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				if h := status().HostName; h != "" {
					return model.PrettyHost(h)
				}
				return "This computer"
			}).Style(s.FontSize(15), s.FontWeight(s.Bold), s.SingleLine(true))
			ui.Text(func() string {
				if n.Reading.Get() && state() == tailnet.Unknown {
					return "Checking Tailscale…"
				}
				switch state() {
				case tailnet.Running:
					return "Connected to Tailscale"
				case tailnet.NotInstalled:
					return "Tailscale isn't installed"
				case tailnet.NeedsLogin:
					return "Tailscale needs you to log in"
				case tailnet.Stopped:
					return "Tailscale is off"
				}
				return ""
			}).Style(theme.Muted, s.FontSize(13))
		})
		ui.Button("").Label("Refresh").Tooltip("Check again").Style(theme.GhostIcon).
			Disabled(n.Reading.Get).
			OnClick(st.ReadNet).
			Children(func() { ui.Icon(icons.Refresh).Style(theme.SmallIcon) })
	})

	ui.Show(func() bool { return state() == tailnet.Running }, func() {
		ui.Column().Style(s.Gap(0)).Children(func() {
			infoRow("Address", func() string { return status().IPv4 })
			infoRow("Name", func() string { return status().DNSName })
			infoRow("Account", func() string { return status().Account })
		})
		ui.Box().Style(s.Height(4))
		toggleLine(icons.Download, "Receive from my devices", "Receive from my devices", n.Receiving)
		otherDevices(st)
	})

	ui.Show(func() bool { return state() == tailnet.NotInstalled }, func() {
		ui.Row().Style(s.Justify(s.Start)).Children(func() {
			ui.PrimaryButton("Get Tailscale").Style(theme.AccentButton).
				OnClick(func() { ui.Current().OpenURL("https://tailscale.com/download") })
		})
	})

	ui.Show(func() bool { s := state(); return s == tailnet.Stopped || s == tailnet.NeedsLogin }, func() {
		if runtime.GOOS == "linux" {
			ui.Text("Connect it in a terminal:").Style(s.FontSize(13))
			ui.Row().Style(codeLine).Children(func() {
				ui.Text("sudo tailscale up").Style(s.Grow(1), s.FontSize(13))
				copyButton("Copy command", func() string { return "sudo tailscale up" })
			})
		} else {
			ui.Text("Open the Tailscale app and connect, then check again.").Style(s.FontSize(13))
		}
	})
}

// infoRow is one fact about this computer, with a button that copies it.
func infoRow(label string, value func() string) {
	ui.Row().Style(infoLine).Children(func() {
		ui.Text(label).Style(infoLabel)
		ui.Text(value).Style(infoValue)
		copyButton("Copy "+strings.ToLower(label), value)
	})
}

// copyButton copies what value says, and shows a check until the pointer
// leaves it.
func copyButton(label string, value func() string) {
	copied := ui.NewSignal(false)
	ui.Button("").Label(label).Tooltip("Copy").Style(theme.GhostIcon).
		OnHover(func(in bool) {
			if !in {
				copied.Set(false)
			}
		}).
		OnClick(func() {
			ui.Current().Clipboard().SetText(ui.Untrack(value))
			copied.Set(true)
		}).
		Children(func() {
			ui.Icon(func() *ui.SVG {
				if copied.Get() {
					return icons.Check
				}
				return icons.Copy
			}).Style(theme.SmallIcon, s.TextColor(s.Palette.TextMuted))
		})
}

// iconOfOS is the icon of an OS as Tailscale names it.
func iconOfOS(os string) model.Icon {
	switch strings.ToLower(os) {
	case "linux":
		return model.IconLinux
	case "windows":
		return model.IconWindows
	case "macos", "ios":
		return model.IconApple
	case "android":
		return model.IconAndroid
	}
	return model.IconComputer
}
