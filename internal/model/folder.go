package model

import (
	"path"
	"strconv"
	"strings"
)

// Folder is a folder on another device. Path is its key in the tree, from
// the home folder, which is HomePath.
type Folder struct {
	Path string
	Kids []*Folder
}

const HomePath = "Home"

// DemoFolders stand in for another computer's folders until VoidDrop can
// ask it.
func DemoFolders() []*Folder {
	f := func(path string, kids ...*Folder) *Folder { return &Folder{Path: path, Kids: kids} }
	return []*Folder{
		f(HomePath,
			f("Home/Documents", f("Home/Documents/Invoices")),
			f("Home/Downloads"),
			f("Home/Pictures", f("Home/Pictures/Screenshots")),
			f("Home/Projects",
				f("Home/Projects/game",
					f("Home/Projects/game/assets"),
					f("Home/Projects/game/builds"),
				),
			),
		),
	}
}

// CloneTree copies a tree, so a view sees new nodes after a change.
func CloneTree(fs []*Folder) []*Folder {
	if len(fs) == 0 {
		return nil
	}
	out := make([]*Folder, len(fs))
	for i, f := range fs {
		out[i] = &Folder{Path: f.Path, Kids: CloneTree(f.Kids)}
	}
	return out
}

// FindFolder returns the folder at p, or nil.
func FindFolder(fs []*Folder, p string) *Folder {
	for _, f := range fs {
		if f.Path == p {
			return f
		}
		if strings.HasPrefix(p, f.Path+"/") {
			return FindFolder(f.Kids, p)
		}
	}
	return nil
}

// AddFolder makes a folder named like name in parent, numbered if the name
// is taken, and returns its path.
func AddFolder(fs []*Folder, parent, name string) (string, bool) {
	pf := FindFolder(fs, parent)
	if pf == nil {
		return "", false
	}
	p := parent + "/" + name
	for n := 2; FindFolder(fs, p) != nil; n++ {
		p = parent + "/" + name + " " + strconv.Itoa(n)
	}
	pf.Kids = append(pf.Kids, &Folder{Path: p})
	return p, true
}

// RenameFolder gives the folder at p a new name, moving the paths of all it
// holds, and returns its new path, or a message saying why it can't.
func RenameFolder(fs []*Folder, p, name string) (newPath, problem string) {
	name = strings.TrimSpace(name)
	switch {
	case p == HomePath:
		return "", "The home folder can't be renamed."
	case name == "" || name == "." || name == "..":
		return "", "Enter a folder name."
	case strings.ContainsAny(name, `/\`):
		return "", "A folder name can't contain / or \\."
	}
	np := path.Dir(p) + "/" + name
	if np == p {
		return p, ""
	}
	if FindFolder(fs, np) != nil {
		return "", "There's already a folder named " + name + " here."
	}
	f := FindFolder(fs, p)
	if f == nil {
		return "", "That folder is gone."
	}
	var move func(f *Folder)
	move = func(f *Folder) {
		f.Path = np + strings.TrimPrefix(f.Path, p)
		for _, k := range f.Kids {
			move(k)
		}
	}
	move(f)
	return np, ""
}

// MovedPath is where p is after the folder old became new: p itself unless
// it is old or inside it.
func MovedPath(p, old, new string) string {
	if p == old || strings.HasPrefix(p, old+"/") {
		return new + strings.TrimPrefix(p, old)
	}
	return p
}

// DisplayPath shows a tree path as a user would type it: ~/Projects/game.
func DisplayPath(p string) string {
	if p == HomePath {
		return "~"
	}
	return "~" + strings.TrimPrefix(p, HomePath)
}

// DisplayName is a folder's name in the tree.
func DisplayName(p string) string {
	if p == HomePath {
		return "Home"
	}
	return path.Base(p)
}

// TreePath reads a typed or pasted path: ~/Projects, Home/Projects, or
// /home/anyone/Projects.
func TreePath(typed string) string {
	t := strings.TrimRight(strings.TrimSpace(typed), "/")
	switch {
	case t == "~" || t == "" || t == HomePath:
		return HomePath
	case strings.HasPrefix(t, "~/"):
		return HomePath + t[1:]
	case strings.HasPrefix(t, HomePath+"/"):
		return t
	case strings.HasPrefix(t, "/home/"):
		rest := strings.TrimPrefix(t, "/home/")
		if i := strings.Index(rest, "/"); i >= 0 {
			return HomePath + rest[i:]
		}
		return HomePath
	}
	return t
}
