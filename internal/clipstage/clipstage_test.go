package clipstage

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
)

// fakeClip is a clipboard holding the last data written.
type fakeClip struct {
	data    transfer.Data
	readErr error
}

func (c *fakeClip) Write(d transfer.Data) error { c.data = d; return nil }
func (c *fakeClip) ReadFiles() ([]string, error) {
	if c.readErr != nil {
		return nil, c.readErr
	}
	if len(c.data.Items()) == 0 {
		return nil, nil
	}
	return c.data.Files()
}

func TestClipboardChangeDuringReceive(t *testing.T) {
	clip := &fakeClip{}
	s := &Stager{Dir: t.TempDir(), Clip: clip}
	batch, err := s.NewBatch()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(batch, "notes.txt")
	if err := os.WriteFile(file, []byte("notes"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.ClipboardChanged()
	if err := s.Offer(batch); err != nil {
		t.Fatalf("clipboard change interrupted the transfer: %v", err)
	}
	clip.readErr = errors.New("clipboard busy")
	s.ClipboardChanged()
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("lost the file on a transient clipboard error: %v", err)
	}
	clip.readErr = nil
	clip.data = transfer.TextData("new copy")
	s.ClipboardChanged()
	if _, err := os.Stat(batch); !os.IsNotExist(err) {
		t.Error("old files remained after the next copy")
	}
}

func TestOfferCutsAndClearsOnChange(t *testing.T) {
	clip := &fakeClip{}
	s := &Stager{Dir: t.TempDir(), Clip: clip}
	batch, err := s.NewBatch()
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(batch, "notes.zip"), []byte("zip"), 0o600)
	os.MkdirAll(filepath.Join(batch, "photos", "2026"), 0o700)

	if err := s.Offer(batch); err != nil {
		t.Fatal(err)
	}
	files, _ := clip.ReadFiles()
	if len(files) != 2 {
		t.Fatalf("clipboard files %v", files)
	}
	gnome, err := clip.data.Read(gnomeFiles)
	if err != nil || !strings.HasPrefix(string(gnome), "cut\nfile://") || strings.Count(string(gnome), "\n") != 2 {
		t.Errorf("GNOME's cut mark %q, %v", gnome, err)
	}
	if kde, _ := clip.data.Read(kdeCut); string(kde) != "1" {
		t.Errorf("KDE's cut mark %q", kde)
	}

	// Still on the clipboard: the batch stays.
	s.ClipboardChanged()
	if _, err := os.Stat(batch); err != nil {
		t.Fatal("the batch went while the clipboard offered it")
	}

	// Something else copied: the batch goes.
	clip.data = transfer.TextData("hello")
	s.ClipboardChanged()
	if _, err := os.Stat(batch); !os.IsNotExist(err) {
		t.Error("the batch stayed after the clipboard changed")
	}
}

func TestSweepClearsOldBatchesOnly(t *testing.T) {
	s := &Stager{Dir: t.TempDir(), Clip: &fakeClip{}}
	old, _ := s.NewBatch()
	fresh, _ := s.NewBatch()
	past := time.Now().Add(-48 * time.Hour)
	os.Chtimes(old, past, past)
	s.Sweep(24 * time.Hour)
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Error("an old batch stayed")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Error("a fresh batch went")
	}
}

func TestRemoveStaysInsideDir(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(root, "keep")
	os.MkdirAll(outside, 0o700)
	s := &Stager{Dir: filepath.Join(root, "stage")}
	s.Discard(outside)
	s.Discard(filepath.Join(s.Dir, "..", "keep"))
	if _, err := os.Stat(outside); err != nil {
		t.Error("remove deleted a folder outside its own")
	}
}

// A Windows path's drive goes in the URL's path, never its host, or no
// file manager finds the file (as "file://C:/…" read as a host named C:).
func TestFileURLOfWindowsPath(t *testing.T) {
	for in, want := range map[string]string{
		"C:/Users/Seth/AppData/Local/voiddrop/clipboard/b/VoidDrop.zip": "file:///C:/Users/Seth/AppData/Local/voiddrop/clipboard/b/VoidDrop.zip",
		"/home/seth/.cache/voiddrop/clipboard/b/a b.png":                "file:///home/seth/.cache/voiddrop/clipboard/b/a%20b.png",
	} {
		got := fileURL(in)
		if got != want {
			t.Errorf("fileURL(%q) = %q, want %q", in, got, want)
		}
		u, err := url.Parse(got)
		if err != nil || u.Host != "" {
			t.Errorf("fileURL(%q) = %q has host %q", in, got, u.Host)
		}
	}
}
