package app

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
)

// Add puts things on the stack to send.
func (st *State) Add(its ...model.Item) {
	if len(its) == 0 {
		return
	}
	st.Status.Set("")
	st.Items.Update(func(old []model.Item) []model.Item {
		return append(append([]model.Item(nil), old...), its...)
	})
	// What settings say for what is on the stack now.
	st.ClipOnly.Set(st.Clipboard.OnlyByDefault(st.Items.Peek()))
}

// AddPaths puts dropped or pasted files and folders on the stack.
func (st *State) AddPaths(paths []string) {
	var its []model.Item
	for _, p := range paths {
		st.nextID++
		its = append(its, model.ItemFromPath(st.nextID, p))
	}
	st.Add(its...)
}

// Paste takes files, an image or text from the clipboard. It runs in the
// window's handlers, which have its clipboard.
func (st *State) Paste() { st.PasteFrom(ui.Current()) }

// PasteFrom takes files, an image or text from the clipboard of the
// window of c.
func (st *State) PasteFrom(c *ui.Context) {
	if !st.pasteFrom(c) {
		st.Status.Set(nothingToPaste)
	}
}

const nothingToPaste = "Nothing to paste. Copy a file, image or text first."

// pasteFrom takes what is on the clipboard of the window of c, and reports
// whether there was anything.
func (st *State) pasteFrom(c *ui.Context) bool {
	data := c.Clipboard().Data(transfer.FileList, transfer.PNG, transfer.Text)
	if files, err := data.Files(); err == nil && len(files) > 0 {
		st.AddPaths(files)
		return true
	}
	if png, err := data.Read(transfer.PNG); err == nil && len(png) > 0 {
		path, err := model.SavePastedImage(png)
		if err != nil {
			st.Status.Set("Couldn't keep the pasted image: " + err.Error())
			return true
		}
		st.nextID++
		it := model.ItemFromPath(st.nextID, path)
		it.Name = "Pasted image.png"
		st.Add(it)
		return true
	}
	if text, err := data.Read(transfer.Text); err == nil && len(text) > 0 {
		st.nextID++
		st.Add(model.TextItemOf(st.nextID, string(text)))
		return true
	}
	return false
}

// Remove takes an item off the stack.
func (st *State) Remove(id int) {
	st.Items.Update(func(old []model.Item) []model.Item {
		var kept []model.Item
		for _, it := range old {
			if it.ID != id {
				kept = append(kept, it)
			}
		}
		return kept
	})
}

// ToFolder reports whether the send goes to a folder chosen for it.
func (st *State) ToFolder() bool {
	return st.Dest.Get() == ToFolder && st.Folder.Get() != "" && st.Target.Get().CanBrowse()
}

// Landing is the folder the send lands in, in words: the one chosen for
// it, else the default of settings, else Downloads. Phones take Downloads
// alone.
func (st *State) Landing() string {
	d := st.Target.Get()
	switch {
	case st.ToFolder():
		return model.DisplayPath(st.Folder.Get())
	}
	return d.SaveName()
}

// ClipOnlyAllowed reports whether the stack can go to a clipboard alone:
// anything can. Images and text go in the clipboard itself; files and
// folders land in a hidden folder on the other side and paste as cut
// (package clipstage).
// A server (voiddrop serve) has no clipboard.
func (st *State) ClipOnlyAllowed() bool {
	return len(st.Items.Get()) > 0 && st.Target.Get().Kind != model.Server
}

// ToClipboard reports whether the send goes to the clipboard alone.
func (st *State) ToClipboard() bool {
	return st.ClipOnly.Get() && st.ClipOnlyAllowed()
}

// Destination says where the send goes, in words.
func (st *State) Destination() string {
	return st.Target.Get().Name() + ": " + st.Landing()
}

// LandsIn says, under Send, where the files will land.
func (st *State) LandsIn() string {
	if st.ToClipboard() {
		return "" // the checkbox says it
	}
	if l := st.Landing(); l != "Downloads" {
		return "Lands in " + l
	}
	return "" // Downloads goes without saying
}

// Send starts sending what is on the stack to the target, which must be
// online: nothing waits for a device that isn't. Without a Transport the
// window plays a demo, which ends with FinishSend.
func (st *State) Send() {
	d := st.Target.Peek()
	its := st.Items.Peek()
	if len(its) == 0 || st.Phase.Peek() != Idle || !d.Online.Peek() {
		return
	}
	st.sending = nil
	for _, it := range its {
		st.sending = append(st.sending, it.ID)
	}
	st.Status.Set("")
	st.Progress.Set(0)
	st.Phase.Set(Sending)
	st.startMoving(demoBytes(its))
	if st.Transport != nil {
		st.sendReal(d, slices.Clone(its))
	}
}

// Demo reports whether the window plays sends as a demo.
func (st *State) Demo() bool { return st.Transport == nil }

// FinishSend ends the send: the stack empties and the window shows what
// was sent.
func (st *State) FinishSend() {
	// What was sent: what is added while it goes stays for the next.
	sent := func(it model.Item) bool { return slices.Contains(st.sending, it.ID) }
	var its, rest []model.Item
	for _, it := range st.Items.Peek() {
		if sent(it) || st.sending == nil {
			its = append(its, it)
		} else {
			rest = append(rest, it)
		}
	}
	st.sending = nil
	if len(its) == 0 {
		st.Phase.Set(Idle)
		return
	}
	what := model.Plural(len(its), "item")
	dest := ui.Untrack(st.Destination)
	clipped := 0
	for _, it := range its {
		if st.Clipboard.Of(it.Kind).Peek() {
			clipped++
		}
	}
	var msg string
	if ui.Untrack(st.ToClipboard) {
		msg = fmt.Sprintf("Put %s on %s's clipboard", what, st.Target.Peek().PeekName())
	} else {
		msg = fmt.Sprintf("Sent %s to %s", what, dest)
		if clipped > 0 {
			msg += fmt.Sprintf(", %d on its clipboard", clipped)
		}
	}
	st.ClipOnly.Set(false)
	st.Progress.Set(1)
	st.SentTo.Set(msg)
	st.Status.Set("") // the Sent moment says it: nothing stays after
	// The phase first, so the cards leave as sent ones do.
	st.Phase.Set(Sent)
	st.Items.Set(rest)
	if st.Quick.gone {
		st.SentShown() // Quick Paste's popup went while it sent
	}
}

// SentShown goes back to dropping once the window has shown the send.
func (st *State) SentShown() {
	if st.Phase.Peek() == Sent {
		st.Phase.Set(Idle)
		// Quick Paste is done once it has shown the send.
		st.quickSent()
	}
}

// View opens the viewer on the image with id.
func (st *State) View(id int) {
	st.Viewing.Set(id)
	st.ViewerOpen.Set(true)
}

// Viewed is the item the viewer shows, if it is still on the stack.
func (st *State) Viewed() (model.Item, bool) {
	id := st.Viewing.Peek()
	for _, it := range st.Items.Peek() {
		if it.ID == id {
			return it, true
		}
	}
	return model.Item{}, false
}
