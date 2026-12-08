package views

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/theme"
)

// The Appearance page: light, dark or as the computer is, and the accent
// color, which buttons, switches and the send animations take.

var (
	themeChoice = s.Of(s.Grow(1), s.Basis(0), s.Direction(s.Vertical), s.Align(s.Center), s.Gap(6),
		s.Height(78), s.Radius(10), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)), s.FontSize(13))
	themeChosen = s.Of(themeChoice, s.BorderColor(theme.Accent), s.Background(theme.Accent.Alpha(0.12)),
		s.Shadow(s.BoxShadow{Spread: 1, Color: theme.Accent, Inset: true}))
	swatch = s.Of(s.Width(34), s.Height(34), s.Radius(17), s.Padding(0), s.BorderWidth(0),
		s.Justify(s.Center), s.Align(s.Center), s.TextColor(s.RGB(255, 255, 255)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
		s.Hover(s.Scale(1.1)))
)

func appearancePage(st *app.State) {
	look := st.Look
	ui.Text("Theme").Style(section)
	ui.Row().Style(s.Gap(8)).Children(func() {
		for _, c := range []struct {
			mode app.ThemeMode
			name string
			svg  *ui.SVG
		}{
			{app.ThemeSystem, "System", icons.Monitor},
			{app.ThemeLight, "Light", icons.Sun},
			{app.ThemeDark, "Dark", icons.Moon},
		} {
			ui.Button("").Label(c.name + " theme").
				Style(s.Dynamic(func() s.Attr {
					if look.Mode.Get() == c.mode {
						return themeChosen
					}
					return themeChoice
				})).
				OnClick(func() { look.Mode.Set(c.mode) }).
				Children(func() {
					ui.Icon(c.svg).Style(s.Width(22), s.Height(22))
					ui.Text(c.name)
				})
		}
	})

	ui.Text("Accent color").Style(section, s.MarginTop(10))
	ui.Row().Style(s.Gap(14), s.Align(s.Center), s.Height(48), s.PaddingX(4)).Children(func() {
		for _, a := range app.Accents {
			chosen := func() bool { return look.Accent.Get() == a.ID }
			ui.Button("").Label(a.Name+" accent").Tooltip(a.Name).
				Style(swatch, s.Background(a.Color), s.Hover(s.Background(a.Color)), s.Pressed(s.Background(a.Color)), s.Dynamic(func() s.Attr {
					if chosen() {
						// Ringed in its own color, apart from it.
						return s.Shadow(
							s.BoxShadow{Spread: 3, Color: s.Palette.Background},
							s.BoxShadow{Spread: 5, Color: a.Color})
					}
					return s.Attr{}
				})).
				OnClick(func() { look.Accent.Set(a.ID) }).
				Children(func() {
					ui.Show(chosen, func() {
						ui.Icon(icons.Check).Style(s.Width(18), s.Height(18), fadeIn)
					})
				})
		}
	})
}
