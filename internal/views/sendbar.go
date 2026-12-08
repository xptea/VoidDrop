package views

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/theme"
)

var (
	sendButton   = s.Of(theme.AccentButton, s.MinWidth(150), s.Height(38), s.Radius(10), s.FontSize(14))
	folderButton = s.Of(s.Width(38), s.Height(38), s.Padding(0), s.Radius(10))
	// fadeIn brings the lines under Send in and out, not at once.
	fadeIn = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(-4)))
	tinyButton = s.Of(s.Padding(2), s.Width(20), s.Height(20), s.Radius(6))
	// stopButton is Send under the pointer while it sends: a click stops it.
	stopButton = s.Of(s.Background(s.Palette.Danger), s.TextColor(s.RGB(255, 255, 255)),
		s.Hover(s.Background(s.Palette.Danger)), s.Pressed(s.Background(s.Palette.Danger.Alpha(0.85))))
	// moving is the line saying how a send goes: out of the flow, across
	// the row, so it neither moves what is there nor is moved as it goes.
	moving = s.Of(theme.Muted, s.SingleLine(true), s.FontFeatures("tnum"),
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.TextAlign(s.Center),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true}), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
	// appear brings a line in, and takes it out at once, so it never
	// overlaps what replaces it.
	appear = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Y(-4)))
)

// SendBar is the bottom of the drop zone: Send in the middle with a folder
// button beside it, and under them where the files will land.
func SendBar(st *app.State) {
	// Under the pointer while sending, Send stops it.
	over := ui.NewSignal(false)
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			// As wide as the folder button, so Send sits in the very middle.
			ui.Box().Style(s.Width(38))
			stopping := func() bool { return st.Sending() && over.Get() }
			text := func() string {
				d := st.Target.Get()
				switch st.Phase.Get() {
				case app.Sending:
					if over.Get() {
						return "Cancel"
					}
					return "Sending…"
				case app.Sent:
					return "Sent"
				}
				if d.Name() == "" {
					return "Send"
				}
				return "Send to " + d.Name()
			}
			ui.PrimaryButton("").Style(sendButton, s.Dynamic(func() s.Attr {
				if stopping() {
					return stopButton
				}
				return s.Of()
			})).
				Label(func() string {
					if st.Sending() {
						return "Cancel sending"
					}
					return text()
				}).
				Disabled(func() bool {
					if st.Sending() {
						return false // a click stops it
					}
					return len(st.Items.Get()) == 0 || st.Phase.Get() != app.Idle || !st.Target.Get().Online.Get()
				}).
				OnHover(over.Set).
				Children(func() { ui.Text(text).Style(s.SingleLine(true)) }).
				OnClick(func() {
					if st.Phase.Peek() == app.Sending {
						st.StopSend()
						return
					}
					st.Send()
				})
			ui.Button("").Label("Choose folder").Tooltip("Choose a folder").Style(folderButton).
				Disabled(func() bool {
					return !st.Target.Get().CanBrowse() || st.Phase.Get() != app.Idle || st.ToClipboard()
				}).
				OnClick(st.OpenPicker).
				Children(func() { ui.Icon(icons.Folder).Style(s.Width(18), s.Height(18)) })
		})
		// Images and text can skip the disk.
		ui.Row().Style(s.Height(22), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return st.ClipOnlyAllowed() && st.Phase.Get() == app.Idle }, func() {
				ui.Checkbox(st.ClipOnly, "Clipboard only").Style(s.FontSize(13), appear)
			})
		})
		ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Height(22)).Children(func() {
			ui.Show(func() bool { return st.LandsIn() != "" }, func() {
				ui.Text(st.LandsIn).Style(theme.Muted, s.SingleLine(true), s.MaxWidth(420), fadeIn)
			})
			ui.Show(func() bool { return st.ToFolder() && !st.ToClipboard() }, func() {
				ui.Button("").Label(func() string { return "Back to " + st.Target.Get().SaveName() }).Style(tinyButton).
					OnClick(st.UseDownloads).
					Children(func() { ui.Icon(icons.X).Style(s.Width(11), s.Height(11)) })
			})
		})
	})
}

// sendTimeLeft is the line saying about how long a send has to go, and,
// under the pointer, how fast it goes and how much is left.
func sendTimeLeft(st *app.State) {
	over := ui.NewSignal(false)
	ui.Text(func() string {
		if over.Get() {
			return movedLine(st.Moved)
		}
		return timeLeft(st.Moved)
	}).Style(moving).OnHover(over.Set)
}

// timeLeft says about how long a send has to go.
func timeLeft(m app.Moved) string {
	left, v := m.Left(), m.Speed.Get()
	switch {
	case left == 0:
		return "Finishing…"
	case v <= 0:
		return "Starting…"
	}
	return "About " + aboutTime(int(float64(left)/v+0.5)) + " left"
}

// movedLine says how a send goes in full: its speed and what is left.
func movedLine(m app.Moved) string {
	line := fmt.Sprintf("%s of %s left", model.HumanSize(m.Left()), model.HumanSize(m.Total.Get()))
	if v := m.Speed.Get(); v > 0 {
		line = model.HumanSize(int64(v)) + "/s · " + line
	}
	return line
}

// aboutTime says a few seconds as people read them: "8 s", "2 min".
func aboutTime(secs int) string {
	switch {
	case secs <= 1:
		return "a second"
	case secs < 60:
		return fmt.Sprintf("%d s", secs)
	case secs < 3600:
		return fmt.Sprintf("%d min", (secs+30)/60)
	}
	return fmt.Sprintf("%d h %d min", secs/3600, secs%3600/60)
}
