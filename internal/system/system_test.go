package system

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/model"
)

func TestNewUsesDotVoidDrop(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir: ", err)
	}
	d := New()
	want := filepath.Join(home, ".VoidDrop", "settings.json")
	if d.prefsPath != want {
		t.Errorf("prefsPath = %q, want %q", d.prefsPath, want)
	}
}

func TestSaveAndLoadPrefs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".VoidDrop", "settings.json")
	d := newDesktop(path, "")

	if _, first := d.LoadPrefs(); !first {
		t.Fatal("expected first launch when settings.json does not exist")
	}

	want := app.Prefs{
		OpenWindowAtLogin: true,
		PauseReceiving:    true,
		Theme:             "dark",
		Accent:            "blue",
		LastTarget:        "nMac",
		Removed:           []string{"nOld"},
		Devices: []model.DeviceSettings{
			{ID: "nMac", Host: "seths-macbook-air", OS: "macOS", Nick: "MacBook", Icon: model.IconApple, SaveTo: "Home/Pictures"},
		},
		Clipboard: &app.ClipboardPrefs{
			Images:     true,
			Text:       false,
			Files:      true,
			Folders:    true,
			ImagesOnly: true,
			FilesOnly:  true,
		},
	}
	if err := d.SavePrefs(want); err != nil {
		t.Fatalf("SavePrefs: %v", err)
	}

	got, first := d.LoadPrefs()
	if first {
		t.Fatal("expected first=false after saving")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LoadPrefs =\n%+v\nwant:\n%+v", got, want)
	}
}

func TestLoadPrefsMigratesLegacy(t *testing.T) {
	dir := t.TempDir()
	legacy := filepath.Join(dir, "config", "voiddrop", "settings.json")
	next := filepath.Join(dir, ".VoidDrop", "settings.json")

	old := newDesktop(legacy, "")
	want := app.Prefs{Theme: "light", Accent: "green", Devices: []model.DeviceSettings{{ID: "n1", Host: "ras-server", Nick: "Home Server"}}}
	if err := old.SavePrefs(want); err != nil {
		t.Fatalf("save legacy: %v", err)
	}

	d := newDesktop(next, legacy)
	got, first := d.LoadPrefs()
	if first {
		t.Fatal("expected first=false when migrating legacy prefs")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("migrated prefs = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(next); err != nil {
		t.Errorf("expected migrated file at %s: %v", next, err)
	}
}
