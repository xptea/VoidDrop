package views

import (
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
)

// How long the demo send and the Sent moment last.
const (
	sendBase    = 5 * time.Second
	sendPerItem = 600 * time.Millisecond
	sendMax     = 12 * time.Second
	sendRampUp  = 600 * time.Millisecond // as a real send gets going
	sentShows   = 2200 * time.Millisecond
)

// demoTransfer plays a send without a transport, as in tests: progress
// runs from 0 to 1, slower for more items, and then the send is done. A
// real send sets st.Progress itself. Either way, the Sent moment ends
// here.
func demoTransfer(st *app.State) {
	prog := ui.NewAnimated(0, ui.Smooth)
	shown := ui.NewAnimated(0, ui.Smooth)
	ui.Watch(st.Phase.Get, func(ph, _ app.Phase) {
		switch ph {
		case app.Sending:
			if !st.Demo() {
				return // the transport sets the progress
			}
			d := min(sendBase+time.Duration(len(st.Items.Peek()))*sendPerItem, sendMax)
			prog.Jump(0)
			// At an even speed once going, so the time left counts down
			// as a real send's does.
			ramp := float32(sendRampUp) / float32(d) / 2
			prog.Play([]ui.Keyframe{{Value: 0}, {At: sendRampUp, Value: ramp, Ease: ui.EaseIn}, {At: d, Value: 1, Ease: ui.Linear}})
		case app.Sent:
			shown.Jump(0)
			shown.Play([]ui.Keyframe{{Value: 0}, {At: sentShows, Value: 1}})
		}
	})
	ui.Watch(prog.Get, func(v, _ float32) {
		if st.Phase.Peek() != app.Sending || !st.Demo() {
			return
		}
		st.DemoMoved(v)
		if v >= 1 {
			st.FinishSend()
		}
	})
	ui.Watch(shown.Get, func(v, _ float32) {
		if v >= 1 {
			st.SentShown()
		}
	})
}
