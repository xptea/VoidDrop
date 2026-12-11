// Package clipstage puts files received "clipboard only" on this
// computer's clipboard without saving them twice.
//
// A clipboard never holds files, only their paths: the paste copies them.
// So received files land once, in a hidden batch folder on the same drive
// as the user's home, and go on the clipboard marked as cut. Pasting then
// moves them into place, which on one drive is a rename: instant, with no
// second write. A batch nobody pastes goes as soon as something else is
// copied, and Sweep clears any a crash left behind.
//
// Pasting cut files works on GNOME, KDE and Windows. macOS has no cut
// files: Finder copies on ⌘V, and moves on ⌥⌘V.
package clipstage

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/transfer"
)

// The formats that mark files on the clipboard as cut, for the file
// managers of GNOME, KDE and Windows.
const (
	gnomeFiles   transfer.Format = "x-special/gnome-copied-files"
	kdeCut       transfer.Format = "application/x-kde-cutselection"
	windowsDrop  transfer.Format = "Preferred DropEffect"
	dropEffectMv                 = 2 // DROPEFFECT_MOVE
)

// Clipboard is the system clipboard, as mygo.Clipboard is.
type Clipboard interface {
	Write(data transfer.Data) error
	ReadFiles() ([]string, error)
}

// Stager stages received files in batches under Dir and offers them on
// the clipboard.
type Stager struct {
	Dir  string
	Clip Clipboard

	mu      sync.Mutex
	batches []string // batch folders not yet cleared, newest last
}

// DefaultDir is where batches go: in the user's cache, which is on the
// drive of their home, so a paste anywhere in it is a rename.
func DefaultDir() string {
	if dir, err := os.UserCacheDir(); err == nil {
		return filepath.Join(dir, "voiddrop", "clipboard")
	}
	return filepath.Join(os.TempDir(), "voiddrop-clipboard")
}

// NewBatch makes the folder a transfer receives into.
func (s *Stager) NewBatch() (string, error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(s.Dir, time.Now().Format("20060102-150405-"))
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.batches = append(s.batches, dir)
	s.mu.Unlock()
	return dir, nil
}

// Offer puts what batch holds on the clipboard, as cut: its files and
// folders, at the top of the batch.
func (s *Stager) Offer(batch string) error {
	entries, err := os.ReadDir(batch)
	if err != nil {
		return err
	}
	var paths []string
	for _, e := range entries {
		paths = append(paths, filepath.Join(batch, e.Name()))
	}
	if len(paths) == 0 {
		return fmt.Errorf("clipstage: %s is empty", batch)
	}
	data, err := CutData(paths...)
	if err != nil {
		return err
	}
	return s.Clip.Write(data)
}

// CutData offers files as the clipboard holds cut ones: their URLs, and
// the marks that make a paste move them.
func CutData(paths ...string) (transfer.Data, error) {
	var urls []string
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			return transfer.Data{}, fmt.Errorf("clipstage: path must be absolute: %q", p)
		}
		urls = append(urls, fileURL(filepath.ToSlash(p)))
	}
	var items []transfer.Item
	for i, u := range urls {
		reps := []transfer.Representation{
			transfer.Bytes(transfer.FileList, []byte(u)),
			transfer.Bytes(transfer.URIList, []byte(u)),
		}
		if i == 0 {
			// The marks cover the whole list, so they go once.
			reps = append(reps,
				transfer.Bytes(gnomeFiles, []byte("cut\n"+strings.Join(urls, "\n"))),
				transfer.Bytes(kdeCut, []byte("1")),
				transfer.Bytes(windowsDrop, []byte{dropEffectMv, 0, 0, 0}),
			)
		}
		items = append(items, transfer.NewItem(reps...))
	}
	return transfer.New(items...), nil
}

// fileURL is the file URL of an absolute path written with slashes, as
// transfer.FileData writes one: a Windows path, "C:/Users/…", takes a
// slash before its drive, "file:///C:/Users/…". Without it the drive is
// the URL's host, "file://C:/Users/…", which is no local file: Windows got
// nothing to paste, and the batch went as the clipboard seemed to drop it.
func fileURL(slashPath string) string {
	if !strings.HasPrefix(slashPath, "/") {
		slashPath = "/" + slashPath
	}
	return (&url.URL{Scheme: "file", Path: slashPath}).String()
}

// ClipboardChanged clears the batches the clipboard no longer offers:
// pasted, or replaced by another copy. Call it on every clipboard change
// (mygo.Clipboard.OnChanged).
func (s *Stager) ClipboardChanged() {
	files, _ := s.Clip.ReadFiles()
	s.mu.Lock()
	defer s.mu.Unlock()
	var kept []string
	for _, b := range s.batches {
		if offers(files, b) {
			kept = append(kept, b)
			continue
		}
		s.remove(b)
	}
	s.batches = kept
}

// offers reports whether one of files is in batch.
func offers(files []string, batch string) bool {
	for _, f := range files {
		if strings.HasPrefix(f, batch+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// Sweep clears batches older than age, as a crash or a shutdown left
// them; run it at launch.
func (s *Stager) Sweep(age time.Duration) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !e.IsDir() || time.Since(info.ModTime()) < age {
			continue
		}
		s.remove(filepath.Join(s.Dir, e.Name()))
	}
}

// remove deletes a batch, and only a folder right inside Dir.
func (s *Stager) remove(batch string) {
	if filepath.Dir(filepath.Clean(batch)) != filepath.Clean(s.Dir) {
		return
	}
	os.RemoveAll(batch)
}
