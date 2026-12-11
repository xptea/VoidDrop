package views

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
)

// sentMoment shows the confirmation in the window that sent the items.
// Quick Paste closes sooner than the main window resets its drop zone.
func sentMoment(st *app.State, quick bool) {
	c := ui.Current()
	ui.Watch(st.Phase.Get, func(ph, _ app.Phase) {
		if ph != app.Sent || st.Quick.Open.Peek() != quick {
			return
		}
		duration := 2200 * time.Millisecond
		if quick {
			duration = 1400 * time.Millisecond
		}
		ui.OnCleanup(c.After(duration, st.SentShown))
	})
}
