package receiver

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// My devices can browse this computer's folders, under its home, to
// choose where a send lands, and make and rename folders there. Other
// accounts' devices can't: theirs land in Downloads.

// FolderInfo is a folder, and the folders in it, one level down.
type FolderInfo struct {
	Name string   `json:"name"`
	Kids []string `json:"kids"`
}

// homeRel reads a folder under home from a query: "" is home itself.
func homeRel(r *http.Request, key string) (string, bool) {
	rel := filepath.FromSlash(r.URL.Query().Get(key))
	if rel == "" {
		return ".", true
	}
	return rel, filepath.IsLocal(rel)
}

func (s *Server) onlyMine(w http.ResponseWriter, r *http.Request) bool {
	if !s.mine(r) {
		http.Error(w, "only your own devices can see folders", http.StatusForbidden)
		return false
	}
	return true
}

// folders lists the folders in ?path=, each with the folders in it, so a
// tree can show which open.
func (s *Server) folders(w http.ResponseWriter, r *http.Request) {
	if !s.onlyMine(w, r) {
		return
	}
	rel, ok := homeRel(r, "path")
	if !ok {
		http.Error(w, "refused folder", http.StatusBadRequest)
		return
	}
	root, err := os.OpenRoot(s.Home)
	if err != nil {
		fail(w, err)
		return
	}
	defer root.Close()
	names, err := subfolders(root, rel)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNotDir) {
		http.Error(w, "no such folder", http.StatusNotFound)
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	out := []FolderInfo{}
	for _, n := range names {
		kids, _ := subfolders(root, filepath.Join(rel, n))
		if kids == nil {
			kids = []string{}
		}
		out = append(out, FolderInfo{Name: n, Kids: kids})
	}
	writeJSON(w, map[string]any{"folders": out})
}

var errNotDir = errors.New("not a folder")

// subfolders are the folders in rel, by name: not hidden ones, nor links.
func subfolders(root *os.Root, rel string) ([]string, error) {
	info, err := root.Lstat(rel)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errNotDir
	}
	f, err := root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return names, nil
}

// newFolder makes the folder ?path=, and those above it.
func (s *Server) newFolder(w http.ResponseWriter, r *http.Request) {
	if !s.onlyMine(w, r) {
		return
	}
	rel, ok := homeRel(r, "path")
	if !ok || rel == "." {
		http.Error(w, "refused folder", http.StatusBadRequest)
		return
	}
	root, err := os.OpenRoot(s.Home)
	if err == nil {
		err = root.MkdirAll(rel, 0o755)
		root.Close()
	}
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}

// renameFolder renames the folder ?from= to ?to=, in the same folder.
func (s *Server) renameFolder(w http.ResponseWriter, r *http.Request) {
	if !s.onlyMine(w, r) {
		return
	}
	from, ok1 := homeRel(r, "from")
	to, ok2 := homeRel(r, "to")
	if !ok1 || !ok2 || from == "." || to == "." || filepath.Dir(from) != filepath.Dir(to) {
		http.Error(w, "refused folder", http.StatusBadRequest)
		return
	}
	root, err := os.OpenRoot(s.Home)
	if err != nil {
		fail(w, err)
		return
	}
	defer root.Close()
	if info, err := root.Lstat(from); err != nil || !info.IsDir() {
		http.Error(w, "no such folder", http.StatusNotFound)
		return
	}
	if _, err := root.Lstat(to); err == nil {
		http.Error(w, "a folder of that name is there", http.StatusConflict)
		return
	}
	if err := root.Rename(from, to); err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true})
}
