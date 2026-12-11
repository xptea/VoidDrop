package app

import (
	"context"
	"log"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// Platform is what VoidDrop asks of the computer: starting at login, its
// version, and updates. main gives the real one (package system); a State
// without one, as in tests, does nothing there.
type Platform interface {
	OpenAtLogin() bool
	SetOpenAtLogin(on bool) error
	SavePrefs(Prefs) error
	Version() string
	// CheckForUpdates checks for a newer version now, in the update
	// window, which offers to install it.
	CheckForUpdates()
	// SetAppearance has the computer's own parts of VoidDrop, as its
	// menus and dialogs, light, dark or as the computer is.
	SetAppearance(mode ThemeMode)
	// OpenURL opens a web page in the browser.
	OpenURL(url string) error
}

// ClipboardPrefs are the Sending page's clipboard switches kept between launches.
type ClipboardPrefs struct {
	Images      bool `json:"images"`
	Text        bool `json:"text"`
	Files       bool `json:"files"`
	Folders     bool `json:"folders"`
	ImagesOnly  bool `json:"imagesOnly"`
	TextOnly    bool `json:"textOnly"`
	FilesOnly   bool `json:"filesOnly"`
	FoldersOnly bool `json:"foldersOnly"`
}

// Prefs are the settings kept between launches.
type Prefs struct {
	OpenWindowAtLogin bool `json:"openWindowAtLogin"`
	PauseReceiving    bool `json:"pauseReceiving"`
	// OtherDevices are other accounts' devices you allowed or blocked.
	OtherDevices []receiver.Known `json:"otherDevices,omitempty"`
	// Devices are my devices as the user set them, in order; Removed the
	// IDs of those taken off the list.
	Devices []model.DeviceSettings `json:"devices,omitempty"`
	Removed []string               `json:"removedDevices,omitempty"`
	// Theme is "system", "light" or "dark"; Accent an accent's ID.
	Theme  string `json:"theme,omitempty"`
	Accent string `json:"accent,omitempty"`
	// Clipboard are the Sending page's clipboard switches.
	Clipboard *ClipboardPrefs `json:"clipboard,omitempty"`
	// QuickPaste are Quick Paste's settings.
	QuickPaste *QuickPastePrefs `json:"quickPaste,omitempty"`
	// LastTarget is the ID of the device the user last chose to send to.
	LastTarget string `json:"lastTarget,omitempty"`
}

// System is the System page of settings.
type System struct {
	StartAtLogin *ui.Signal[bool]
	// OpenWindow shows the window when VoidDrop starts at login; off, it
	// starts in the tray.
	OpenWindow *ui.Signal[bool]

	// NewVersion is a newer version the background checks found, "" if
	// none.
	NewVersion *ui.Signal[string]
}

func newSystem() System {
	return System{
		StartAtLogin: ui.NewSignal(false),
		OpenWindow:   ui.NewSignal(false),
		NewVersion:   ui.NewSignal(""),
	}
}

// Version is the running version.
func (st *State) Version() string {
	if st.Platform == nil {
		return "dev"
	}
	if v := st.Platform.Version(); v != "" {
		return v
	}
	return "dev"
}

// ApplyStartAtLogin makes the computer start VoidDrop at login, or not,
// as the switch says; it goes back when the computer refuses.
func (st *State) ApplyStartAtLogin(on bool) {
	if st.Platform == nil {
		return
	}
	if err := st.Platform.SetOpenAtLogin(on); err != nil {
		st.Sys.StartAtLogin.Set(st.Platform.OpenAtLogin())
	}
}

// ClipboardPrefs are the current clipboard settings, following their signals.
func (st *State) ClipboardPrefs() ClipboardPrefs {
	c := st.Clipboard
	return ClipboardPrefs{
		Images:      c.Images.Get(),
		Text:        c.Text.Get(),
		Files:       c.Files.Get(),
		Folders:     c.Folders.Get(),
		ImagesOnly:  c.ImagesOnly.Get(),
		TextOnly:    c.TextOnly.Get(),
		FilesOnly:   c.FilesOnly.Get(),
		FoldersOnly: c.FoldersOnly.Get(),
	}
}

// UseClipboard puts back the clipboard settings kept, if any.
func (st *State) UseClipboard(p *ClipboardPrefs) {
	if p == nil {
		return
	}
	c := st.Clipboard
	c.Images.Set(p.Images)
	c.Text.Set(p.Text)
	c.Files.Set(p.Files)
	c.Folders.Set(p.Folders)
	c.ImagesOnly.Set(p.ImagesOnly)
	c.TextOnly.Set(p.TextOnly)
	c.FilesOnly.Set(p.FilesOnly)
	c.FoldersOnly.Set(p.FoldersOnly)
}

// SavePrefs keeps the settings for the next launch.
func (st *State) SavePrefs() {
	if st.Platform == nil {
		return
	}
	clip := ui.Untrack(st.ClipboardPrefs)
	quick := ui.Untrack(st.QuickPastePrefs)
	if err := st.Platform.SavePrefs(Prefs{
		OpenWindowAtLogin: st.Sys.OpenWindow.Peek(),
		PauseReceiving:    !st.Net.Receiving.Peek(),
		OtherDevices:      st.Others.Peek(),
		Devices:           ui.Untrack(st.DeviceSettings),
		Removed:           st.removedIDs(),
		Theme:             string(st.Look.Mode.Peek()),
		Accent:            st.Look.Accent.Peek(),
		Clipboard:         &clip,
		QuickPaste:        &quick,
		LastTarget:        st.savedTarget,
	}); err != nil {
		log.Print("save prefs: ", err)
	}
}

// CheckForUpdates checks for a newer version now, in the update window.
func (st *State) CheckForUpdates() {
	if st.Platform != nil {
		st.Platform.CheckForUpdates()
	}
}

// Net is this computer on Tailscale, for the This computer page.
type Net struct {
	Status  *ui.Signal[tailnet.Status]
	Reading *ui.Signal[bool]
	// Receiving lets my devices send to this computer; off, VoidDrop
	// takes nothing.
	Receiving *ui.Signal[bool]
}

func newNet() Net {
	return Net{
		Status:    ui.NewSignal(tailnet.Status{}),
		Reading:   ui.NewSignal(false),
		Receiving: ui.NewSignal(true),
	}
}

// ReadNet asks Tailscale for this computer's status off the main thread.
// It runs in the window's handlers and effects, whose thread gets the
// answer.
func (st *State) ReadNet() {
	if st.ReadTailnet == nil || st.Net.Reading.Peek() {
		return
	}
	st.Net.Reading.Set(true)
	read, win := st.ReadTailnet, ui.Current()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		s, _ := read(ctx)
		cancel()
		win.Post(func() {
			st.Net.Status.Set(s)
			st.Net.Reading.Set(false)
		})
	}()
}
