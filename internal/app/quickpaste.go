package app

import (
	"runtime"
	"slices"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
)

// Quick Paste is the popup the global shortcut (Super+Shift+Z) opens over
// whatever app is in front: a card that slides up from the bottom of the
// screen, with the online computers along its top and what was on the
// clipboard, pasted, under them. Clicking a computer puts it on that
// computer's clipboard at once, saving nothing there; clicking anywhere else, or Escape, slides the card away. What was
// on the main window's stack waits meanwhile, and comes back after.
type QuickPaste struct {
	Open  *ui.Signal[bool] // Quick Paste holds the stack
	Shown *ui.Signal[bool] // the card is in; false slides it away

	// Settings, on the System page.
	Enabled *ui.Signal[bool]           // the shortcut opens Quick Paste
	Keys    *ui.Signal[ui.KeyShortcut] // the shortcut
	// KeysError says why the shortcut could not be registered, "" if it
	// was: most often another app has its keys.
	KeysError *ui.Signal[string]
	// Rebind registers the shortcut again as the settings change it, and
	// OpenPopup brings the popup up, as the shortcut does; nil in tests.
	Rebind, OpenPopup func()
	// WaitForFocus has the paste wait for the popup to have the keyboard,
	// as Wayland reads the clipboard only then. Windows and macOS read it
	// at any time: the paste is at once there.
	WaitForFocus bool

	// Win is the popup's window, over the screen the user is on, made as
	// the shortcut is pressed and gone once the card has slid away. nil
	// in tests.
	Win       *mygo.Window
	ctx       atomic.Pointer[ui.Context] // the popup's, to run its handlers
	stashed   []model.Item               // the stack as it was before
	target    *model.Device              // the target as it was
	asked     bool                       // the shortcut was pressed: open as the popup starts
	gone      bool                       // the card slid away while a send went on
	wantPaste bool                       // to paste once the popup has the keyboard
}

func newQuickPaste() QuickPaste {
	keys, _ := ui.ParseKeyShortcut(QuickPasteKeys())
	return QuickPaste{
		Open:    ui.NewSignal(false),
		Shown:   ui.NewSignal(false),
		Enabled: ui.NewSignal(true),
		Keys:    ui.NewSignal(keys),

		KeysError: ui.NewSignal(""),
	}
}

// QuickPastePrefs are Quick Paste's settings kept between launches.
type QuickPastePrefs struct {
	Off  bool   `json:"off,omitempty"`
	Keys string `json:"keys,omitempty"` // an accelerator; "" the default
}

// QuickPastePrefs are Quick Paste's settings, as they are now.
func (st *State) QuickPastePrefs() QuickPastePrefs {
	q := &st.Quick
	p := QuickPastePrefs{Off: !q.Enabled.Get()}
	if k := q.Keys.Get().Accelerator(); k != QuickPasteAccelerator() {
		p.Keys = k
	}
	return p
}

// UseQuickPastePrefs puts back Quick Paste's settings kept, if any.
func (st *State) UseQuickPastePrefs(p *QuickPastePrefs) {
	if p == nil {
		return
	}
	q := &st.Quick
	q.Enabled.Set(!p.Off)
	if p.Keys != "" {
		if k, err := ui.ParseKeyShortcut(p.Keys); err == nil && !k.IsZero() {
			q.Keys.Set(k)
		}
	}
}

// Accelerator is the shortcut that opens Quick Paste, as the system takes
// it, "" for none: it is off, or has no keys.
func (q *QuickPaste) Accelerator() string {
	if !q.Enabled.Peek() {
		return ""
	}
	return q.Keys.Peek().Accelerator()
}

// Attach gives Quick Paste the popup's context, as its view starts.
func (q *QuickPaste) Attach(c *ui.Context) { q.ctx.Store(c) }

// Detach forgets the popup's context c, as its view goes.
func (q *QuickPaste) Detach(c *ui.Context) { q.ctx.CompareAndSwap(c, nil) }

// Context is the popup's context, while it is up.
func (q *QuickPaste) Context() *ui.Context { return q.ctx.Load() }

// Post runs fn in the popup's handlers, which have its clipboard, and
// reports whether there is a popup to run it.
func (q *QuickPaste) Post(fn func()) bool {
	c := q.ctx.Load()
	if c == nil {
		return false
	}
	c.Post(fn)
	return true
}

// Ask asks for Quick Paste, as the shortcut is pressed: the popup's view
// opens it as it starts (TakeAsk), or the popup up already does now.
func (q *QuickPaste) Ask() { q.asked = true }

// TakeAsk reports whether Quick Paste was asked for, once.
func (q *QuickPaste) TakeAsk() bool {
	a := q.asked
	q.asked = false
	return a
}

