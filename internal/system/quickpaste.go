package system

import (
	"log"
	"runtime"
	"time"

	"github.com/egoist/mygo"

	"github.com/xptea/voiddrop/internal/app"
)

// The paste waits for the popup to have the keyboard (QuickPasteTry):
// these are when it tries, after the shortcut, the last one forced.
var quickTries = []time.Duration{
	60 * time.Millisecond, 150 * time.Millisecond, 300 * time.Millisecond,
	500 * time.Millisecond, 800 * time.Millisecond, 1200 * time.Millisecond,
}

const quickLastTry = 1800 * time.Millisecond

// UseQuickPaste registers the global shortcut that brings up the Quick
// Paste popup, from any app, with what is on the clipboard pasted in it,
// and registers it again as settings change it. content is the popup's
// view (views.QuickPopup).
func UseQuickPaste(st *app.State, content mygo.Content) {
	q := &st.Quick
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
		if acc == "" {
			return
		}
		opts := mygo.GlobalShortcutOptions{Description: "Quick Paste: send what is on the clipboard"}
		if err := mygo.GlobalShortcut.RegisterWith(acc, opts, func() { openQuickPaste(st, content) }); err != nil {
			log.Print("quick paste: ", err)
			return
		}
		bound = acc
	}
	q.Rebind()
}

// openQuickPaste brings the popup up, as the shortcut is pressed.
func openQuickPaste(st *app.State, content mygo.Content) {
	q := &st.Quick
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
	// A new window each time, over the screen the pointer is on, as clear
	// as glass but for the card at its bottom. GNOME lets no app place its
	// windows on Wayland: it puts a new one on the screen the user is on,
	// where maximized it fills that screen. The whole window takes the
	// pointer, so that a click off the card lets it slide away, rather than
	// another window coming over it.
	area := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint()).WorkArea
	linux := runtime.GOOS == "linux"
	q.Win = mygo.NewWindow(mygo.WindowOptions{
		Title:  "Quick Paste",
		X:      area.X,
		Y:      area.Y,
		Width:  area.Width,
		Height: area.Height,
		// Elsewhere a panel floats over every app, full-screen ones too,
		// and leaves the app in front active. On Linux it would not
		// maximize, and is a window as others on GNOME anyway.
		Panel:         !linux,
		Maximized:     linux,
		Frameless:     true,
		Transparent:   true,
		DisableShadow: true,
		SkipTaskbar:   true,
		AlwaysOnTop:   true,
		Content:       content,
	})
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
