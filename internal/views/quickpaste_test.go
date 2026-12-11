package views

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/model"
)

// startQuick uses the smaller panel size placed by macOS and Windows.
func startQuick(t *testing.T) (*app.State, *ui.Tester) {
	t.Helper()
	st := app.New()
	return st, ui.NewTester(QuickPopup(st), QuickPopupW, QuickPopupH)
}

// quickPaste presses the global shortcut: the popup, made for it, opens
// Quick Paste as it starts.
func quickPaste(tt *ui.Tester, st *app.State) {
	st.Quick.Ask()
	st.Quick.Post(func() {
		if st.Quick.TakeAsk() {
			st.StartQuickPaste()
		}
	})
	tt.Advance(100 * time.Millisecond)
}

func TestQuickPasteSendsOnClick(t *testing.T) {
	st, tt := startQuick(t)
	// Something already waits on the main window's stack, for the desktop.
	pic := filepath.Join(t.TempDir(), "hero.png")
	writePNG(t, pic)
	st.AddPaths([]string{pic})
	desktop := st.Target.Peek()
	st.Dest.Set(app.ToFolder)
	st.Folder.Set("Home/Pictures")
	st.ClipOnly.Set(true)

	tt.SetClipboard("hello from quick paste")
	quickPaste(tt, st)
	shot(t, tt, "quickpaste-in")
	tt.Advance(700 * time.Millisecond)
	shot(t, tt, "quickpaste")
	if !st.Quick.Open.Peek() || !st.Quick.Shown.Peek() {
		t.Fatal("Quick Paste didn't open")
	}
	if its := st.Items.Peek(); len(its) != 1 || its[0].Text != "hello from quick paste" {
		t.Fatalf("pasted %v, want the clipboard's text alone", its)
	}
	if _, ok := tt.Find("Send to Old Thinkpad"); ok {
		t.Error("an offline device shows in Quick Paste")
	}

	click(t, tt, "Send to Seth Laptop")
	if st.Phase.Peek() != app.Sending || st.Target.Peek().PeekName() != "Seth Laptop" {
		t.Fatalf("click didn't send to the laptop: phase %v, target %q", st.Phase.Peek(), st.Target.Peek().PeekName())
	}
	// Only the popup is drawing. Progress must not need a main-window frame.
	tt.Advance(2 * time.Second)
	if p := st.Progress.Peek(); p <= 0 || p >= 1 || tt.HasText("Starting…") {
		t.Fatalf("demo stalled at %.1f%%: %q", p*100, tt.Texts())
	}
	shot(t, tt, "quickpaste-sending")
	tt.Advance(4 * time.Second)
	if st.Phase.Peek() != app.Sent || st.Progress.Peek() != 1 {
		t.Fatalf("demo did not finish: phase %v progress %v", st.Phase.Peek(), st.Progress.Peek())
	}
	tt.Advance(2 * time.Second)
	if st.Quick.Open.Peek() || st.Quick.Shown.Peek() {
		t.Fatal("Quick Paste stays open after the send")
	}
	if its := st.Items.Peek(); len(its) != 1 || its[0].Name != "hero.png" {
		t.Errorf("stack after Quick Paste %v, want the image from before", its)
	}
	if st.Target.Peek() != desktop {
		t.Errorf("target %q after Quick Paste, want the desktop back", st.Target.Peek().PeekName())
	}
	if st.Dest.Peek() != app.ToFolder || st.Folder.Peek() != "Home/Pictures" || !st.ClipOnly.Peek() {
		t.Error("Quick Paste changed the main window's send options")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("static effects at %v", e)
	}
}

func TestQuickPasteFailureAfterDismissal(t *testing.T) {
	st, tt := startQuick(t)
	st.Add(model.TextItemOf(42, "main window"))
	tt.SetClipboard("popup")
	quickPaste(tt, st)
	tt.Advance(time.Second)
	click(t, tt, "Send to Seth Laptop")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.Phase.Peek() != app.Sending || st.Quick.Shown.Peek() {
		t.Fatal("expected the send to continue in the background")
	}
	st.SendFailed(st.Target.Peek(), context.Canceled)
	if st.Quick.Open.Peek() || st.Phase.Peek() != app.Idle {
		t.Fatal("dismissed popup still owns the stack after a failed send")
	}
	if items := st.Items.Peek(); len(items) != 1 || items[0].Text != "main window" {
		t.Errorf("main window items after failure: %v", items)
	}
	if st.Status.Peek() != "Stopped sending" {
		t.Errorf("lost send failure: %q", st.Status.Peek())
	}
}

