package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrettyHost(t *testing.T) {
	if got := PrettyHost("seth-desktop"); got != "Seth Desktop" {
		t.Errorf("PrettyHost = %q", got)
	}
}

func TestDeviceIcon(t *testing.T) {
	d := NewDevice("box", "", Desktop, OSUnknown, true)
	if d.ShownIcon() != IconComputer {
		t.Errorf("unknown desktop shows %v", d.ShownIcon())
	}
	d = NewDevice("mac", "", Laptop, MacOS, true)
	if d.ShownIcon() != IconApple {
		t.Errorf("a Mac shows %v", d.ShownIcon())
	}
	d.Icon.Set(IconPhone)
	if d.ShownIcon() != IconPhone {
		t.Errorf("chosen icon not shown: %v", d.ShownIcon())
	}
}

func TestItemFromPath(t *testing.T) {
	dir := t.TempDir()
	if it := ItemFromPath(1, dir); it.Kind != FolderItem {
		t.Errorf("a directory is %v", it.Kind)
	}
	if it := ItemFromPath(2, filepath.Join(dir, "a.JPG")); it.Kind != ImageItem {
		t.Errorf("a.JPG is %v", it.Kind)
	}
	p := filepath.Join(dir, "notes.pdf")
	os.WriteFile(p, make([]byte, 2048), 0o600)
	it := ItemFromPath(3, p)
	if it.Kind != FileItem || it.Label() != "PDF" || it.Detail != "2.0 KB" {
		t.Errorf("notes.pdf: %+v", it)
	}
}

func TestTreePath(t *testing.T) {
	for in, want := range map[string]string{
		"~":                         HomePath,
		"~/Projects/":               "Home/Projects",
		"/home/someone/Projects/go": "Home/Projects/go",
		"Home/Documents":            "Home/Documents",
	} {
		if got := TreePath(in); got != want {
			t.Errorf("TreePath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFolderEdits(t *testing.T) {
	tree := DemoFolders()
	p, ok := AddFolder(tree, "Home/Projects", "New folder")
	if !ok || p != "Home/Projects/New folder" {
		t.Fatalf("AddFolder = %q, %v", p, ok)
	}
	if p, _ := AddFolder(tree, "Home/Projects", "New folder"); p != "Home/Projects/New folder 2" {
		t.Errorf("second new folder is %q", p)
	}
	np, msg := RenameFolder(tree, "Home/Projects", "code")
	if msg != "" || np != "Home/code" || FindFolder(tree, "Home/code/game/assets") == nil {
		t.Errorf("rename moved nothing: %q %q", np, msg)
	}
	if _, msg := RenameFolder(tree, "Home/code", "Documents"); !strings.Contains(msg, "already") {
		t.Errorf("duplicate name: %q", msg)
	}
	if _, msg := RenameFolder(tree, HomePath, "x"); msg == "" {
		t.Error("the home folder was renamed")
	}
}