// StartQuickPaste opens Quick Paste and pastes what is on the clipboard
// into it, or adds it if Quick Paste is open already. It runs in the
// popup's handlers.
func (st *State) StartQuickPaste() {
	q := &st.Quick
	q.asked = false
	q.Shown.Set(true)
	if st.Phase.Peek() != Idle {
		return // a send is on its way: the popup shows how it goes
	}
	if !q.Open.Peek() {
		q.stashed = slices.Clone(st.Items.Peek())
		q.target = st.Target.Peek()
		st.Items.Set(nil)
		st.Status.Set("")
		q.Open.Set(true)
	}
	q.wantPaste = true
	st.QuickPasteTry(false)
}

// QuickPasteTry pastes what Quick Paste was opened for, once the popup has
// the keyboard: Wayland lets a window read the clipboard only then, and
// GNOME gives a new window the keyboard a moment after it shows, so the
// popup tries again until it does. A try that finds nothing waits for the
// next; the last, forced, says there is nothing to paste.
func (st *State) QuickPasteTry(force bool) {
	q := &st.Quick
	c := q.Context()
	if c == nil || !q.wantPaste || !q.Open.Peek() || st.Phase.Peek() != Idle {
		return
	}
	if !force && q.WaitForFocus && q.Win != nil && !q.Win.IsFocused() {
		return
	}
	if st.pasteFrom(c) {
		q.wantPaste = false
		return
	}
	if force {
		q.wantPaste = false
		st.Status.Set(nothingToPaste)
	}
}

// QuickDevices are the devices Quick Paste offers: those shown and online
// that have a clipboard, as servers have none.
func (st *State) QuickDevices() []*model.Device {
	var out []*model.Device
	for _, d := range st.ShownDevices() {
		if d.Online.Get() && d.Kind != model.Server {
			out = append(out, d)
		}
	}
	return out
}

// QuickSend puts what Quick Paste holds on d's clipboard, as a click on it
// asks: Quick Paste always sends to the clipboard alone.
func (st *State) QuickSend(d *model.Device) {
	if !st.Quick.Open.Peek() || d == nil || !d.Online.Peek() || d.Kind == model.Server ||
		len(st.Items.Peek()) == 0 || st.Phase.Peek() != Idle {
		return
	}
	st.choose(d)
	st.ClipOnly.Set(true)
	st.Send()
}

// DismissQuickPaste slides the card away; QuickPasteGone follows once it
// is off the screen. A send on its way goes on.
func (st *State) DismissQuickPaste() { st.Quick.Shown.Set(false) }

// QuickPasteGone closes the popup once its card has slid away, and Quick
// Paste unless a send is still on its way: that one closes it as it ends.
func (st *State) QuickPasteGone() {
	if st.Quick.Shown.Peek() {
		return
	}
	// Gone, rather than hidden: the desktop places a new window on the
	// screen the user is on, which it does not do for one shown again.
	if w := st.Quick.Win; w != nil {
		st.Quick.Win = nil
		w.Destroy()
	}
	switch st.Phase.Peek() {
	case Idle:
		st.EndQuickPaste()
	case Sent:
		st.SentShown() // nothing is left to show it
	default:
		st.Quick.gone = true // FinishSend ends it
	}
}

// quickSent ends Quick Paste once it has shown its send: the card slides
// away first if it is in.
func (st *State) quickSent() {
	if !st.Quick.Open.Peek() {
		return
	}
	if st.Quick.Shown.Peek() {
		st.DismissQuickPaste()
		return
	}
	st.EndQuickPaste()
}

// EndQuickPaste closes Quick Paste: what it held and did not send goes,
// and the stack and target from before come back.
func (st *State) EndQuickPaste() {
	q := &st.Quick
	if !q.Open.Peek() || st.Phase.Peek() == Sending {
		return
	}
	st.Items.Set(q.stashed)
	st.ClipOnly.Set(st.Clipboard.OnlyByDefault(q.stashed))
	if t := q.target; t != nil && st.has(t) {
		st.choose(t)
	}
	st.Status.Set("")
	q.stashed, q.target, q.wantPaste, q.gone = nil, nil, false, false
	q.Shown.Set(false)
	q.Open.Set(false)
}

// QuickPasteKeys is the default shortcut that opens Quick Paste, as an
// accelerator: Super (the Windows key) with Shift and Z. Not V: Windows
// apps such as PowerToys take Win+Shift+V. On macOS, where Command+Shift+Z
// is Redo in every app, it is Control+Command+Z.
func QuickPasteKeys() string {
	if runtime.GOOS == "darwin" {
		return "Ctrl+Cmd+Z"
	}
	return "Super+Shift+Z"
}

// QuickPasteAccelerator is the default shortcut as KeyShortcut writes it.
func QuickPasteAccelerator() string {
	k, _ := ui.ParseKeyShortcut(QuickPasteKeys())
	return k.Accelerator()
}