func TestQuickPasteReopenDuringSend(t *testing.T) {
	st, tt := startQuick(t)
	st.Add(model.TextItemOf(42, "main window"))
	tt.SetClipboard("popup")
	quickPaste(tt, st)
	tt.Advance(time.Second)
	click(t, tt, "Send to Seth Laptop")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.Close()

	// A second shortcut builds a fresh window while the first send still
	// owns the stack. Its initial offscreen position isn't a dismissal.
	st.Quick.Ask()
	reopened := ui.NewTester(QuickPopup(st), QuickPopupW, QuickPopupH)
	defer reopened.Close()
	reopened.Advance(time.Second)
	if !st.Quick.Shown.Peek() || st.Phase.Peek() != app.Sending || !reopened.HasText("Sending to Seth Laptop") {
		t.Fatalf("reopened popup lost the send: %q", reopened.Texts())
	}
	st.FinishSend()
	reopened.Advance(3 * time.Second)
	if st.Quick.Open.Peek() || st.Phase.Peek() != app.Idle {
		t.Fatal("reopened popup did not finish and close")
	}
	if items := st.Items.Peek(); len(items) != 1 || items[0].Text != "main window" {
		t.Errorf("main window items after reopening: %v", items)
	}
}

func TestQuickPasteMountKeepsPendingStack(t *testing.T) {
	st := app.New()
	st.Quick.Open.Set(true)
	st.Add(model.TextItemOf(1, "pending"))
	st.Quick.Ask()
	tt := ui.NewTester(QuickPopup(st), QuickPopupW, QuickPopupH)
	defer tt.Close()
	tt.Advance(time.Second)
	if !st.Quick.Shown.Peek() || !tt.HasText("pending") {
		t.Fatalf("mount dismissed the pending stack: %q", tt.Texts())
	}
}

func TestQuickPasteClickOffSlidesAway(t *testing.T) {
	st, tt := startQuick(t)
	tt.SetClipboard("never mind")
	quickPaste(tt, st)
	tt.Advance(700 * time.Millisecond)
	// Off the card, in the window's corner.
	tt.ClickAt(ui.Point{X: 6, Y: 6})
	tt.Advance(120 * time.Millisecond)
	shot(t, tt, "quickpaste-out")
	if st.Quick.Shown.Peek() {
		t.Fatal("a click off the card didn't dismiss it")
	}
	if !st.Quick.Open.Peek() {
		t.Error("Quick Paste closed before the card slid away")
	}
	tt.Advance(time.Second)
	if st.Quick.Open.Peek() || len(st.Items.Peek()) != 0 {
		t.Fatalf("after sliding away: open %v, items %v", st.Quick.Open.Peek(), st.Items.Peek())
	}
}

func TestQuickPasteEscape(t *testing.T) {
	st, tt := startQuick(t)
	tt.SetClipboard("never mind")
	quickPaste(tt, st)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if st.Quick.Open.Peek() {
		t.Fatal("Escape didn't close Quick Paste")
	}
}

func TestQuickPasteImageSnapshot(t *testing.T) {
	st, tt := startQuick(t)
	path := filepath.Join(t.TempDir(), "picture.png")
	writePNG(t, path)
	png, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
	quickPaste(tt, st)
	tt.SetClipboard("new copy")
	tt.Advance(time.Second)
	items := st.Items.Peek()
	if len(items) != 1 || items[0].Preview == nil || items[0].Path != "" {
		t.Fatal("expected one image preview without a temporary file")
	}
	if data, err := items[0].ImageBytes(); err != nil || !bytes.Equal(data, png) {
		t.Error("original pixels changed with the clipboard")
	}
	shot(t, tt, "quickpaste-image")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if len(st.Items.Peek()) != 0 {
		t.Error("dismissed image stayed on the stack")
	}
}

// The clipboard may read empty until the desktop gives the popup the
// keyboard: the paste is tried again until something is there, and only
// the last try says there is nothing.
func TestQuickPasteTriesUntilTheClipboardIsThere(t *testing.T) {
	st, tt := startQuick(t)
	quickPaste(tt, st)
	if len(st.Items.Peek()) != 0 || st.Status.Peek() != "" {
		t.Fatalf("before the clipboard came: items %v, status %q", st.Items.Peek(), st.Status.Peek())
	}
	tt.SetClipboard("there at last")
	st.Quick.Post(func() { st.QuickPasteTry(false) })
	tt.Advance(100 * time.Millisecond)
	if its := st.Items.Peek(); len(its) != 1 || its[0].Text != "there at last" {
		t.Fatalf("items %v, want the clipboard's text", its)
	}
	// Later tries paste nothing more.
	st.Quick.Post(func() { st.QuickPasteTry(true) })
	tt.Advance(100 * time.Millisecond)
	if n := len(st.Items.Peek()); n != 1 {
		t.Errorf("%d items after another try, want 1", n)
	}
}

