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
	"os"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/system"
	"github.com/xptea/voiddrop/internal/tailnet"
	"github.com/xptea/voiddrop/internal/views"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == system.HoldClipboardArg {
		system.HoldClipboard()
		return
	}
	// One VoidDrop at a time: opening it again shows the window of the one
	// that runs, and the new one quits. The demo runs alongside.
	if !system.DemoMode() && !mygo.App.RequestSingleInstanceLock() {
		return
	}
	system.FixDevIcon()
	st := app.New()
	sys := system.New()
	st.Platform = sys
	prefs, first := sys.LoadPrefs()
	st.Sys.OpenWindow.Set(prefs.OpenWindowAtLogin)
	st.Net.Receiving.Set(!prefs.PauseReceiving)
	st.UseLook(prefs.Theme, prefs.Accent)
	st.UseClipboard(prefs.Clipboard)
	st.UseQuickPastePrefs(prefs.QuickPaste)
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
		st.UseTarget(prefs.LastTarget)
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
	showWindow := func() {
		mygo.RunOnMain(func() {
			if st.Win != nil {
				st.Win.Show()
				st.Win.Focus()
			}
		})
	}
	mygo.App.OnSecondInstance(func([]string, string) { showWindow() })
	// macOS opens no second copy: opening VoidDrop again, from Finder or
	// Spotlight, while its window waits in the menu bar, comes here.
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			showWindow()
		}
	})
	mygo.App.WhenReady(func() {
		if first && !demo {
			sys.FirstLaunch()
			st.SavePrefs()
		}
		st.Sys.StartAtLogin.Set(st.Platform.OpenAtLogin())
		st.HasTray = system.AddTray(st)
		if !demo {
			// Takes sends from my devices, and from other people's I
			// allow, on the Tailscale address only.
			system.StartReceiver(st, system.StartClipStage(), prefs.OtherDevices)
			system.StartPeers(st)
		}
		hidden := st.HasTray && mygo.App.WasOpenedAtLogin() && !prefs.OpenWindowAtLogin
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
			Hidden: hidden,
		})
		// Super+Shift+Z, from any app: Quick Paste.
		system.UseQuickPaste(st, ui.View(views.QuickPopup(st)), views.QuickPopupW, views.QuickPopupH)
		st.Win.OnClose(func(e *mygo.CloseEvent) {
			if st.HasTray && !quitting {
				e.PreventDefault()
				st.Win.Hide()
			}
		})
		if runtime.GOOS == "darwin" {
			// Keep VoidDrop out of the Dock while its window is closed in the
			// menu bar tray, and restore the Dock icon when the window opens.
			if hidden {
				mygo.App.Dock.Hide()
			}
			st.Win.OnHide(func() {
				if st.HasTray {
					mygo.App.Dock.Hide()
				}
			})
			st.Win.OnShow(func() {
				mygo.App.Dock.Show()
				st.Win.Focus()
			})
			// AppKit puts the traffic lights back where it wants them when
			// the window shows, gains or loses focus, or comes back from
			// the Dock, and MyGo moves them only on a resize, a new title or
			// a new appearance: they sat off center until the next of
			// those. Setting the title once AppKit is done moves them back.
			place := func() { go mygo.RunOnMain(func() { st.Win.SetTitle("VoidDrop") }) }
			st.Win.OnShow(place)
			st.Win.OnFocus(place)
			st.Win.OnBlur(place)
			st.Win.OnRestore(place)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
