package system

import (
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"

	"github.com/xptea/voiddrop/internal/app"
)

// The paste waits for the popup to have the keyboard on Linux
// (QuickPasteTry): these are when it tries, after the shortcut, the last
// one forced.
var quickTries = []time.Duration{
	60 * time.Millisecond, 150 * time.Millisecond, 300 * time.Millisecond,
	500 * time.Millisecond, 800 * time.Millisecond, 1200 * time.Millisecond,
}

const quickLastTry = 1800 * time.Millisecond

// UseQuickPaste registers the global shortcut that brings up the Quick
// Paste popup, from any app, with what is on the clipboard pasted in it,
// and registers it again as settings change it. content is the popup's
// view (views.QuickPopup), and w by h the size of its card's window
// where the popup is no bigger (Windows and macOS).
func UseQuickPaste(st *app.State, content mygo.Content, w, h int) {
	q := &st.Quick
	// Wayland lets a window read the clipboard only once it has the
	// keyboard; Windows and macOS let it at any time.
	q.WaitForFocus = runtime.GOOS == "linux"
	q.OpenPopup = func() { openQuickPaste(st, content, w, h) }
	bound := ""
	q.Rebind = func() {
		acc := q.Accelerator()
		if acc == bound {
			return
		}
		if bound != "" {
			mygo.GlobalShortcut.Unregister(bound)
		}
		bound = ""
		q.KeysError.Set("")
		if acc == "" {
			return
		}
		opts := mygo.GlobalShortcutOptions{Description: "Quick Paste: send what is on the clipboard"}
		if err := mygo.GlobalShortcut.RegisterWith(acc, opts, q.OpenPopup); err != nil {
			// Most often another app has these keys: Settings says so.
			log.Print("quick paste: ", err)
			q.KeysError.Set("Another app already uses " + q.Keys.Peek().String() + ". Choose other keys.")
			return
		}
		bound = acc
	}
	q.Rebind()
}

// openQuickPaste brings the popup up, as the shortcut is pressed or the
// tray's menu asks.
func openQuickPaste(st *app.State, content mygo.Content, w, h int) {
	q := &st.Quick
	// A regular send owns the stack until it finishes.
	if st.Phase.Peek() != app.Idle && !q.Open.Peek() {
		return
	}
	q.Ask()
	defer tryPasting(q, st)
	if q.Win != nil && q.Context() != nil {
		// Up already: paste again.
		q.Win.Show()
		q.Win.Focus()
		q.Post(func() {
			if q.TakeAsk() {
				st.StartQuickPaste()
			}
		})
		return
	}
	area := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint()).WorkArea
	opts := mygo.WindowOptions{
		Title:         "VoidDrop",
		Frameless:     true,
		Transparent:   true,
		DisableShadow: true,
		SkipTaskbar:   true,
		AlwaysOnTop:   true,
		Content:       content,
	}
	if runtime.GOOS == "linux" {
		// GNOME lets no app place its windows on Wayland, nor keeps one
		// above the others: a new window goes on the screen the user is
		// on, where maximized it fills that screen, clear but for the card
		// at its bottom. The whole window takes the pointer, so that a
		// click off the card lets it slide away, rather than another
		// window coming over it.
		opts.X, opts.Y, opts.Width, opts.Height = area.X, area.Y, area.Width, area.Height
		opts.Maximized = true
	} else {
		// Windows and macOS place it: a panel just big enough for the
		// card, at the bottom middle of the screen the pointer is on,
		// floating over every app and out of the taskbar and the Dock.
		opts.Panel = true
		opts.DisableResize = true
		opts.X = area.X + (area.Width-w)/2
		opts.Y = area.Y + area.Height - h
		opts.Width, opts.Height = w, h
	}
	q.Win = mygo.NewWindow(opts)
	win := q.Win
	// Another window taking the focus is a click off the card.
	win.OnBlur(func() { q.Post(st.DismissQuickPaste) })
	// Closed some other way, as with Alt+F4: the card slides away.
	win.OnClose(func(e *mygo.CloseEvent) {
		e.PreventDefault()
		q.Post(st.DismissQuickPaste)
	})
	// The paste, as soon as the popup has the keyboard.
	win.OnFocus(func() { q.Post(func() { st.QuickPasteTry(false) }) })
	win.Show()
	win.Focus()
	// Started already, if its view has run: else the view starts it.
	q.Post(func() {
		if q.TakeAsk() {
			st.StartQuickPaste()
		}
	})
}

// tryPasting tries the paste again a few times, in case the desktop is
// slow to give the popup the keyboard, and at last pastes anyway.
func tryPasting(q *app.QuickPaste, st *app.State) {
	for _, d := range quickTries {
		time.AfterFunc(d, func() { q.Post(func() { st.QuickPasteTry(false) }) })
	}
	time.AfterFunc(quickLastTry, func() { q.Post(func() { st.QuickPasteTry(true) }) })
}
