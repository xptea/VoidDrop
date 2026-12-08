package views

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/theme"
)

var (
	tile = s.Of(s.Grow(1), s.Basis(0), s.Direction(s.Vertical), s.Align(s.Center), s.Gap(6),
		s.Padding(12), s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Disabled(s.Opacity(0.35)))
	// The chosen tile is ringed inside its border, so choosing one changes
	// no size.
	tileOn = s.Of(tile, s.BorderColor(theme.Accent), s.Background(theme.Accent.Alpha(0.14)),
		s.Shadow(s.BoxShadow{Spread: 1, Color: theme.Accent, Inset: true}))
)

// DeviceRow shows the devices to send to, in the order settings gives them.
func DeviceRow(st *app.State) {
	ui.Show(func() bool { return len(st.ShownDevices()) == 0 }, func() { noDevices(st) })
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.For(st.ShownDevices, func(d *model.Device) *model.Device { return d }, func(d *model.Device) {
			deviceTile(st, d)
		})
	})
}

// deviceTile is one device. Clicking it chooses it; dropping files on it
// chooses it and adds them. Offline devices are grayed out and take
// neither.
func deviceTile(st *app.State, d *model.Device) {
	over := ui.NewSignal(false)
	ui.Button("").
		Label(d.Name).
		Style(s.Dynamic(func() s.Attr {
			if st.Target.Get() == d || over.Get() {
				return tileOn
			}
			return tile
		})).
		Disabled(func() bool { return !d.Online.Get() }).
		OnClick(func() { st.ChooseDevice(d) }).
		OnFileDragOver(over.Set).
		OnFileDrop(func(files []string) {
			st.ChooseDevice(d)
			st.AddPaths(files)
		}).
		Children(func() {
			ui.Icon(func() *ui.SVG { return icons.ForDevice(d.ShownIcon()) }).Style(s.Width(26), s.Height(26))
			ui.Text(d.Name).Style(s.FontSize(13), s.MaxWidth(120), s.SingleLine(true))
			sendRing(st, d)
		})
}

// sendRing runs around the tile of the device being sent to, as far as
// the send has got, and fades once it is done (fx/ring.kage).
func sendRing(st *app.State, d *model.Device) {
	fade := ui.AnimateTo(func() float32 {
		if st.Target.Get() == d && st.Phase.Get() == app.Sending {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.EaseOut})
	ui.Box().Style(s.Position(s.Absolute), s.Left(-1), s.Top(-1), s.Right(-1), s.Bottom(-1)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			f := fade.Get()
			if f <= 0.001 {
				return
			}
			p.AnimationFrame()
			drawRing(p, r, st.Progress.Peek(), f)
		})
}
