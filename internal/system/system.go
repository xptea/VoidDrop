// Package system is VoidDrop on the computer: starting at login, the
// settings kept between launches, updates, and the tray icon. It is the
// app.Platform main gives the state.
package system

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/clipstage"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

//go:embed tray.png
var trayIcon []byte

// Desktop is the computer VoidDrop runs on.
type Desktop struct {
	prefsPath  string
	legacyPath string
}

func New() *Desktop {
	home, err := os.UserHomeDir()
	if err != nil {
		home, err = os.UserConfigDir()
		if err != nil {
			home = os.TempDir()
		}
	}
	var legacy string
	if cfg, err := os.UserConfigDir(); err == nil {
		legacy = filepath.Join(cfg, "voiddrop", "settings.json")
	}
	return newDesktop(filepath.Join(home, ".VoidDrop", "settings.json"), legacy)
}

func newDesktop(prefsPath, legacyPath string) *Desktop {
	return &Desktop{prefsPath: prefsPath, legacyPath: legacyPath}
}

// LoadPrefs reads the settings kept, and reports whether this is the
// first launch, which has none. If settings exist only at the older
// config path, they are moved into ~/.VoidDrop/settings.json.
func (d *Desktop) LoadPrefs() (p app.Prefs, first bool) {
	data, err := os.ReadFile(d.prefsPath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return p, false
		}
		if d.legacyPath != "" && d.legacyPath != d.prefsPath {
			if old, lerr := os.ReadFile(d.legacyPath); lerr == nil {
				json.Unmarshal(old, &p)
				_ = d.SavePrefs(p)
				return p, false
			}
		}
		return p, true
	}
	json.Unmarshal(data, &p)
	return p, false
}

func (d *Desktop) SavePrefs(p app.Prefs) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(d.prefsPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "settings-*.json.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, d.prefsPath); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

func (d *Desktop) OpenAtLogin() bool            { return mygo.App.OpenAtLogin() }
func (d *Desktop) SetOpenAtLogin(on bool) error { return mygo.App.SetOpenAtLogin(on) }
func (d *Desktop) Version() string              { return mygo.App.Version() }
func (d *Desktop) OpenURL(url string) error     { return mygo.Shell.OpenExternal(url) }

func (d *Desktop) SetAppearance(mode app.ThemeMode) {
	switch mode {
	case app.ThemeLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	case app.ThemeDark:
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func (d *Desktop) CheckForUpdates() { updater.CheckForUpdates() }

// UseUpdates has VoidDrop check for updates in the background, a little
// after it starts and then once a day, and offer them in the update
// window. A build that can't update itself, as a development build or one
// a package manager installed, never checks.
func UseUpdates(st *app.State) {
	mygo.Use(updater.Plugin)
	updater.OnChange(func() {
		v := updater.AvailableVersion()
		st.Post(func() { st.Sys.NewVersion.Set(v) })
	})
	// The plugin's first check waits 10 seconds; VoidDrop looks sooner,
	// and shows the plugin's window for a version not skipped.
	mygo.App.WhenReady(func() {
		if !mygo.Updater.Enabled() {
			return
		}
		go func() {
			time.Sleep(updateFirstLook)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			up, err := mygo.Updater.Check(ctx)
			cancel()
			if err != nil || up == nil || up.Version == skippedVersion() {
				return
			}
			mygo.RunOnMain(updater.CheckForUpdates)
		}()
	})
}

// updateFirstLook is how soon after launch VoidDrop looks for an update.
const updateFirstLook = 2 * time.Second

// skippedVersion is the version the user chose to skip in the update
// window, which the plugin keeps in updater.json.
func skippedVersion() string {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(dir, "updater.json"))
	if err != nil {
		return ""
	}
	var s struct {
		SkippedVersion string `json:"skippedVersion"`
	}
	json.Unmarshal(data, &s)
	return s.SkippedVersion
}

// FirstLaunch sets up a new install: it starts at login from now on. A
// development build doesn't, as it would start the build's temporary
// program.
func (d *Desktop) FirstLaunch() {
	if mygo.IsDev() {
		return
	}
	if err := mygo.App.SetOpenAtLogin(true); err != nil {
		log.Print("start at login: ", err)
	}
}

// FixDevIcon gives a development build on Linux its icon in the dock. The
// desktop entry `mygo dev` writes for it names the icon beside the
// program, <program>.png, which its own build step then deletes; this
// puts it back, from the icon it does keep there, before any window shows.
func FixDevIcon() {
	if runtime.GOOS != "linux" || !mygo.IsDev() {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	want := exe + ".png"
	if _, err := os.Stat(want); err == nil {
		return
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "icon.png"))
	if err != nil {
		return
	}
	if err := os.WriteFile(want, data, 0o644); err != nil {
		log.Print("dev icon: ", err)
	}
}

// AddTray puts VoidDrop's icon in the tray, whose menu opens the window
// or quits. It reports whether the desktop took it.
func AddTray(st *app.State) bool {
	open := func(*mygo.MenuItem, *mygo.Window) {
		if st.Win != nil {
			st.Win.Show()
			st.Win.Focus()
		}
	}
	_, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "voiddrop",
		Icon:           trayIcon,
		IconIsTemplate: false, // in its colors, as the app icon
		ToolTip:        "VoidDrop",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			{Label: "Open VoidDrop", Click: open},
			{Label: "Quick Paste", Click: func(*mygo.MenuItem, *mygo.Window) {
				if st.Quick.OpenPopup != nil {
					st.Quick.OpenPopup()
				}
			}},
			mygo.Separator(),
			{Label: "Quit VoidDrop", Role: mygo.RoleQuit},
		}),
	})
	if err != nil {
		log.Print("tray: ", err)
		return false
	}
	return true
}

