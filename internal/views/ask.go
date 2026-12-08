package views

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/theme"
)

// A device of another Tailscale account sending for the first time asks
// here: Allow lets it send from now on, Block refuses it from now on.
// Closing the dialog refuses this send only. Both are undone in settings,
// on This computer.

var (
	askPanel = s.Of(s.Width(380), s.MaxWidth(380), s.Gap(16), s.Padding(20), s.Align(s.Center))
	askIcon  = s.Of(s.Width(56), s.Height(56), s.Radius(28), s.Justify(s.Center), s.Align(s.Center),
		s.Background(theme.Accent.Alpha(0.14)), s.TextColor(theme.Accent))
	blockButton = s.Of(s.Grow(1), s.Basis(0), s.TextColor(s.Palette.Danger))
	knownRow    = s.Of(s.Gap(10), s.Align(s.Center), s.Height(44))
)

// Ask is the dialog, open while a device waits for an answer.
func Ask(st *app.State) {
	ui.Dialog(st.AskOpen, func(panel ui.Element) {
		req, ok := st.Asking()
		if !ok {
			return
		}
		p := req.Peer
		name := model.PrettyHost(p.Name)
		panel.Label(name + " wants to send you files").Style(askPanel)
		ui.Row().Style(askIcon).Children(func() {
			ui.Icon(icons.ForDevice(iconOfOS(p.OS))).Style(s.Width(28), s.Height(28))
		})
		ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
			ui.Text(name+" wants to send you files").
				Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextAlign(s.Center))
			ui.Text(p.Login).Style(theme.Muted, s.FontSize(13), s.SingleLine(true))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Button("Block").Style(blockButton).OnClick(func() { st.Answer(false) })
			ui.PrimaryButton("Allow").Style(theme.AccentButton, s.Grow(1), s.Basis(0)).
				OnClick(func() { st.Answer(true) })
		})
	})
}

// otherDevices lists the devices of other accounts you allowed or
// blocked, each with a button that forgets the answer.
func otherDevices(st *app.State) {
	ui.Show(func() bool { return len(st.Others.Get()) > 0 }, func() {
		ui.Text("Other people's devices").Style(section)
		ui.For(st.Others.Get, func(k receiver.Known) string { return k.ID }, func(k receiver.Known) {
			ui.Row().Style(knownRow).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(1)).Children(func() {
					ui.Text(model.PrettyHost(k.Name)).Style(s.FontSize(14), s.SingleLine(true))
					ui.Text(k.Login).Style(theme.Muted, s.SingleLine(true))
				})
				ui.Text(func() string {
					if k.Allowed {
						return "Allowed"
					}
					return "Blocked"
				}()).Style(s.FontSize(13), s.TextColor(func() s.Color {
					if k.Allowed {
						return theme.Accent
					}
					return s.Palette.Danger
				}()))
				ui.Button("").Label("Forget " + k.Name).Tooltip("Forget").Style(theme.GhostIcon).
					OnClick(func() { st.Forget(k.ID) }).
					Children(func() { ui.Icon(icons.Trash).Style(theme.SmallIcon, s.TextColor(s.Palette.TextMuted)) })
			})
		})
	})
}
