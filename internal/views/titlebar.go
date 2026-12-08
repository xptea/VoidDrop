package views

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
)

// The window keeps the system's own window controls over a title bar
// VoidDrop draws: the traffic lights on the left on macOS, the desktop's
// buttons on Linux, on whichever side it puts them, and Windows' at the
// right. Settings goes on the other side, and the title in the middle.

const titleBarH = 44

var (
	titleBar = s.Of(s.Width(s.Fill), s.Align(s.Center), s.PaddingX(10),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	titleText = s.Of(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.Grow(1), s.TextAlign(s.Center))

	settingsButton = s.Of(s.Width(30), s.Height(30), s.Padding(0), s.Radius(8), s.BorderWidth(0),
		s.Align(s.Center), s.Justify(s.Center), s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.Text.Alpha(0.10))),
		s.Pressed(s.Background(s.Palette.Text.Alpha(0.18))))
)

// TitleBar draws the bar. Dragging it moves the window, and a double click
// maximizes it, as a system title bar does.
func TitleBar(st *app.State) {
	bar := ui.Current().TitleBar()
	// The controls are on the left (macOS, or a desktop set so).
	controlsLeft := func() bool { b := bar.Get(); return b.Left > b.Right }
	// Both sides are as wide, so the title sits in the very middle: as
	// wide as the controls, less the bar's own padding.
	side := s.Dynamic(func() s.Attr {
		b := bar.Get()
		return s.Of(s.Width(max(b.Left-10, b.Right-10, 40)), s.Align(s.Center), s.NoShrink(true))
	})
	settings := func() {
		ui.Button("").Label("Settings").Style(settingsButton).
			OnClick(func() { st.SettingsOpen.Set(true) }).
			Children(func() { ui.Icon(icons.Settings).Style(s.Width(18), s.Height(18)) })
	}
	// As tall as the bar macOS centers the traffic lights in, which
	// depends on the size of its buttons, so they sit in its middle.
	height := s.Dynamic(func() s.Attr {
		if h := bar.Get().Height; h > 0 {
			return s.Height(h)
		}
		return s.Height(titleBarH)
	})
	ui.Row().DragWindow().Style(titleBar, height).Children(func() {
		ui.Row().Style(side).Children(func() {
			ui.Show(func() bool { return !controlsLeft() }, settings)
		})
		ui.Text("VoidDrop").Style(titleText)
		ui.Row().Style(side, s.Justify(s.End)).Children(func() {
			ui.Show(controlsLeft, settings)
		})
	})
}
