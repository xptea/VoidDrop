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

// How Quick Paste's card moves: it springs up from the bottom edge of
// its window and drops back down past it.
var (
	quickSlide   = ui.Animation{Spring: ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.16}}
	quickSentFor = 1400 * time.Millisecond

	quickCard = s.Of(s.Width(quickW), s.Padding(10, 16, 8, 16), s.Gap(12), s.Radius(22),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(
			s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.14)},
			s.BoxShadow{Y: 12, Blur: 28, Color: s.RGBA(0, 0, 0, 0.22)},
		))
	quickTitle = s.Of(s.FontSize(14), s.FontWeight(s.Bold), s.NoShrink(true))
	quickSide  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	quickNote  = s.Of(theme.Muted, s.Width(s.Fill), s.TextAlign(s.Center), s.MarginTop(-8),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	// A computer to click, a box that looks and acts as the main window's:
	// none chosen, and a click sends. With nothing to send it dims, as an
	// offline one does there.
	quickTile    = s.Of(tile, s.Padding(10), s.Disabled(s.Opacity(0.35)))
	quickTileOff = s.Of(tileOff, s.Padding(10))
)

// The card, and the part of the popup's window it slides through.
const (
	quickW      = 560
	QuickPopupW = quickW + 2*quickMargin
	QuickPopupH = 470
	quickMargin = 24
	quickTravel = QuickPopupH // how far the card drops to leave
)

// QuickPopup is the Quick Paste popup: a clear window over the screen the
// user is on, with a card that rises from its bottom edge. The card holds
// the online computers and what was on the clipboard, pasted as the popup
// gets the keyboard. Clicking a computer sends it there;
// clicking off the card, Escape, or another window taking the focus
// slides the card away, and the popup goes.
func QuickPopup(st *app.State) func() {
	return func() {
		q := &st.Quick
		c := ui.Current()
		q.Attach(c)
		ui.OnCleanup(func() { q.Detach(c) })
		// Clear, but for the card: the theme fills a window's root.
		c.Root().Style(s.Background(s.Transparent))
		if q.TakeAsk() {
			c.Post(st.StartQuickPaste)
		}
		ui.Shortcut(0, ui.KeyEscape, st.DismissQuickPaste)
		ui.Shortcut(ui.Cmd, ui.KeyV, func() {
			if q.Open.Peek() && st.Phase.Peek() == app.Idle {
				st.PasteFrom(c)
			}
		})
		slide := ui.AnimateTo(func() float32 {
			if q.Shown.Get() {
				return 1
			}
			return 0
		}, quickSlide)
		// Off the window's edge: the popup goes.
		ui.Watch(slide.Get, func(v, _ float32) {
			if v <= 0.002 && !q.Shown.Peek() && q.Open.Peek() {
				st.QuickPasteGone()
			}
		})
		quickSentMoment(st)

		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// Around the card: a click there is a click off it.
			ui.Box().Label("Off the card").
				Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).
				OnClick(st.DismissQuickPaste)
			ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(quickMargin), s.Align(s.Center)).
				Children(func() {
					ui.Column().Style(quickCard, s.Dynamic(func() s.Attr {
						v := slide.Get()
						return s.Of(s.Y((1-v)*quickTravel), s.Opacity(clamp01(v*2)))
					})).Children(func() { quickCardBody(st) })
				})
		})
	}
}

// quickCardBody is what the card holds: its title, with a button that
// closes it at the right, the computers, and the stack.
func quickCardBody(st *app.State) {
	// Both sides as wide, so VoidDrop sits in the very middle.
	side := s.Of(s.Grow(1), s.Basis(0), s.Direction(s.Horizontal), s.Align(s.Center))
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Height(28)).Children(func() {
		ui.Row().Style(side).Children(func() {
			ui.Text("Quick Paste").Style(quickSide)
		})
		ui.Text("VoidDrop").Style(quickTitle)
		ui.Row().Style(side, s.Justify(s.End)).Children(func() {
			ui.Button("").Label("Close Quick Paste").Tooltip("Close (Esc)").Style(theme.GhostIcon).
				OnClick(st.DismissQuickPaste).
				Children(func() { ui.Icon(icons.X).Style(theme.SmallIcon) })
		})
	})
	note := func() string {
		if len(st.QuickDevices()) == 0 {
			return "No computer is online"
		}
		return ""
	}
	ui.Show(func() bool { return note() != "" }, func() { ui.Text(note).Style(quickNote) })
	ui.Row().Style(s.Gap(8), s.Align(s.Stretch)).Children(func() {
		ui.For(st.QuickDevices, func(d *model.Device) *model.Device { return d }, func(d *model.Device) {
			quickTileFor(st, d)
		})
	})
	over := ui.NewSignal(false)
	ui.Column().Style(s.Align(s.Center)).
		OnFileDragOver(over.Set).
		OnFileDrop(st.AddPaths).
		Children(func() { Album(st, over) })
}

// quickTileFor is one online computer: a click sends what was pasted to
// it, at once.
func quickTileFor(st *app.State, d *model.Device) {
	ui.Button("").
		Label(func() string { return "Send to " + d.Name() }).
		Style(s.Dynamic(func() s.Attr {
			switch {
			case st.Phase.Get() != app.Idle && st.Target.Get() == d:
				return s.Of(tileOn, s.Padding(10)) // ringed as it is sent to
			case st.Phase.Get() != app.Idle:
				return quickTileOff
			}
			return quickTile
		})).
		Disabled(func() bool { return st.Phase.Get() == app.Idle && len(st.Items.Get()) == 0 }).
		OnClick(func() { st.QuickSend(d) }).
		Children(func() {
			ui.Icon(func() *ui.SVG { return icons.ForDevice(d.ShownIcon()) }).Style(s.Width(24), s.Height(24))
			ui.Text(d.Name).Style(s.FontSize(13), s.MaxWidth(120), s.SingleLine(true))
			if d.Owner != "" && d.Shared {
				ui.Text(d.Owner).Style(s.FontSize(11), s.MarginTop(-4), s.MaxWidth(120), s.SingleLine(true),
					s.TextColor(s.Palette.TextMuted))
			}
			sendRing(st, d)
		})
}

// quickSentMoment ends the Sent moment in the popup, sooner than the
// window does: the main window may be hidden, and then draws no frames
// to end it.
func quickSentMoment(st *app.State) {
	shown := ui.NewAnimated(0, ui.Smooth)
	ui.Watch(st.Phase.Get, func(ph, _ app.Phase) {
		if ph == app.Sent && st.Quick.Open.Peek() {
			shown.Jump(0)
			shown.Play([]ui.Keyframe{{Value: 0}, {At: quickSentFor, Value: 1}})
		}
	})
	ui.Watch(shown.Get, func(v, _ float32) {
		if v >= 1 && st.Phase.Peek() == app.Sent {
			st.SentShown()
		}
	})
}

func clamp01(v float32) float32 { return min(max(v, 0), 1) }
