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
	tile = s.Of(s.Grow(1), s.Basis(0), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.Padding(12), s.Radius(12), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	// Offline tiles stay dimmed and ignore clicks/drops, without setting
	// Disabled so their right-click menu still opens for Rename and Refresh.
	tileOff = s.Of(tile, s.Opacity(0.35),
		s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)))
	// The chosen tile is ringed inside its border, so choosing one changes
	// no size.
	tileOn = s.Of(tile, s.BorderColor(theme.Accent), s.Background(theme.Accent.Alpha(0.14)),
		s.Shadow(s.BoxShadow{Spread: 1, Color: theme.Accent, Inset: true}))
)

// DeviceRow shows the devices to send to, in the order settings gives them.
func DeviceRow(st *app.State) {
	renaming := ui.NewSignal[*model.Device](nil)
	ui.Show(func() bool { return len(st.ShownDevices()) == 0 }, func() { noDevices(st) })
	ui.Row().Style(s.Gap(8), s.Align(s.Stretch)).Children(func() {
		ui.For(st.ShownDevices, func(d *model.Device) *model.Device { return d }, func(d *model.Device) {
			deviceTile(st, d, renaming)
		})
	})
}

// deviceTile is one device. Clicking it chooses it; dropping files on it
// chooses it and adds them. Offline devices are grayed out and take
// neither, while right-clicking any tile lets you rename or refresh it.
func deviceTile(st *app.State, d *model.Device, renaming *ui.Signal[*model.Device]) {
	over := ui.NewSignal(false)
	ui.Button("").
		Label(d.Name).
		Style(s.Dynamic(func() s.Attr {
			if !d.Online.Get() {
				if renaming.Get() == d {
					return tile
				}
				return tileOff
			}
			if st.Target.Get() == d || over.Get() {
				return tileOn
			}
			return tile
		})).
		OnClick(func() {
			if !d.Online.Peek() || renaming.Peek() == d {
				return
			}
			st.ChooseDevice(d)
		}).
		OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyEnter && ev.Mods == 0 && renaming.Peek() != d &&
				st.Target.Peek() == d && len(st.Items.Peek()) > 0 {
				st.Send()
				return true
			}
			return false
		}).
		OnFileDragOver(func(v bool) { over.Set(v && d.Online.Peek()) }).
		OnFileDrop(func(files []string) {
			if !d.Online.Peek() {
				return
			}
			st.ChooseDevice(d)
			st.AddPaths(files)
		}).
		ContextMenu(func(m *ui.Menu) {
			m.Item("Rename").OnClick(func() { renaming.Set(d) })
			m.Item("Refresh").OnClick(func() { st.RefreshDevice(d) })
		}).
		Children(func() {
			ui.Icon(func() *ui.SVG { return icons.ForDevice(d.ShownIcon()) }).Style(s.Width(26), s.Height(26))
			ui.Show(func() bool { return renaming.Get() == d }, func() {
				tileNameField(d.PeekName(),
					func(name string) { st.RenameDevice(d, name); renaming.Set(nil) },
					func() { renaming.Set(nil) })
			}, func() {
				ui.Text(func() string {
					if d.Checking.Get() {
						return "Checking…"
					}
					return d.Name()
				}).Style(s.FontSize(13), s.MaxWidth(120), s.SingleLine(true))
			})
			// Another person's device says whose it is.
			if d.Owner != "" && d.Shared {
				ui.Text(d.Owner).Style(s.FontSize(11), s.MarginTop(-4), s.MaxWidth(120), s.SingleLine(true),
					s.TextColor(s.Palette.TextMuted))
			}
			sendRing(st, d)
		})
}

// tileNameField edits a device's name inline on its tile: Enter or leaving
// it keeps what was typed, Escape goes back.
func tileNameField(start string, done func(name string), cancel func()) {
	draft := ui.NewSignal(start)
	finished := false
	commit := func() {
		if !finished {
			finished = true
			done(draft.Peek())
		}
	}
	in := ui.TextInput(draft).OnSubmit(commit).Label("Device name").
		Style(s.Height(24), s.Width(s.Fill), s.MaxWidth(140), s.TextColor(s.Palette.Text), s.Background(s.Palette.Background))
	in.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyEscape {
			finished = true
			cancel()
			return true
		}
		return false
	})
	in.OnFocusLeave(commit)
	in.Focus()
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
	ring := ui.Box().Style(s.Position(s.Absolute), s.Left(-1), s.Top(-1), s.Right(-1), s.Bottom(-1)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			f := fade.Peek()
			if f <= 0.001 {
				return
			}
			drawRing(p, r, st.Progress.Peek(), f)
		})
	ui.Watch(fade.Get, func(_, _ float32) { ring.Repaint() })
	ui.Watch(st.Progress.Get, func(_, _ float32) {
		if fade.Peek() > 0 {
			ring.Repaint()
		}
	})
}