// StartReceiver takes sends from the tailnet into this computer, as the
// state's trust says, until VoidDrop quits.
func StartReceiver(st *app.State, stage *clipstage.Stager, known []receiver.Known) *receiver.Server {
	home, _ := mygo.App.Path(mygo.PathHome)
	downloads, err := mygo.App.Path(mygo.PathDownloads)
	if err != nil {
		downloads = filepath.Join(home, "Downloads")
	}
	host, _ := os.Hostname()
	trust := receiver.NewTrust(known)
	st.UseTrust(trust)
	srv := &receiver.Server{
		WhoIs: tailnet.WhoIs, Trust: trust, Ask: st.AskToReceive,
		Home: home, Downloads: downloads,
		Stage: stage, Clip: clipboard{},
		Received: notifyReceived,
		Name:     host, OS: runtime.GOOS,
	}
	srv.SetReceiving(st.Net.Receiving.Peek())
	st.Receiver = srv
	go srv.Run(context.Background(), tailnet.Read)
	return srv
}

// notifyReceived tells of what came in; a click shows it. It doesn't wait
// for the notification: the receiver calls it before it answers the
// sender, and a main thread that was slow to show it, or never did, left
// the send stuck though all of it had come.
func notifyReceived(r receiver.Receipt) {
	from := model.PrettyHost(r.From.Name)
	n := len(r.Paths)
	title, body := from+" sent you "+plural(n, r.Kind), "In "+filepath.Base(filepath.Dir(firstOr(r.Paths)))
	switch {
	case n == 0:
		title, body = from+" sent you "+what(r.Kind), "On your clipboard"
	case r.Clip:
		body += ", and on your clipboard"
	}
	go mygo.RunOnMain(func() {
		note := mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body, Group: "received"})
		if n > 0 {
			first := r.Paths[0]
			note.OnClick(func() { mygo.Shell.ShowItemInFolder(first) })
		}
		if err := note.Show(); err != nil {
			log.Print("notify: ", err)
		}
	})
}

func firstOr(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

func what(kind string) string {
	switch kind {
	case "text":
		return "text"
	case "image":
		return "an image"
	}
	return "files"
}

func plural(n int, kind string) string {
	switch {
	case kind == "text":
		return "text"
	case kind == "image":
		return "an image"
	case n == 1:
		return "1 item"
	}
	return fmt.Sprintf("%d items", n)
}

// StartClipStage readies receiving files "clipboard only": it clears the
// batches a past run left, and each batch as the clipboard stops offering
// it. The receiver stages into what it returns.
func StartClipStage() *clipstage.Stager {
	s := &clipstage.Stager{Dir: clipstage.DefaultDir(), Clip: clipboard{}}
	s.Sweep(24 * time.Hour)
	mygo.Clipboard.OnChanged(s.ClipboardChanged)
	return s
}
