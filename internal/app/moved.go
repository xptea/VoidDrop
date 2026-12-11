package app

import (
	"context"
	"os"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
)

// Moved is how much of a send has gone, and how fast it goes.
type Moved struct {
	Done  *ui.Signal[int64]   // bytes sent
	Total *ui.Signal[int64]   // bytes to send
	Speed *ui.Signal[float64] // bytes a second, smoothed; 0 until known

	samples []sample  // the last two seconds or so, for the speed
	shown   time.Time // when Speed last changed
	start   time.Time // when the send started
}

// sample is how much had gone, when.
type sample struct {
	at   time.Time
	done int64
}

// speedWindow is how far back the speed looks: long enough to be steady,
// short enough to follow a change.
const speedWindow = 1200 * time.Millisecond

func newMoved() Moved {
	return Moved{Done: ui.NewSignal[int64](0), Total: ui.NewSignal[int64](0), Speed: ui.NewSignal[float64](0)}
}

// Left is how many bytes are still to go.
func (m Moved) Left() int64 { return max(m.Total.Get()-m.Done.Get(), 0) }

// startMoving resets it for a send of total bytes.
func (st *State) startMoving(total int64) {
	m := &st.Moved
	m.Done.Set(0)
	m.Total.Set(total)
	m.Speed.Set(0)
	m.start = st.now()
	m.samples = []sample{{m.start, 0}}
	m.shown = time.Time{}
}

// SendMoved reports done of total bytes sent, on the window's thread:
// Progress follows, and the speed, sampled a few times a second.
func (st *State) SendMoved(done, total int64) {
	if st.Phase.Peek() != Sending {
		return
	}
	m := &st.Moved
	m.Done.Set(done)
	m.Total.Set(total)
	st.Progress.Set(float32(float64(done) / float64(max(total, 1))))
	now := st.now()
	m.samples = append(m.samples, sample{now, done})
	for len(m.samples) > 2 && now.Sub(m.samples[1].at) >= speedWindow {
		m.samples = m.samples[1:]
	}
	// A few times a second, once the send has got going: its first
	// moments are slower.
	first := m.samples[0]
	span := now.Sub(first.at)
	if now.Sub(m.start) < 1500*time.Millisecond || span < 500*time.Millisecond || now.Sub(m.shown) < 250*time.Millisecond {
		return
	}
	m.Speed.Set(float64(done-first.done) / span.Seconds())
	m.shown = now
}

// Sending reports whether a send is under way, which Send's button then
// stops.
func (st *State) Sending() bool { return st.Phase.Get() == Sending }

// StopSend stops the send under way: the stack stays.
func (st *State) StopSend() {
	if st.Phase.Peek() != Sending {
		return
	}
	if st.cancelSend != nil {
		st.cancelSend() // sendReal ends it, as the transport returns
		return
	}
	st.SendFailed(st.Target.Peek(), context.Canceled)
}

// demoBytes is how big a demo send is: the files' real sizes where they
// are, or a plausible one.
func demoBytes(its []model.Item) int64 {
	var n int64
	for _, it := range its {
		switch {
		case it.Kind == model.TextItem:
			n += int64(len(it.Text))
		case it.PastedPNG != nil:
			n += int64(len(it.PastedPNG))
		case it.Path != "":
			if info, err := os.Stat(it.Path); err == nil && !info.IsDir() {
				n += info.Size()
				continue
			}
			fallthrough
		default:
			n += 18 << 20
		}
	}
	return n
}

// sendDemo uses a timer on the long-lived window's context. Timers still
// run when that window is hidden and a Quick Paste popup comes and goes.
func (st *State) sendDemo(count int) {
	const ramp = 600 * time.Millisecond
	duration := min(5*time.Second+time.Duration(count)*600*time.Millisecond, 12*time.Second)
	c := st.uiContext()
	start, total := st.Moved.start, st.Moved.Total.Peek()
	var tick func()
	tick = func() {
		if st.Phase.Peek() != Sending || st.Moved.start != start {
			return // stopped or replaced by another send
		}
		elapsed := c.Now().Sub(start)
		if elapsed >= duration {
			st.SendMoved(total, total)
			st.FinishSend()
			return
		}
		// Accelerate briefly, then move at a constant speed.
		work := elapsed - ramp/2
		if elapsed < ramp {
			work = elapsed * elapsed / (2 * ramp)
		}
		f := float64(work) / float64(duration-ramp/2)
		st.SendMoved(int64(f*float64(total)), total)
		st.Progress.Set(float32(f)) // stay smooth even for one byte of text
		c.After(time.Second/30, tick)
	}
	c.After(time.Second/30, tick)
}

// now is the window's clock, which a test moves, or the time.
func (st *State) now() time.Time {
	if c := st.uiContext(); c != nil {
		return c.Now()
	}
	return time.Now()
}
