// Package views draws VoidDrop: one file for each part of the window. Each
// part is a function that takes the app's state and makes its elements.
package views

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/tailnet"
)

var body = s.Of(s.Width(s.Fill), s.Grow(1), s.Padding(16, 20, 20, 20), s.Gap(14))

// Root makes the whole window: the title bar, the row of devices, the drop
// zone, and the dialogs over them.
func Root(st *app.State) func() {
	return func() {
		st.Attach(ui.Current())
		// Whether Tailscale is there, as the window opens.
		ui.Current().Post(st.ReadNet)
		ui.Shortcut(ui.Cmd, ui.KeyV, st.Paste)
		ui.Shortcut(0, ui.KeyEnter, func() {
			if st.Quick.Open.Peek() {
				return // Quick Paste sends with a click on a computer
			}
			if st.SettingsOpen.Peek() || st.Picker.Open.Peek() || st.ViewerOpen.Peek() || st.AskOpen.Peek() {
				return
			}
			st.Send()
		})
		if st.DemoAsk != nil {
			ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyA, st.DemoAsk)
		}
		sentMoment(st, false)
		// System settings take effect as they change.
		ui.Watch(st.Sys.StartAtLogin.Get, func(on, was bool) {
			if on != was {
				st.ApplyStartAtLogin(on)
			}
		})
		ui.Watch(st.Net.Receiving.Get, func(on, was bool) {
			if on != was {
				st.SavePrefs()
			}
			if st.Receiver != nil {
				st.Receiver.SetReceiving(on)
			}
		})
		// Closed without an answer: refused this time.
		ui.Watch(st.AskOpen.Get, func(open, _ bool) {
			if !open {
				st.AskDismissed()
			}
		})
		// The theme and accent chosen, in the desktop's settings.
		ui.Effect(st.ApplyLook)
		ui.Watch(func() string { return string(st.Look.Mode.Get()) + " " + st.Look.Accent.Get() }, func(now, was string) {
			if now != was {
				st.SavePrefs()
			}
		})
		ui.Watch(st.Sys.OpenWindow.Get, func(on, was bool) {
			if on != was {
				st.SavePrefs()
			}
		})
		ui.Watch(st.ClipboardPrefs, func(now, was app.ClipboardPrefs) {
			if now != was {
				st.SavePrefs()
			}
		})
		// Quick Paste's settings: kept, and its shortcut bound anew.
		ui.Watch(st.QuickPastePrefs, func(now, was app.QuickPastePrefs) {
			if now != was {
				st.SavePrefs()
				if st.Quick.Rebind != nil {
					st.Quick.Rebind()
				}
			}
		})
		// What is set for each device is kept, as it changes.
		ui.Watch(func() string { return fmt.Sprint(st.DeviceSettings()) }, func(now, was string) {
			if now != was {
				st.SavePrefs()
			}
		})
		// A device hidden in settings stops being the target.
		ui.Watch(func() bool { return st.Target.Get().Shown.Get() }, func(shown, _ bool) {
			if !shown {
				st.KeepTarget()
			}
		})

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			TitleBar(st)
			ui.Column().Style(body).Children(func() {
				ok := func() bool { return st.TailscaleProblem() == tailnet.Running }
				ui.Show(ok, func() {
					DeviceRow(st)
					DropZone(st)
				})
				ui.Show(func() bool { return !ok() }, func() { TailscaleSetup(st) })
			})
		})

		FolderPicker(st)
		Viewer(st)
		Settings(st)
		Ask(st)
	}
}
