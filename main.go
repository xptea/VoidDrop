// VoidDrop sends files, pictures and text to your own computers over
// Tailscale.
//
// The code is in internal/:
//
//	model     devices, the things to send, and folders: plain data
//	icons     the app's SVG icons
//	theme     colors and styles the views share
//	app       the state, in signals, and the actions that change it
//	tailnet   Tailscale's status, and who an address of the tailnet is
//	receiver  takes sends over Tailscale, letting in only trusted devices
//	clipstage files received "clipboard only", staged to paste as cut
//	system    the computer: prefs, start at login, tray, clipboard
//	views     the window's parts, one file each (views/fx: the shaders)
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/system"
	"github.com/xptea/voiddrop/internal/tailnet"
	"github.com/xptea/voiddrop/internal/views"
)

func main() {
	system.FixDevIcon()
	st := app.New()
	sys := system.New()
	st.Platform = sys
	prefs, first := sys.LoadPrefs()
	st.Sys.OpenWindow.Set(prefs.OpenWindowAtLogin)
	st.Net.Receiving.Set(!prefs.PauseReceiving)
	st.UseLook(prefs.Theme, prefs.Accent)
	st.ReadTailnet = tailnet.Read
	demo := system.DemoMode()
	if demo {
		// Sample devices and folders, for showing VoidDrop off.
		system.SetUpDemo(st, sys)
		st.Net.Receiving.Set(true)
	} else {
		// Updates, from the GitHub releases mygo.json names.
		system.UseUpdates(st)
		// My devices on Tailscale, as I left them, until it is read again.
		st.Transport = system.Remote{}
		st.UseDeviceSettings(prefs.Devices, prefs.Removed)
	}
	// GTK rings a widget files are dragged over in green, at the window's
	// corners: VoidDrop shows drops itself.
	if err := mygo.Theme.SetGTKCSS(`*:drop(active) { box-shadow: none; outline: none; border-color: transparent; }`); err != nil {
		log.Print(err)
	}
	// With a tray, closing the window only hides it (below), and VoidDrop
	// waits there for drops. Without one, nothing would be left to open
	// it again: closing quits.
	mygo.App.OnWindowAllClosed(func() {
		if !st.HasTray {
			mygo.App.Quit()
		}
	})
	// With a tray, closing the window hides it there; quitting quits.
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	mygo.App.OnQuitCanceled(func() { quitting = false })
	mygo.App.WhenReady(func() {
		if first && !demo {
			sys.FirstLaunch()
			sys.SavePrefs(prefs)
		}
		st.Sys.StartAtLogin.Set(st.Platform.OpenAtLogin())
		st.HasTray = system.AddTray(st)
		if !demo {
			// Takes sends from my devices, and from other people's I
			// allow, on the Tailscale address only.
			system.StartReceiver(st, system.StartClipStage(), prefs.OtherDevices)
			system.StartPeers(st)
		}
		st.Win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "VoidDrop",
			Width:     640,
			Height:    620,
			MinWidth:  520,
			MinHeight: 560,
			// VoidDrop draws its title bar under the system's own window
			// controls, and rounds the corners.
			TitleBarStyle:        mygo.TitleBarHidden,
			TitleBarHeight:       44,
			TrafficLightPosition: &mygo.Point{X: 16, Y: 15},
			Transparent:          true,
			CornerRadius:         14,
			// Opens where the user left it last time.
			StateKey: map[bool]string{false: "main", true: "demo"}[demo],
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(views.Root(st)),
			// Started at login, it waits in the tray unless asked to show.
			Hidden: st.HasTray && mygo.App.WasOpenedAtLogin() && !prefs.OpenWindowAtLogin,
		})
		st.Win.OnClose(func(e *mygo.CloseEvent) {
			if st.HasTray && !quitting {
				e.PreventDefault()
				st.Win.Hide()
			}
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