func TestQuickPasteNothingToPaste(t *testing.T) {
	st, tt := startQuick(t)
	quickPaste(tt, st)
	st.Quick.Post(func() { st.QuickPasteTry(true) })
	tt.Advance(300 * time.Millisecond)
	if st.Status.Peek() == "" || !tt.HasText(st.Status.Peek()) {
		t.Errorf("the last try says nothing: status %q, texts %q", st.Status.Peek(), tt.Texts())
	}
}

func TestQuickPasteTitleAndPlainTiles(t *testing.T) {
	st, tt := startQuick(t)
	tt.SetClipboard("x")
	quickPaste(tt, st)
	tt.Advance(700 * time.Millisecond)
	if slices.Contains(tt.Texts(), "Quick Paste") || !tt.HasText("VoidDrop") {
		t.Errorf("want only VoidDrop in the title: texts %q", tt.Texts())
	}
	if tt.HasText(st.Quick.Keys.Peek().String()) {
		t.Error("the card shows its shortcut")
	}
}

func TestQuickPasteShortcutDefaults(t *testing.T) {
	st := app.New()
	want := ui.Super | ui.Shift
	if runtime.GOOS == "darwin" {
		want = ui.Ctrl | ui.Shift
	}
	if k := st.Quick.Keys.Peek(); k.Key != ui.KeyZ || k.Mods != want {
		t.Errorf("default shortcut %s, want %s", k, ui.ShortcutText(want, ui.KeyZ))
	}
	if p := ui.Untrack(st.QuickPastePrefs); p.Keys != "" {
		t.Errorf("default saved as custom keys %q", p.Keys)
	}
	st.UseQuickPastePrefs(&app.QuickPastePrefs{Keys: "Ctrl+Shift+K"})
	if k := st.Quick.Keys.Peek(); k.Key != ui.KeyK || k.Mods != ui.Ctrl|ui.Shift {
		t.Errorf("custom shortcut replaced with %s", k)
	}
}

// Quick Paste always sends to the other computer's clipboard alone, and
// offers no server, which has none.
func TestQuickPasteSendsToTheClipboard(t *testing.T) {
	st, tt := startQuick(t)
	st.Clipboard.TextOnly.Set(false) // the main window would save it
	st.Devices.Set(append(slices.Clone(st.Devices.Peek()),
		model.NewDevice("nas", "100.90.1.2", model.Server, model.Linux, true)))
	tt.SetClipboard("to the clipboard")
	quickPaste(tt, st)
	tt.Advance(500 * time.Millisecond)
	if _, ok := tt.Find("Send to Nas"); ok {
		t.Error("Quick Paste offers a server")
	}
	click(t, tt, "Send to Seth Laptop")
	if !ui.Untrack(st.ToClipboard) {
		t.Error("Quick Paste sent to the disk, not the clipboard")
	}
}

func TestQuickPasteSettings(t *testing.T) {
	st, tt := start(t)
	st.SettingsOpen.Set(true)
	st.SettingsPage.Set(4)
	tt.Advance(300 * time.Millisecond)
	shot(t, tt, "settings-quick-paste")
	if !tt.HasText("Open Quick Paste with a shortcut") || tt.HasText("Send to the clipboard only") {
		t.Fatalf("no Quick Paste settings: texts %q", tt.Texts())
	}
	click(t, tt, "Quick Paste")
	tt.Advance(300 * time.Millisecond)
	if st.Quick.Enabled.Peek() || st.Quick.Accelerator() != "" {
		t.Errorf("Quick Paste still on after its switch: %q", st.Quick.Accelerator())
	}
	if p := ui.Untrack(st.QuickPastePrefs); !p.Off {
		t.Errorf("prefs %+v, want it off", p)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}

func TestQuickPasteCloseButton(t *testing.T) {
	st, tt := startQuick(t)
	tt.SetClipboard("never mind")
	quickPaste(tt, st)
	tt.Advance(700 * time.Millisecond)
	click(t, tt, "Close Quick Paste")
	if st.Quick.Shown.Peek() {
		t.Fatal("the X didn't close the card")
	}
	tt.Advance(time.Second)
	if st.Quick.Open.Peek() {
		t.Error("Quick Paste still open after the card slid away")
	}
}

// A shortcut another app has says so in Settings, rather than doing
// nothing.
func TestQuickPasteShortcutTaken(t *testing.T) {
	st, tt := start(t)
	st.SettingsOpen.Set(true)
	st.SettingsPage.Set(4)
	tt.Advance(300 * time.Millisecond)
	st.Quick.KeysError.Set("Another app already uses Super+Shift+Z. Choose other keys.")
	tt.Advance(100 * time.Millisecond)
	shot(t, tt, "settings-quick-paste-taken")
	if !tt.HasText("Another app already uses Super+Shift+Z. Choose other keys.") {
		t.Errorf("Settings doesn't say the shortcut is taken: texts %q", tt.Texts())
	}
}
