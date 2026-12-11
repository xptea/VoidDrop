package app

import (
	"context"
	"path"
	"strings"

	"github.com/xptea/voiddrop/internal/model"
)

// OpenPicker opens the folder picker on the folder chosen, or home.
func (st *State) OpenPicker() {
	st.Picker.ForDevice.Set(nil)
	st.openPicker(st.Folder.Peek())
}

// OpenSaveToPicker opens the folder picker to choose where sends to d
// land, in place of settings, which come back as it closes
// (PickerClosed).
func (st *State) OpenSaveToPicker(d *model.Device) {
	if !d.CanBrowse() {
		return
	}
	st.Picker.ForDevice.Set(d)
	st.SettingsOpen.Set(false)
	st.openPicker(d.SaveTo.Peek())
}

// PickerClosed brings settings back after choosing the default folder.
func (st *State) PickerClosed() {
	if st.Picker.ForDevice.Peek() != nil {
		st.Picker.ForDevice.Set(nil)
		st.SettingsOpen.Set(true)
	}
}

func (st *State) openPicker(start string) {
	p := &st.Picker
	if st.remote() {
		st.resetRemoteTree()
		p.Open.Set(true)
		p.Renaming.Set("")
		p.Err.Set("")
		p.Pick.Set(model.HomePath)
		p.PathText.Set("~")
		st.LoadFolder(model.HomePath)
		if start != "" && start != model.HomePath {
			st.goToRemote(start, model.DisplayPath(start))
		}
		return
	}
	if start == "" || model.FindFolder(p.Tree.Peek(), start) == nil {
		start = model.HomePath
	}
	p.Renaming.Set("")
	p.Err.Set("")
	p.Pick.Set(start)
	p.PathText.Set(model.DisplayPath(start))
	st.Reveal(start)
	p.Open.Set(true)
}

// Reveal opens the folders above p, so it shows in the tree.
func (st *State) Reveal(p string) {
	for q := path.Dir(p); q != "." && q != "/"; q = path.Dir(q) {
		st.Picker.Expanded.Add(q)
	}
}

// GoToPath chooses the folder typed or pasted in the path bar.
func (st *State) GoToPath() {
	p := &st.Picker
	typed := strings.TrimSpace(p.PathText.Peek())
	tp := model.TreePath(typed)
	if st.remote() && tp != model.HomePath && !strings.HasPrefix(tp, model.HomePath+"/") {
		p.Err.Set("Choose a folder in the home folder of " + st.pickerDevice().PeekName() + ".")
		return
	}
	if st.remote() && !p.loaded[tp] {
		st.goToRemote(tp, typed)
		return
	}
	if model.FindFolder(p.Tree.Peek(), tp) == nil {
		p.Err.Set("There's no folder at " + typed + " on " + st.Target.Peek().PeekName() + ".")
		return
	}
	st.Reveal(tp)
	p.Pick.Set(tp)
	p.PathText.Set(model.DisplayPath(tp))
}

// GoUp chooses the folder above the one chosen.
func (st *State) GoUp() {
	if p := st.Picker.Pick.Peek(); p != model.HomePath {
		st.Picker.Pick.Set(path.Dir(p))
	}
}

// NewFolder makes a folder in parent and starts naming it.
func (st *State) NewFolder(parent string) {
	p := &st.Picker
	if parent == "" {
		parent = model.HomePath
	}
	if st.remote() {
		// Its folders are known, a level ahead: no read to wait for.
		p.loaded[parent] = true
	}
	t := model.CloneTree(p.Tree.Peek())
	np, ok := model.AddFolder(t, parent, "New folder")
	if !ok {
		return
	}
	p.Tree.Set(t)
	p.Expanded.Add(parent)
	p.Pick.Set(np)
	p.Renaming.Set(np)
	if st.remote() {
		p.loaded[np] = true // new: nothing in it
		st.remoteFolderOp(parent, func(ctx context.Context, tr Transport, addr string) error {
			return tr.NewFolder(ctx, addr, model.RelPath(np))
		})
	}
}

// StartRename starts editing a folder's name.
func (st *State) StartRename(fp string) {
	if fp != model.HomePath && fp != "" {
		st.Picker.Pick.Set(fp)
		st.Picker.Renaming.Set(fp)
	}
}

// CancelRename stops editing a name, keeping it.
func (st *State) CancelRename() { st.Picker.Renaming.Set("") }

// FinishRename gives the folder at old its new name.
func (st *State) FinishRename(old, name string) {
	p := &st.Picker
	defer p.Renaming.Set("")
	t := model.CloneTree(p.Tree.Peek())
	np, problem := model.RenameFolder(t, old, name)
	if problem != "" {
		p.Err.Set(problem)
		return
	}
	if np == old {
		return
	}
	if st.remote() {
		st.remoteFolderOp(path.Dir(old), func(ctx context.Context, tr Transport, addr string) error {
			return tr.RenameFolder(ctx, addr, model.RelPath(old), model.RelPath(np))
		})
		moved := map[string]bool{}
		for k := range p.loaded {
			moved[model.MovedPath(k, old, np)] = true
		}
		p.loaded = moved
	}
	p.Tree.Set(t)
	var open []string
	for _, k := range p.Expanded.PeekKeys() {
		open = append(open, model.MovedPath(k, old, np))
	}
	p.Expanded.Replace(open...)
	p.Pick.Set(model.MovedPath(p.Pick.Peek(), old, np))
	d := st.pickerDevice()
	d.SaveTo.Set(model.MovedPath(d.SaveTo.Peek(), old, np))
	if st.Target.Peek() == d {
		st.Folder.Set(model.MovedPath(st.Folder.Peek(), old, np))
	}
}

// UseFolder sends to the folder at fp, or makes it the default, and
// closes the picker.
func (st *State) UseFolder(fp string) {
	if d := st.Picker.ForDevice.Peek(); d != nil {
		d.SaveTo.Set(fp)
	} else {
		st.Folder.Set(fp)
		st.Dest.Set(ToFolder)
	}
	st.Picker.Open.Set(false)
}

// UseDownloads sends to the default folder again, or makes Downloads the
// default, and closes the picker.
func (st *State) UseDownloads() {
	if d := st.Picker.ForDevice.Peek(); d != nil {
		d.SaveTo.Set("")
	} else {
		st.Folder.Set("")
		st.Dest.Set(ToDownloads)
	}
	st.Picker.Open.Set(false)
}
