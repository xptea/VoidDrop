package app

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// Trusts is who may send to this computer. Devices of my own Tailscale
// account may; a device of another account asks once, in the window,
// and the answer is kept, until forgotten in settings.
type Trusts struct {
	// Trust is the receiver's; nil in tests that don't receive.
	Trust *receiver.Trust
	// Receiver takes sends while Receiving says; nil until it runs.
	Receiver interface{ SetReceiving(bool) }

	Others *ui.Signal[[]receiver.Known] // the devices answered for
	Asks   *ui.Signal[[]*AskRequest]    // waiting for an answer, first shown
	// AskOpen is the dialog showing Asks' first.
	AskOpen *ui.Signal[bool]

	ctx atomic.Pointer[ui.Context] // the window's, for the receiver's goroutines
}

// AskRequest is a device of another account waiting to send.
type AskRequest struct {
	Peer   tailnet.Peer
	answer chan bool
}

func newTrusts() Trusts {
	return Trusts{
		Others:  ui.NewSignalFunc[[]receiver.Known](nil, slices.Equal[[]receiver.Known]),
		Asks:    ui.NewSignalFunc[[]*AskRequest](nil, slices.Equal[[]*AskRequest]),
		AskOpen: ui.NewSignal(false),
	}
}

// ErrNotAnswered is the answer to an ask the dialog was closed on.
var ErrNotAnswered = errors.New("app: closed without an answer")

// ErrNoWindow is the answer to an ask before the window is up.
var ErrNoWindow = errors.New("app: no window to ask in")

// UseTrust has st follow t, with the devices kept: t's changes, from the
// receiver's goroutines, reach Others and the prefs on the window's
// thread.
func (st *State) UseTrust(t *receiver.Trust) {
	st.Trust = t
	st.Others.Set(t.List())
	t.OnChange = func(list []receiver.Known) {
		st.post(func() {
			st.Others.Set(list)
			st.SavePrefs()
		})
	}
}

// Attach gives st the window's context; Root calls it.
func (st *State) Attach(c *ui.Context) { st.ctx.Store(c) }

// Post runs fn on the window's thread, and reports whether there is a
// window to run it.
func (st *State) Post(fn func()) bool { return st.post(fn) }

func (st *State) post(fn func()) bool {
	c := st.ctx.Load()
	if c == nil {
		return false
	}
	c.Post(fn)
	return true
}

// AskToReceive asks you, in the window, whether p may send to this
// computer, and waits for your answer or ctx. The receiver calls it from
// its goroutines.
func (st *State) AskToReceive(ctx context.Context, p tailnet.Peer) (bool, error) {
	req := &AskRequest{Peer: p, answer: make(chan bool, 1)}
	if !st.post(func() {
		st.Asks.Set(append(slices.Clone(st.Asks.Peek()), req))
		st.AskOpen.Set(true)
		if st.Win != nil {
			st.Win.Show()
			st.Win.Focus()
		}
	}) {
		return false, ErrNoWindow
	}
	select {
	case allow, answered := <-req.answer:
		if !answered {
			return false, ErrNotAnswered
		}
		return allow, nil
	case <-ctx.Done():
		st.post(func() { st.dropAsk(req) })
		return false, ctx.Err()
	}
}

// Asking is the request the dialog shows, if any.
func (st *State) Asking() (*AskRequest, bool) {
	asks := st.Asks.Get()
	if len(asks) == 0 {
		return nil, false
	}
	return asks[0], true
}

// Answer answers the request shown: allow, or block. Either is kept.
func (st *State) Answer(allow bool) {
	req, ok := st.Asking()
	if !ok {
		return
	}
	req.answer <- allow
	st.dropAsk(req)
}

// AskDismissed is the dialog closed without an answer: the send is
// refused, and the device asks again next time.
func (st *State) AskDismissed() {
	for len(st.Asks.Peek()) > 0 {
		req := st.Asks.Peek()[0]
		st.dropAsk(req)
		close(req.answer)
	}
}

func (st *State) dropAsk(req *AskRequest) {
	asks := slices.DeleteFunc(slices.Clone(st.Asks.Peek()), func(r *AskRequest) bool { return r == req })
	st.Asks.Set(asks)
	st.AskOpen.Set(len(asks) > 0)
}

// Forget drops the answer for a device of another account: its next send
// asks again.
func (st *State) Forget(id string) {
	if st.Trust != nil {
		st.Trust.Forget(id)
	}
	// Without a receiver, as in tests, the list changes here.
	st.Others.Set(slices.DeleteFunc(slices.Clone(st.Others.Peek()), func(k receiver.Known) bool { return k.ID == id }))
}

// uiContext is the window's context, for goroutines to post to.
func (st *State) uiContext() *ui.Context {
	if c := st.ctx.Load(); c != nil {
		return c
	}
	return ui.Current()
}
