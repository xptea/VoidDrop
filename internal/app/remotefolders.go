package app

import (
	"context"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
)

// With a Transport, the folder picker shows the other computer's own
// folders: its tree starts at home, and each folder's are read as it
// opens or is chosen, one level ahead, so the tree knows which open.

// pickerDevice is the device whose folders the picker shows.
func (st *State) pickerDevice() *model.Device {
	if d := st.Picker.ForDevice.Peek(); d != nil {
		return d
	}
	return st.Target.Peek()
}

// remote reports whether the picker reads a real computer's folders.
func (st *State) remote() bool { return st.Transport != nil }

// resetRemoteTree starts the picker on home alone, unread.
func (st *State) resetRemoteTree() {
	st.Picker.loaded = map[string]bool{}
	st.Picker.Tree.Set([]*model.Folder{{Path: model.HomePath}})
	st.Picker.Expanded.Replace(model.HomePath)
}

// LoadFolder reads the folders in fp, unless it has. The view calls it
// for each folder opened or chosen.
func (st *State) LoadFolder(fp string) {
	if !st.remote() || st.Picker.loaded[fp] {
		return
	}
	st.Picker.loaded[fp] = true
	st.readFolders(fp, nil)
}

// readFolders reads fp's folders and puts them in the tree, then calls
// then, if any, with whether fp was there.
func (st *State) readFolders(fp string, then func(found bool)) {
	d, tr, c := st.pickerDevice(), st.Transport, st.uiContext()
	addr := d.Addr
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		infos, err := tr.Folders(ctx, addr, model.RelPath(fp))
		cancel()
		c.Post(func() {
			if st.pickerDevice() != d || !st.Picker.Open.Peek() {
				return
			}
			if err == nil {
				st.putFolders(fp, infos)
			} else {
				delete(st.Picker.loaded, fp)
			}
			if then != nil {
				then(err == nil)
			} else if err != nil {
				st.Picker.Err.Set("Couldn't read " + model.DisplayPath(fp) + " on " + d.PeekName() + ".")
			}
		})
	}()
}

// putFolders makes fp's folders in the tree those read, keeping what was
// read below them.
func (st *State) putFolders(fp string, infos []receiver.FolderInfo) {
	t := model.CloneTree(st.Picker.Tree.Peek())
	f := ensureFolder(t, fp)
	var kids []*model.Folder
	for _, in := range infos {
		kp := fp + "/" + in.Name
		k := model.FindFolder(f.Kids, kp)
		if k == nil || !st.Picker.loaded[kp] {
			k = &model.Folder{Path: kp}
			for _, g := range in.Kids {
				k.Kids = append(k.Kids, &model.Folder{Path: kp + "/" + g})
			}
		}
		kids = append(kids, k)
	}
	// A folder just made here stays, though a read that began before it
	// was made doesn't have it.
	for _, k := range f.Kids {
		if st.Picker.loaded[k.Path] && model.FindFolder(kids, k.Path) == nil && len(k.Kids) == 0 {
			kids = append(kids, k)
		}
	}
	f.Kids = kids
	st.Picker.Tree.Set(t)
}

// ensureFolder finds fp in the tree, making it and those above it.
func ensureFolder(t []*model.Folder, fp string) *model.Folder {
	f := t[0]
	if fp == model.HomePath {
		return f
	}
	rest := strings.TrimPrefix(fp, model.HomePath+"/")
	cur := model.HomePath
	for _, name := range strings.Split(rest, "/") {
		cur += "/" + name
		k := model.FindFolder(f.Kids, cur)
		if k == nil {
			k = &model.Folder{Path: cur}
			f.Kids = append(f.Kids, k)
		}
		f = k
	}
	return f
}

// goToRemote goes to a folder typed in the path bar that the tree hasn't
// read: it asks the computer whether it is there.
func (st *State) goToRemote(tp, typed string) {
	p := &st.Picker
	name := st.pickerDevice().PeekName()
	p.loaded[tp] = true
	st.readFolders(tp, func(found bool) {
		if !found {
			p.Err.Set("There's no folder at " + typed + " on " + name + ".")
			return
		}
		for q := path.Dir(tp); q != "." && q != "/" && q != ""; q = path.Dir(q) {
			st.LoadFolder(q)
		}
		st.Reveal(tp)
		p.Pick.Set(tp)
		p.PathText.Set(model.DisplayPath(tp))
	})
}

// remoteFolderOp runs a change of folders on the computer, and reads the
// folder it was in again when it fails.
func (st *State) remoteFolderOp(parent string, op func(ctx context.Context, tr Transport, addr string) error) {
	d, tr, c := st.pickerDevice(), st.Transport, st.uiContext()
	addr := d.Addr
	// In order: a folder is made before it is renamed.
	st.Picker.ops.run(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := op(ctx, tr, addr)
		cancel()
		if err == nil {
			return
		}
		c.Post(func() {
			if st.pickerDevice() != d || !st.Picker.Open.Peek() {
				return
			}
			st.Picker.Err.Set("Couldn't change folders on " + d.PeekName() + ".")
			delete(st.Picker.loaded, parent)
			st.LoadFolder(parent)
		})
	})
}

// opQueue runs functions one after another, off the window's thread.
type opQueue struct {
	mu      sync.Mutex
	q       []func()
	running bool
}

func (o *opQueue) run(f func()) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.q = append(o.q, f)
	if !o.running {
		o.running = true
		go o.loop()
	}
}

func (o *opQueue) loop() {
	for {
		o.mu.Lock()
		if len(o.q) == 0 {
			o.running = false
			o.mu.Unlock()
			return
		}
		f := o.q[0]
		o.q = o.q[1:]
		o.mu.Unlock()
		f()
	}
}
