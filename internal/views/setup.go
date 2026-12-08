package views

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/tailnet"
	"github.com/xptea/voiddrop/internal/theme"
)

// What VoidDrop shows in place of the devices and the drop zone while
// Tailscale is missing, stopped or signed out, and in the row of devices
// while there are none to show.

var (
	setupBox = s.Of(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10),
		s.PaddingX(40), s.PaddingBottom(30))
	setupIcon = s.Of(s.Width(64), s.Height(64), s.Radius(32), s.Align(s.Center), s.Justify(s.Center),
		s.MarginBottom(6), s.Background(theme.Accent.Alpha(0.14)), s.TextColor(theme.Accent))
	setupTitle  = s.Of(s.FontSize(18), s.FontWeight(s.Bold), s.TextAlign(s.Center))
	setupText   = s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.MaxWidth(380))
	setupButton = s.Of(s.Height(36), s.PaddingX(16), s.Radius(10), s.Gap(8), s.FontSize(14))

	emptyRow = s.Of(s.Width(s.Fill), s.Height(86), s.Gap(12), s.Align(s.Center), s.PaddingX(16),
		s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	emptyIcon = s.Of(s.Width(26), s.Height(26), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
)

// setupFor is what to say for a Tailscale problem.
type setupFor struct {
	icon        *ui.SVG
	title, text string
	code        string // a command that fixes it, on Linux
	get         bool   // offer to get Tailscale
}

func setupOf(p tailnet.State) setupFor {
	switch p {
	case tailnet.NotInstalled:
		return setupFor{icon: icons.Unplugged, title: "Tailscale isn't installed",
			text: "VoidDrop sends straight between your computers over Tailscale. Install it here and on your other computers, and sign in with the same account.",
			get:  true}
	case tailnet.Stopped:
		return setupFor{icon: icons.Unplugged, title: "Tailscale isn't running",
			text: byOS("Run this in a terminal to start it, and VoidDrop will find your devices.",
				"Open the Tailscale app and connect, and VoidDrop will find your devices."),
			code: "sudo tailscale up"}
	}
	return setupFor{icon: icons.User, title: "Sign in to Tailscale",
		text: byOS("Tailscale is installed but not signed in. Run this in a terminal to sign in with the account your other computers use.",
			"Tailscale is installed but not signed in. Open the Tailscale app and sign in with the account your other computers use."),
		code: "sudo tailscale up"}
}

// byOS is what to say on Linux, where Tailscale is started in a terminal,
// or elsewhere, where it has an app.
func byOS(linux, other string) string {
	if runtime.GOOS == "linux" {
		return linux
	}
	return other
}

// TailscaleSetup is what to do while Tailscale can't be used.
func TailscaleSetup(st *app.State) {
	now := func() setupFor { return setupOf(st.TailscaleProblem()) }
	ui.Column().Style(setupBox).Children(func() {
		ui.Box().Style(setupIcon).Children(func() {
			ui.Icon(func() *ui.SVG { return now().icon }).Style(s.Width(30), s.Height(30))
		})
		ui.Text(func() string { return now().title }).Style(setupTitle)
		ui.Text(func() string { return now().text }).Style(setupText)
		if runtime.GOOS == "linux" {
			ui.Show(func() bool { return now().code != "" }, func() {
				ui.Row().Style(codeLine, s.MarginTop(4)).Children(func() {
					ui.Text(func() string { return now().code }).Style(s.FontSize(13), s.PaddingRight(20))
					copyButton("Copy command", func() string { return now().code })
				})
			})
		}
		ui.Row().Style(s.Gap(8), s.MarginTop(8)).Children(func() {
			ui.Show(func() bool { return now().get }, func() {
				ui.PrimaryButton("").Label("Get Tailscale").Style(theme.AccentButton, setupButton).
					OnClick(func() { st.OpenURL(app.TailscaleGet) }).
					Children(func() {
						ui.Text("Get Tailscale")
						ui.Icon(icons.External).Style(s.Width(15), s.Height(15))
					})
			})
			ui.Button(func() string {
				if st.Net.Reading.Get() {
					return "Checking…"
				}
				return "Check again"
			}).Label("Check again").Style(setupButton).
				Disabled(st.Net.Reading.Get).
				OnClick(st.CheckTailscale)
		})
	})
}

// noDevices fills the row of devices while it has none to show: none yet,
// or all hidden in settings.
func noDevices(st *app.State) {
	hidden := func() bool { return len(st.Devices.Get()) > 0 }
	looking := func() bool { return st.Net.Status.Get().State == tailnet.Unknown && !hidden() }
	ui.Row().Style(emptyRow).Children(func() {
		ui.Icon(icons.Devices).Style(emptyIcon)
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(3)).Children(func() {
			ui.Text(func() string {
				switch {
				case hidden():
					return "Your devices are all hidden"
				case looking():
					return "Looking for your devices…"
				}
				return "No other devices yet"
			}).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			ui.Text(func() string {
				switch {
				case hidden():
					return "Show them again in Settings."
				case looking():
					return "They show up from your Tailscale account."
				}
				return "Install VoidDrop on another computer signed in to the same Tailscale account."
			}).Style(theme.Muted, s.FontSize(13))
		})
		ui.Show(hidden, func() {
			ui.Button("Settings").Style(setupButton, s.NoShrink(true)).OnClick(func() {
				st.SettingsPage.Set(0)
				st.SettingsOpen.Set(true)
			})
		})
	})
}
