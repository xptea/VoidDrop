package views

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// The views run without a window in tests, which click, drop and paste as
// a user would. VOIDDROP_SHOTS=dir saves screenshots there.

const winW, winH = 640, 620

func start(t *testing.T) (*app.State, *ui.Tester) {
	t.Helper()
	st := app.New()
	return st, ui.NewTester(Root(st), winW, winH)
}

func dropOn(t *testing.T, tt *ui.Tester, text string, paths ...string) {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("no %q, texts %q", text, tt.Texts())
	}
	if !tt.DropFiles(r.Center(), paths...) {
		t.Fatalf("drop on %q not taken", text)
	}
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("click %q: %v (texts %q)", name, err, tt.Texts())
	}
}

func shot(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("VOIDDROP_SHOTS")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, tt.Image())
}

func writePNG(t *testing.T, path string) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{uint8(40 + x*3), uint8(90 + y), 220, 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// finishSend lets the demo send play out, stopping midway for a picture.
func finishSend(t *testing.T, tt *ui.Tester, st *app.State, name string) {
	t.Helper()
	tt.Advance(800 * time.Millisecond)
	if st.Phase.Peek() != app.Sending {
		t.Fatalf("phase %v midway", st.Phase.Peek())
	}
	if p := st.Progress.Peek(); p <= 0 || p >= 1 {
		t.Errorf("progress %v midway", p)
	}
	shot(t, tt, name+"-sending")
	for i := 0; i < 100 && st.Phase.Peek() == app.Sending; i++ {
		tt.Advance(50 * time.Millisecond)
	}
	if st.Phase.Peek() != app.Sent {
		t.Fatalf("phase %v after the send", st.Phase.Peek())
	}
	tt.Advance(250 * time.Millisecond)
	shot(t, tt, name+"-burst")
	tt.Advance(700 * time.Millisecond)
	shot(t, tt, name+"-sent")
	tt.Advance(3 * time.Second)
	if st.Phase.Peek() != app.Idle {
		t.Errorf("phase %v long after the send", st.Phase.Peek())
	}
}

func TestDropStacksAndSendsToFolder(t *testing.T) {
	st, tt := start(t)
	dir := t.TempDir()
	pic := filepath.Join(dir, "hero.png")
	writePNG(t, pic)

	dropOn(t, tt, "Drop files for Seth Desktop", pic, dir)
	items := st.Items.Peek()
	if len(items) != 2 || items[0].Kind != model.ImageItem || items[1].Kind != model.FolderItem {
		t.Fatalf("items after a drop: %+v", items)
	}
	if items[0].Preview == nil || !items[0].HasTint {
		t.Error("the image has no preview or tint")
	}
	if st.Picker.Open.Peek() {
		t.Error("a drop opened the folder picker")
	}
	tt.Advance(time.Second)
	if !tt.HasText("2") {
		t.Errorf("no count badge, texts %q", tt.Texts())
	}
	shot(t, tt, "stack")

	click(t, tt, "Choose folder")
	if !st.Picker.Open.Peek() {
		t.Fatal("the folder picker didn't open")
	}
	click(t, tt, "Pictures")
	click(t, tt, "Use this folder")
	if st.Picker.Open.Peek() || st.Folder.Peek() != "Home/Pictures" {
		t.Fatalf("after choosing: open %v, folder %q", st.Picker.Open.Peek(), st.Folder.Peek())
	}
	click(t, tt, "Send to Seth Desktop")
	finishSend(t, tt, st, "send")
	if got := st.SentTo.Peek(); !strings.Contains(got, "Sent 2 items to Seth Desktop: ~/Pictures, 1 on its clipboard") {
		t.Errorf("sent %q", got)
	}
	if tt.HasText("Sent 2 items") {
		t.Error("the sent message stays after the send")
	}
	if len(st.Items.Peek()) != 0 {
		t.Error("items left after sending")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}

func TestClickImageViewsItBig(t *testing.T) {
	st, tt := start(t)
	dir := t.TempDir()
	pic := filepath.Join(dir, "hero.png")
	writePNG(t, pic)
	dropOn(t, tt, "Drop files for Seth Desktop", pic, "/tmp/notes.pdf")
	tt.Advance(time.Second)
	if _, ok := tt.Find("View notes.pdf"); ok {
		t.Error("a file that isn't a picture opens in the viewer")
	}
	// Fan the stack so the picture's card is under the pointer.
	tt.Hover("View hero.png")
	tt.Advance(time.Second)
	shot(t, tt, "hover")
	click(t, tt, "View hero.png")
	tt.Advance(500 * time.Millisecond)
	if !st.ViewerOpen.Peek() {
		t.Fatal("clicking the picture didn't open the viewer")
	}
	shot(t, tt, "viewer")
	click(t, tt, "Close")
	if st.ViewerOpen.Peek() {
		t.Error("Close didn't close the viewer")
	}
	if len(st.Items.Peek()) != 2 {
		t.Error("viewing took an item off")
	}
}

func TestFirstCardDropsIn(t *testing.T) {
	_, tt := start(t)
	dir := t.TempDir()
	pic := filepath.Join(dir, "hero.png")
	writePNG(t, pic)
	dropOn(t, tt, "Drop files for Seth Desktop", pic)
	tt.Frame()
	if !tt.Animating() {
		t.Error("the first card didn't animate in")
	}
	tt.Advance(60 * time.Millisecond)
	shot(t, tt, "first-drop")
}

func TestClipboardOnly(t *testing.T) {
	st, tt := start(t)
	tt.SetClipboard("https://mygo.run/docs")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(time.Second)
	click(t, tt, "Clipboard only")
	if !st.ToClipboard() {
		t.Fatalf("clipboard only: %q", tt.Texts())
	}
	shot(t, tt, "clip-only")
	click(t, tt, "Send to Seth Desktop")
	tt.Advance(800 * time.Millisecond)
	for i := 0; i < 100 && st.Phase.Peek() == app.Sending; i++ {
		tt.Advance(50 * time.Millisecond)
	}
	if got := st.SentTo.Peek(); got != "Put 1 item on Seth Desktop's clipboard" {
		t.Errorf("sent %q", got)
	}
	if st.ClipOnly.Peek() {
		t.Error("clipboard only stayed on after the send")
	}

	// A file can go clipboard only too: it lands hidden and pastes as cut.
	tt.Advance(3 * time.Second)
	dropOn(t, tt, "Drop files for Seth Desktop", "/tmp/notes.pdf")
	tt.Advance(time.Second)
	if _, ok := tt.Find("Clipboard only"); !ok {
		t.Error("clipboard only not offered for a file")
	}
}

func TestPickerPathBarNewFolderAndRename(t *testing.T) {
	st, tt := start(t)
	p := &st.Picker
	dropOn(t, tt, "Drop files for Seth Desktop", "/tmp/notes.pdf")
	click(t, tt, "Choose folder")

	p.PathText.Set("/home/someone/Projects/game/")
	click(t, tt, "Folder path")
	tt.Key(0, ui.KeyEnter)
	if p.Pick.Peek() != "Home/Projects/game" {
		t.Fatalf("pasted path went to %q", p.Pick.Peek())
	}

	p.PathText.Set("~/Nope")
	click(t, tt, "Folder path")
	tt.Key(0, ui.KeyEnter)
	if !strings.Contains(p.Err.Peek(), "no folder at ~/Nope") {
		t.Errorf("error %q", p.Err.Peek())
	}

	st.NewFolder("Home/Projects/game")
	if p.Renaming.Peek() != "Home/Projects/game/New folder" {
		t.Fatalf("renaming %q after a new folder", p.Renaming.Peek())
	}
	st.FinishRename("Home/Projects/game/New folder", "music")
	if model.FindFolder(p.Tree.Peek(), "Home/Projects/game/music") == nil || p.Pick.Peek() != "Home/Projects/game/music" {
		t.Errorf("rename: pick %q", p.Pick.Peek())
	}
	other := st.Devices.Peek()[0]
	other.SaveTo.Set("Home/Projects/game")
	st.Target.Peek().SaveTo.Set("Home/Projects/game")
	st.FinishRename("Home/Projects", "code")
	if other.SaveTo.Peek() != "Home/Projects/game" || st.Target.Peek().SaveTo.Peek() != "Home/code/game" {
		t.Error("rename must update the saved folder only on the selected device")
	}
	if model.FindFolder(p.Tree.Peek(), "Home/code/game/music") == nil {
		t.Error("renaming a folder didn't move what it holds")
	}
	st.FinishRename("Home/code", "Documents")
	if !strings.Contains(p.Err.Peek(), "already a folder") {
		t.Errorf("duplicate name error %q", p.Err.Peek())
	}
}

func TestRightClickMenuOnFolder(t *testing.T) {
	st, tt := start(t)
	dropOn(t, tt, "Drop files for Seth Desktop", "/tmp/notes.pdf")
	click(t, tt, "Choose folder")
	if err := tt.RightClick("Downloads"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("New folder"); err != nil {
		t.Fatal(err)
	}
	if st.Picker.Renaming.Peek() != "Home/Downloads/New folder" {
		t.Errorf("renaming %q after New folder", st.Picker.Renaming.Peek())
	}
}

func TestDoubleClickOpensFolder(t *testing.T) {
	st, tt := start(t)
	dropOn(t, tt, "Drop files for Seth Desktop", "/tmp/notes.pdf")
	before := st.Folder.Peek()
	click(t, tt, "Choose folder")
	r, ok := tt.Find("Documents")
	if !ok {
		t.Fatal("no Documents row")
	}
	tt.ClickCount(r.Center(), 1)
	tt.ClickCount(r.Center(), 2)
	if !st.Picker.Open.Peek() || st.Folder.Peek() != before {
		t.Errorf("a double click chose: open %v, folder %q", st.Picker.Open.Peek(), st.Folder.Peek())
	}
	if !st.Picker.Expanded.PeekHas("Home/Documents") {
		t.Errorf("a double click didn't open Documents: %v", st.Picker.Expanded.PeekKeys())
	}
}

func TestPhoneGetsDownloadsOnly(t *testing.T) {
	st, tt := start(t)
	st.Devices.Peek()[2].SaveTo.Set("Home/Pictures") // ignored: phones keep Downloads
	dropOn(t, tt, "Pixel 9", "/tmp/notes.pdf")
	if st.Target.Peek().Host != "pixel-9" {
		t.Fatalf("drop on the phone tile: target %s", st.Target.Peek().Host)
	}
	if tt.HasText("Lands in ~/Pictures") {
		t.Errorf("texts %q", tt.Texts())
	}
	_ = tt.Click("Choose folder")
	if st.Picker.Open.Peek() {
		t.Error("a phone opened the folder picker")
	}
}

func TestPasteTextAndRemove(t *testing.T) {
	st, tt := start(t)
	tt.SetClipboard("https://mygo.run/docs")
	tt.Key(ui.Cmd, ui.KeyV)
	if items := st.Items.Peek(); len(items) != 1 || items[0].Kind != model.TextItem {
		t.Fatalf("after pasting text: %v", items)
	}
	tt.Advance(time.Second)
	click(t, tt, "Remove “https://mygo.run/docs”")
	if len(st.Items.Peek()) != 0 {
		t.Error("item still there after Remove")
	}
}

func TestChoosingATileKeepsSizes(t *testing.T) {
	_, tt := start(t)
	names := []string{"Seth Laptop", "Seth Desktop", "Pixel 9", "Old Thinkpad"}
	before := map[string]ui.Rect{}
	for _, n := range names {
		before[n], _ = tt.Find(n)
	}
	click(t, tt, "Pixel 9")
	tt.Advance(time.Second)
	for _, n := range names {
		if r, _ := tt.Find(n); r != before[n] {
			t.Errorf("%s moved from %v to %v after choosing a tile", n, before[n], r)
		}
	}
}

func TestOfflineTileCantBeChosen(t *testing.T) {
	st, tt := start(t)
	_ = tt.Click("Old Thinkpad")
	if st.Target.Peek().Host == "old-thinkpad" {
		t.Error("clicking an offline device chose it")
	}
	r, _ := tt.Find("Old Thinkpad")
	tt.DropFiles(r.Center(), "/tmp/notes.pdf")
	if st.Target.Peek().Host == "old-thinkpad" || len(st.Items.Peek()) != 0 {
		t.Error("dropping on an offline device took the files")
	}
}

func TestSettingsDevices(t *testing.T) {
	st, tt := start(t)
	click(t, tt, "Settings")
	if !st.SettingsOpen.Peek() {
		t.Fatal("settings didn't open")
	}
	tt.Advance(time.Second)
	shot(t, tt, "settings-devices")
	devs := st.Devices.Peek()
	desk := devs[1]

	// Renaming reaches the send button.
	st.RenameDevice(desk, "Gaming PC")
	if !tt.HasText("Send to Gaming PC") {
		t.Errorf("rename didn't reach the send button: %q", tt.Texts())
	}

	// The name lines up with the host under it.
	name, _ := tt.Find("Gaming PC")
	host, _ := tt.Find(desk.Host)
	if name.X != host.X {
		t.Errorf("name at x %v, host at x %v", name.X, host.X)
	}

	// Dragging reorders the devices, and the row of tiles follows.
	st.MoveDevices([]int{3}, 0)
	if st.Devices.Peek()[0].Host != "old-thinkpad" {
		t.Errorf("order after a move: %v", st.Devices.Peek()[0].Host)
	}

	// The icon changes from its picker.
	click(t, tt, "Icon of "+desk.Host)
	tt.Advance(500 * time.Millisecond)
	shot(t, tt, "settings-icons")
	click(t, tt, "Laptop")
	if desk.Icon.Peek() != model.IconLaptop {
		t.Errorf("icon %v after choosing Laptop", desk.Icon.Peek())
	}

	// Hiding the target moves it; removing a device takes it away.
	click(t, tt, "Hide "+desk.Host)
	tt.Frame()
	if st.Target.Peek() == desk {
		t.Error("the hidden device is still the target")
	}
	click(t, tt, "Remove pixel-9")
	if n := len(st.Devices.Peek()); n != 3 {
		t.Errorf("%d devices after Remove", n)
	}

	click(t, tt, "Add a computer")
	tt.Focus("Tailscale name or address")
	tt.Type("100.64.0.9")
	click(t, tt, "Add")
	if n := len(st.Devices.Peek()); n != 4 {
		t.Errorf("%d devices after Add", n)
	}
	if msg := st.AddDevice("seth-laptop"); !strings.Contains(msg, "already here") {
		t.Errorf("adding a device twice: %q", msg)
	}
}

func TestDeviceSaveLocation(t *testing.T) {
	st, tt := start(t)
	desk := st.Devices.Peek()[1]
	click(t, tt, "Settings")
	tt.Advance(time.Second)

	click(t, tt, "Save location of seth-desktop")
	if st.SettingsOpen.Peek() || !st.Picker.Open.Peek() || st.Picker.ForDevice.Peek() != desk {
		t.Fatal("the save location didn't open the picker for the device")
	}
	if !tt.HasText("Where Seth Desktop saves") {
		t.Errorf("picker title: %q", tt.Texts())
	}
	click(t, tt, "Pictures")
	click(t, tt, "Use this folder")
	tt.Advance(time.Second)
	if desk.SaveTo.Peek() != "Home/Pictures" || !st.SettingsOpen.Peek() {
		t.Fatalf("save to %q, settings open %v", desk.SaveTo.Peek(), st.SettingsOpen.Peek())
	}
	if st.Folder.Peek() != "" {
		t.Error("choosing the device's folder chose this send's folder too")
	}
	if !tt.HasText("~/Pictures") || !tt.HasText("Lands in ~/Pictures") {
		t.Errorf("save location not shown: %q", tt.Texts())
	}
	shot(t, tt, "settings-devices")

	// Another device keeps its own.
	click(t, tt, "Close settings")
	click(t, tt, "Seth Laptop")
	if tt.HasText("Lands in ~/Pictures") {
		t.Errorf("the laptop took the desktop's folder: %q", tt.Texts())
	}

	// Phones and offline devices can't choose.
	click(t, tt, "Settings")
	_ = tt.Click("Save location of pixel-9")
	_ = tt.Click("Save location of old-thinkpad")
	if st.Picker.Open.Peek() {
		t.Error("a phone or an offline device opened the picker")
	}
}

func TestClipboardSwitches(t *testing.T) {
	st, tt := start(t)
	click(t, tt, "Settings")
	click(t, tt, "Sending")
	tt.Advance(time.Second)
	shot(t, tt, "settings-sending-clip")
	if st.Clipboard.Files.Peek() || !st.Clipboard.Images.Peek() {
		t.Error("clipboard switches start wrong")
	}
	click(t, tt, "Clipboard only by default")
	tt.Advance(time.Second)
	shot(t, tt, "settings-sending-clip")
	if !st.Clipboard.ImagesOnly.Peek() {
		t.Error("the sub-option didn't turn on")
	}
	click(t, tt, "Copy Files and archives to their clipboard")
	if !st.Clipboard.Files.Peek() {
		t.Error("the switch didn't turn on")
	}
	click(t, tt, "Close settings")

	// A pasted picture now starts as Clipboard only; a file with it doesn't.
	dir := t.TempDir()
	pic := filepath.Join(dir, "hero.png")
	writePNG(t, pic)
	dropOn(t, tt, "Drop files for Seth Desktop", pic)
	if !st.ClipOnly.Peek() {
		t.Error("an image didn't start as Clipboard only")
	}
	tt.Advance(time.Second)
	dropOn(t, tt, "Drop zone", "/tmp/notes.pdf")
	if st.ClipOnly.Peek() {
		t.Error("a file with it kept Clipboard only")
	}
}

func TestPrettyHost(t *testing.T) {
	if got := model.PrettyHost("seth-desktop"); got != "Seth Desktop" {
		t.Errorf("PrettyHost = %q", got)
	}
}

func TestSettingsKeepsItsHeight(t *testing.T) {
	_, tt := start(t)
	click(t, tt, "Settings")
	tt.Advance(time.Second)
	first, _ := tt.Find("Settings")
	for _, page := range []string{"This computer", "Sending", "System", "Devices"} {
		click(t, tt, page)
		tt.Advance(time.Second)
		shot(t, tt, "settings-"+strings.ToLower(page))
		if r, _ := tt.Find("Settings"); r != first {
			t.Errorf("on %s the dialog is %v, not %v", page, r, first)
		}
	}
}

func TestSystemPage(t *testing.T) {
	st, tt := start(t)
	click(t, tt, "Settings")
	click(t, tt, "System")
	tt.Advance(time.Second)
	if !tt.HasText("VoidDrop dev") {
		t.Errorf("no version: %q", tt.Texts())
	}
	if _, ok := tt.Find("Open the window"); ok {
		t.Error("the window option shows while start at login is off")
	}
	click(t, tt, "Start at login")
	tt.Advance(time.Second)
	click(t, tt, "Open the window")
	if !st.Sys.StartAtLogin.Peek() || !st.Sys.OpenWindow.Peek() {
		t.Error("the startup settings didn't turn on")
	}
	click(t, tt, "Check for updates")
	st.Sys.NewVersion.Set("0.2.0") // a background check found it
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("0.2.0 is out") || !tt.HasText("Update to 0.2.0") {
		t.Errorf("a newer version: %q", tt.Texts())
	}
	shot(t, tt, "settings-system")
}

func TestThisComputer(t *testing.T) {
	st, tt := start(t)
	st.ReadTailnet = func(context.Context) (tailnet.Status, error) {
		return tailnet.Status{State: tailnet.Running, HostName: "seth-desktop", OS: "linux",
			DNSName: "seth-desktop.tail1234.ts.net", IPv4: "100.82.0.4", Account: "seth@example.com"}, nil
	}
	click(t, tt, "Settings")
	click(t, tt, "This computer")
	for i := 0; i < 50 && !tt.HasText("100.82.0.4"); i++ {
		tt.Advance(20 * time.Millisecond)
	}
	tt.Advance(time.Second)
	for _, want := range []string{"Seth Desktop", "Connected to Tailscale", "100.82.0.4", "seth-desktop.tail1234.ts.net", "seth@example.com"} {
		if !tt.HasText(want) {
			t.Errorf("no %q: %q", want, tt.Texts())
		}
	}
	shot(t, tt, "settings-this-computer")
	click(t, tt, "Copy address")
	if got := tt.Clipboard(); got != "100.82.0.4" {
		t.Errorf("copied %q", got)
	}
	click(t, tt, "Receive from my devices")
	if st.Net.Receiving.Peek() {
		t.Error("receiving didn't turn off")
	}

	// Tailscale off: how to connect it.
	st.ReadTailnet = func(context.Context) (tailnet.Status, error) { return tailnet.Status{State: tailnet.Stopped}, nil }
	click(t, tt, "Refresh")
	for i := 0; i < 50 && !tt.HasText("Tailscale is off"); i++ {
		tt.Advance(20 * time.Millisecond)
	}
	tt.Advance(time.Second)
	instructions := "Open the Tailscale app and connect, then check again."
	if runtime.GOOS == "linux" {
		instructions = "sudo tailscale up"
	}
	if !tt.HasText("Tailscale is off") || !tt.HasText(instructions) {
		t.Errorf("stopped: %q", tt.Texts())
	}
	shot(t, tt, "settings-this-computer-off")
}

var alex = tailnet.Peer{ID: "nAlex", Name: "alex-laptop", UserID: 9, Login: "alex@example.com", OS: "windows"}

// asking asks about alex off the window's thread, as the receiver does,
// and waits for the dialog.
func asking(t *testing.T, st *app.State, tt *ui.Tester) chan error {
	t.Helper()
	res := make(chan error, 1)
	go func() {
		allow, err := st.AskToReceive(context.Background(), alex)
		if err == nil && !allow {
			err = errBlocked
		}
		res <- err
	}()
	for i := 0; i < 100 && !tt.HasText("Alex Laptop wants to send you files"); i++ {
		tt.Advance(20 * time.Millisecond)
	}
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Alex Laptop wants to send you files") || !tt.HasText("alex@example.com") {
		t.Fatalf("no ask: %q", tt.Texts())
	}
	return res
}

var errBlocked = &receiver.SendError{Status: 403, Msg: "blocked"}

func answered(t *testing.T, tt *ui.Tester, res chan error) error {
	t.Helper()
	for range 100 {
		select {
		case err := <-res:
			tt.Advance(500 * time.Millisecond)
			return err
		default:
			tt.Advance(20 * time.Millisecond)
		}
	}
	t.Fatal("no answer")
	return nil
}

func TestAskAllowBlockOrClose(t *testing.T) {
	st, tt := start(t)
	trust := receiver.NewTrust(nil)
	st.UseTrust(trust)

	res := asking(t, st, tt)
	shot(t, tt, "ask")
	click(t, tt, "Allow")
	if err := answered(t, tt, res); err != nil {
		t.Errorf("allow: %v", err)
	}
	if tt.HasText("Alex Laptop wants to send you files") {
		t.Error("the dialog stayed")
	}

	res = asking(t, st, tt)
	click(t, tt, "Block")
	if err := answered(t, tt, res); err != errBlocked {
		t.Errorf("block: %v", err)
	}

	res = asking(t, st, tt)
	tt.Key(0, ui.KeyEscape)
	if err := answered(t, tt, res); err != app.ErrNotAnswered {
		t.Errorf("closed: %v", err)
	}
}

func TestOtherDevicesForget(t *testing.T) {
	st, tt := start(t)
	st.ReadTailnet = func(context.Context) (tailnet.Status, error) {
		return tailnet.Status{State: tailnet.Running, HostName: "seth-desktop", IPv4: "100.82.0.4"}, nil
	}
	trust := receiver.NewTrust([]receiver.Known{
		{ID: "nAlex", Name: "alex-laptop", Login: "alex@example.com", Allowed: true},
		{ID: "nBob", Name: "bob-pc", Login: "bob@example.com"},
	})
	st.UseTrust(trust)
	click(t, tt, "Settings")
	click(t, tt, "This computer")
	for i := 0; i < 50 && !tt.HasText("Bob Pc"); i++ {
		tt.Advance(20 * time.Millisecond)
	}
	tt.Advance(time.Second)
	for _, want := range []string{"Other people's devices", "Alex Laptop", "Allowed", "Bob Pc", "Blocked"} {
		if !tt.HasText(want) {
			t.Errorf("no %q: %q", want, tt.Texts())
		}
	}
	shot(t, tt, "settings-other-devices")
	r, _ := tt.Find("Alex Laptop")
	tt.Scroll(r.Center(), 0, 200)
	tt.Advance(time.Second)
	shot(t, tt, "settings-other-devices-scrolled")
	click(t, tt, "Forget bob-pc")
	tt.Advance(time.Second)
	if tt.HasText("Bob Pc") || len(trust.List()) != 1 {
		t.Errorf("bob not forgotten: %q %+v", tt.Texts(), trust.List())
	}
}

func TestWholeLineToggles(t *testing.T) {
	st, tt := start(t)
	click(t, tt, "Settings")
	click(t, tt, "Sending")
	tt.Advance(time.Second)
	c := st.Clipboard
	// The name on the line flips it; so does the switch, once.
	r, ok := tt.Find("Folders")
	if !ok {
		t.Fatalf("no Folders: %q", tt.Texts())
	}
	tt.ClickAt(r.Center())
	tt.Advance(time.Second)
	if !c.Folders.Peek() {
		t.Fatal("clicking the name didn't turn Folders on")
	}
	// Its sub-option shows as a switch, and its line flips it.
	r, ok = tt.Find("Folders: clipboard only by default")
	if !ok {
		t.Fatalf("no sub-option: %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	if !c.FoldersOnly.Peek() {
		t.Error("clicking the sub-option's line didn't turn it on")
	}
	shot(t, tt, "settings-sending-switches")
	sw, _ := tt.Find("Copy Folders to their clipboard")
	tt.ClickAt(ui.Point{X: sw.X + sw.W - 25, Y: sw.Y + sw.H/2})
	tt.Advance(time.Second)
	if c.Folders.Peek() {
		t.Error("clicking the switch didn't turn Folders off, or flipped it twice")
	}
}

func TestAppearance(t *testing.T) {
	st, tt := start(t)
	click(t, tt, "Settings")
	click(t, tt, "Appearance")
	tt.Advance(time.Second)
	if st.Look.Mode.Peek() != app.ThemeSystem || st.Look.Accent.Peek() != "pink" {
		t.Fatalf("defaults: %v %v", st.Look.Mode.Peek(), st.Look.Accent.Peek())
	}
	shot(t, tt, "settings-appearance")
	click(t, tt, "Light theme")
	click(t, tt, "Blue accent")
	tt.Advance(time.Second)
	if st.Look.Mode.Peek() != app.ThemeLight || st.Look.Accent.Peek() != "blue" {
		t.Errorf("chose: %v %v", st.Look.Mode.Peek(), st.Look.Accent.Peek())
	}
	shot(t, tt, "settings-appearance-light")
	click(t, tt, "Close settings")
	tt.Advance(time.Second)
	shot(t, tt, "main-light-blue")
	click(t, tt, "Settings")
	click(t, tt, "Appearance")
	click(t, tt, "Dark theme")
	click(t, tt, "Pink accent")
	tt.Advance(time.Second)
	if st.Look.Mode.Peek() != app.ThemeDark || st.Look.Accent.Peek() != "pink" {
		t.Errorf("chose: %v %v", st.Look.Mode.Peek(), st.Look.Accent.Peek())
	}
}

func TestHoverSendToCancel(t *testing.T) {
	st, tt := start(t)
	dropOn(t, tt, "Drop files for Seth Desktop", "/tmp/notes.pdf", "/tmp/plan.key")
	tt.Advance(800 * time.Millisecond)
	click(t, tt, "Send to Seth Desktop")
	tt.Advance(2 * time.Second)
	tt.Hover("Seth Laptop") // off Send
	tt.Advance(100 * time.Millisecond)
	all := func() string { return strings.Join(tt.Texts(), "\n") }
	if !strings.Contains(all(), "About ") || strings.Contains(all(), "/s") {
		t.Errorf("not just the time left while sending: %q", tt.Texts())
	}
	shot(t, tt, "send-time-left")
	// The time left says more under the pointer.
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "About ") {
			tt.Hover(text)
		}
	}
	tt.Advance(100 * time.Millisecond)
	if !strings.Contains(all(), "/s · ") {
		t.Errorf("hovering the time left: %q", tt.Texts())
	}
	shot(t, tt, "send-details")
	tt.Hover("Cancel sending")
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("Cancel") || strings.Contains(all(), "/s · ") {
		t.Errorf("hovering Send while sending: %q", tt.Texts())
	}
	shot(t, tt, "send-cancel")
	click(t, tt, "Cancel sending")
	tt.Advance(100 * time.Millisecond)
	if st.Phase.Peek() != app.Idle || len(st.Items.Peek()) != 2 || st.Status.Peek() != "Stopped sending" {
		t.Errorf("after cancel: phase %v, %d items, status %q", st.Phase.Peek(), len(st.Items.Peek()), st.Status.Peek())
	}
	tt.Advance(15 * time.Second)
	if st.Phase.Peek() != app.Idle || len(st.Items.Peek()) != 2 {
		t.Errorf("the demo send finished after cancel: phase %v, %d items", st.Phase.Peek(), len(st.Items.Peek()))
	}
}

func TestSettingsSideOfControls(t *testing.T) {
	_, tt := start(t)
	settingsX := func() float32 {
		r, ok := tt.Find("Settings")
		if !ok {
			t.Fatal("no Settings button")
		}
		return r.Center().X
	}
	tt.SetTitleBar(ui.TitleBar{Height: 44, Right: 110, Bottom: 44})
	tt.Advance(50 * time.Millisecond)
	if x := settingsX(); x > winW/2 {
		t.Errorf("controls on the right, Settings at x %v", x)
	}
	shot(t, tt, "titlebar-linux")
	tt.SetTitleBar(ui.TitleBar{Height: 28, Left: 78, Bottom: 28})
	tt.Advance(50 * time.Millisecond)
	if x := settingsX(); x < winW/2 {
		t.Errorf("traffic lights on the left, Settings at x %v", x)
	}
	shot(t, tt, "titlebar-mac")
}

func TestWheelTurnsTheStack(t *testing.T) {
	_, tt := start(t)
	var paths []string
	for _, ext := range []string{"pdf", "key", "zip", "mp3", "doc", "csv", "psd"} {
		paths = append(paths, "/tmp/f."+ext)
	}
	dropOn(t, tt, "Drop files for Seth Desktop", paths...)
	tt.Advance(time.Second)
	if tt.HasText("PDF") || !tt.HasText("PSD") || !tt.HasText("Scroll to see all 7") {
		t.Fatalf("the newest five, and the hint: %q", tt.Texts())
	}
	r, ok := tt.Find("PSD")
	if !ok {
		t.Fatal("no PSD card")
	}
	tt.Hover("PSD")
	tt.Advance(500 * time.Millisecond)
	tt.Scroll(r.Center(), 0, -40)
	tt.Advance(80 * time.Millisecond)
	shot(t, tt, "wheel-turning")
	tt.Scroll(r.Center(), 0, -40)
	tt.Scroll(r.Center(), 0, -40) // past the oldest: stays
	tt.Advance(time.Second)
	shot(t, tt, "wheel-turned")
	if !tt.HasText("PDF") || !tt.HasText("KEY") || tt.HasText("CSV") || tt.HasText("PSD") {
		t.Errorf("turned back two: %q", tt.Texts())
	}
	tt.Scroll(r.Center(), 0, 40)
	tt.Advance(time.Second)
	if tt.HasText("PDF") || !tt.HasText("CSV") {
		t.Errorf("turned forward one: %q", tt.Texts())
	}
}

func TestTailscaleSetupAndNoDevices(t *testing.T) {
	st, tt := start(t)
	for _, c := range []struct {
		state tailnet.State
		title string
	}{
		{tailnet.NotInstalled, "Tailscale isn't installed"},
		{tailnet.Stopped, "Tailscale isn't running"},
		{tailnet.NeedsLogin, "Sign in to Tailscale"},
	} {
		st.Net.Status.Set(tailnet.Status{State: c.state})
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText(c.title) || tt.HasText("Seth Laptop") {
			t.Errorf("%v: %q", c.state, tt.Texts())
		}
		shot(t, tt, "setup-"+strings.ReplaceAll(strings.ToLower(c.title), " ", "-"))
	}
	if tt.HasText("Get Tailscale") {
		t.Error("Get Tailscale offered when it's installed")
	}
	st.Net.Status.Set(tailnet.Status{State: tailnet.Running})
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Seth Laptop") {
		t.Fatalf("running: %q", tt.Texts())
	}
	for _, d := range st.Devices.Peek() {
		d.Shown.Set(false)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("Your devices are all hidden") {
		t.Errorf("all hidden: %q", tt.Texts())
	}
	st.Devices.Set(nil)
	st.KeepTarget()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("No other devices yet") {
		t.Errorf("none: %q", tt.Texts())
	}
	shot(t, tt, "no-devices")
}

type fakePlatform struct {
	saved []app.Prefs
}

func (f *fakePlatform) OpenAtLogin() bool           { return false }
func (f *fakePlatform) SetOpenAtLogin(bool) error   { return nil }
func (f *fakePlatform) SavePrefs(p app.Prefs) error { f.saved = append(f.saved, p); return nil }
func (f *fakePlatform) Version() string             { return "test" }
func (f *fakePlatform) CheckForUpdates()            {}
func (f *fakePlatform) SetAppearance(app.ThemeMode) {}
func (f *fakePlatform) OpenURL(string) error        { return nil }

func TestRightClickDeviceTileRenameAndRefresh(t *testing.T) {
	st := app.New()
	fp := &fakePlatform{}
	st.Platform = fp
	st.UseDeviceSettings([]model.DeviceSettings{
		{ID: "nRas", Host: "ras-server", OS: "linux"},
		{ID: "nMac", Host: "seths-macbook-air", OS: "macOS"},
	}, nil)
	st.SyncPeers(7, []tailnet.Node{
		{ID: "nRas", Name: "ras-server", OS: "linux", IPv4: "100.64.0.1", Online: false, UserID: 7},
		{ID: "nMac", Name: "seths-macbook-air", OS: "macOS", IPv4: "100.64.0.2", Online: true, UserID: 7},
	}, map[string]bool{"nMac": true})

	rescans := 0
	st.Rescan = func() { rescans++ }
	tt := ui.NewTester(Root(st), winW, winH)
	tt.Advance(200 * time.Millisecond)

	// Right-click an offline device tile and rename it.
	if err := tt.RightClick("Ras Server"); err != nil {
		t.Fatalf("right-click offline tile: %v", err)
	}
	if err := tt.ChooseMenuItem("Rename"); err != nil {
		t.Fatalf("choose Rename: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Home Server")
	tt.Key(0, ui.KeyEnter)
	tt.Advance(100 * time.Millisecond)

	if got := st.Devices.Peek()[0].PeekName(); got != "Home Server" {
		t.Fatalf("offline device name = %q, want %q", got, "Home Server")
	}
	if len(fp.saved) == 0 || fp.saved[len(fp.saved)-1].Devices[0].Nick != "Home Server" {
		t.Errorf("rename not saved to prefs: %+v", fp.saved)
	}

	// Right-click the offline tile and press Escape to cancel a rename.
	if err := tt.RightClick("Home Server"); err != nil {
		t.Fatalf("right-click renamed tile: %v", err)
	}
	if err := tt.ChooseMenuItem("Rename"); err != nil {
		t.Fatalf("choose Rename again: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Ignored")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if got := st.Devices.Peek()[0].PeekName(); got != "Home Server" {
		t.Errorf("escape didn't cancel rename: got %q", got)
	}

	// Right-click the offline tile and refresh to check if it's online.
	if err := tt.RightClick("Home Server"); err != nil {
		t.Fatalf("right-click for refresh: %v", err)
	}
	if err := tt.ChooseMenuItem("Refresh"); err != nil {
		t.Fatalf("choose Refresh: %v", err)
	}
	tt.Advance(100 * time.Millisecond)
	if rescans != 1 {
		t.Fatalf("rescans = %d, want 1", rescans)
	}
	if !tt.HasText("Checking…") {
		t.Errorf("expected Checking… while refreshing, texts %q", tt.Texts())
	}

	// Peer answers online: Checking clears and the tile becomes selectable.
	st.SyncPeers(7, []tailnet.Node{
		{ID: "nRas", Name: "ras-server", OS: "linux", IPv4: "100.64.0.1", Online: true, UserID: 7},
		{ID: "nMac", Name: "seths-macbook-air", OS: "macOS", IPv4: "100.64.0.2", Online: true, UserID: 7},
	}, map[string]bool{"nRas": true, "nMac": true})
	tt.Advance(100 * time.Millisecond)
	if tt.HasText("Checking…") || !tt.HasText("Home Server") {
		t.Errorf("after sync: texts %q", tt.Texts())
	}
	click(t, tt, "Home Server")
	if st.Target.Peek().ID != "nRas" {
		t.Errorf("clicking newly online device didn't select it: target %q", st.Target.Peek().ID)
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}

func TestClipboardPrefsSavedAndRestored(t *testing.T) {
	st := app.New()
	fp := &fakePlatform{}
	st.Platform = fp
	tt := ui.NewTester(Root(st), winW, winH)

	click(t, tt, "Settings")
	click(t, tt, "Sending")
	tt.Advance(200 * time.Millisecond)
	click(t, tt, "Copy Files and archives to their clipboard")
	tt.Advance(200 * time.Millisecond)

	if len(fp.saved) == 0 {
		t.Fatal("expected SavePrefs after toggling clipboard setting")
	}
	last := fp.saved[len(fp.saved)-1]
	if last.Clipboard == nil || !last.Clipboard.Files || !last.Clipboard.Images {
		t.Fatalf("saved clipboard prefs = %+v", last.Clipboard)
	}

	st2 := app.New()
	st2.UseClipboard(last.Clipboard)
	if !st2.Clipboard.Files.Peek() || !st2.Clipboard.Images.Peek() {
		t.Errorf("UseClipboard didn't restore switches: files=%v images=%v", st2.Clipboard.Files.Peek(), st2.Clipboard.Images.Peek())
	}
}

func TestEnterSendsFiles(t *testing.T) {
	st, tt := start(t)

	// Enter with no items does nothing.
	tt.Key(0, ui.KeyEnter)
	if st.Phase.Peek() != app.Idle {
		t.Fatalf("Enter with no items started send: %v", st.Phase.Peek())
	}

	// Click a device tile (leaving focus on the tile), drop a file, press Enter -> sends.
	click(t, tt, "Seth Laptop")
	dropOn(t, tt, "Drop files for Seth Laptop", "/tmp/notes.pdf")
	tt.Advance(200 * time.Millisecond)

	// While a dialog is open, Enter does not send.
	st.SettingsOpen.Set(true)
	tt.Advance(100 * time.Millisecond)
	tt.Key(0, ui.KeyEnter)
	if st.Phase.Peek() != app.Idle {
		t.Fatalf("Enter while Settings open started send: %v", st.Phase.Peek())
	}
	st.SettingsOpen.Set(false)
	tt.Advance(100 * time.Millisecond)

	tt.Key(0, ui.KeyEnter)
	if st.Phase.Peek() != app.Sending {
		t.Fatalf("Enter with files didn't start sending: phase %v", st.Phase.Peek())
	}
	finishSend(t, tt, st, "enter-send")

	// Paste text without clicking a tile, then press Enter -> sends via window shortcut.
	tt.SetClipboard("hello")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyEnter)
	if st.Phase.Peek() != app.Sending {
		t.Fatalf("Enter after paste didn't start sending: phase %v", st.Phase.Peek())
	}
}
