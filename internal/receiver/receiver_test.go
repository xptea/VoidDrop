package receiver

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"

	"github.com/xptea/voiddrop/internal/clipstage"
	"github.com/xptea/voiddrop/internal/tailnet"
)

const self = 7

var (
	myLaptop = tailnet.Peer{ID: "nMine", Name: "seth-laptop", UserID: self, Login: "seth@example.com"}
	alex     = tailnet.Peer{ID: "nAlex", Name: "alex-laptop", UserID: 9, Login: "alex@example.com"}
)

type fakeClip struct {
	mu    sync.Mutex
	text  string
	image []byte
	files []string
	data  []transfer.Data
}

func (c *fakeClip) SetText(t string) error  { c.mu.Lock(); c.text = t; c.mu.Unlock(); return nil }
func (c *fakeClip) SetImage(b []byte) error { c.mu.Lock(); c.image = b; c.mu.Unlock(); return nil }
func (c *fakeClip) SetFiles(p []string) error {
	c.mu.Lock()
	c.files = p
	c.mu.Unlock()
	return nil
}
func (c *fakeClip) Write(d transfer.Data) error {
	c.mu.Lock()
	c.data = append(c.data, d)
	c.mu.Unlock()
	return nil
}
func (c *fakeClip) ReadFiles() ([]string, error) { return nil, nil }

type rig struct {
	srv   *Server
	home  string
	clip  *fakeClip
	asked atomic.Int32
	got   []Receipt
	mu    sync.Mutex
}

// newRig is a server whose tailnet has my laptop at 100.64.0.2 and
// Alex's at 100.64.0.9; answer is how you answer Alex.
func newRig(t *testing.T, answer func() (bool, error)) *rig {
	home := t.TempDir()
	rg := &rig{home: home, clip: &fakeClip{}}
	rg.srv = &Server{
		WhoIs: func(_ context.Context, addr string) (tailnet.Peer, error) {
			switch addr[:len("100.64.0.2")] {
			case "100.64.0.2":
				return myLaptop, nil
			case "100.64.0.9":
				return alex, nil
			}
			return tailnet.Peer{}, errors.New("no such device")
		},
		Trust: NewTrust(nil),
		Ask: func(ctx context.Context, p tailnet.Peer) (bool, error) {
			rg.asked.Add(1)
			return answer()
		},
		Home: home, Downloads: filepath.Join(home, "Downloads"),
		Stage: &clipstage.Stager{Dir: filepath.Join(home, "stage")},
		Clip:  rg.clip,
		Received: func(r Receipt) {
			rg.mu.Lock()
			rg.got = append(rg.got, r)
			rg.mu.Unlock()
		},
		Name: "seth-desktop", OS: "linux",
	}
	rg.srv.Stage.Clip = rg.clip
	rg.srv.SetSelf(self)
	rg.srv.SetReceiving(true)
	return rg
}

// from is a client whose requests come from addr.
func (rg *rig) from(addr string) *Client {
	h := rg.srv.Handler()
	return &Client{Addr: "100.64.0.1", HTTP: &http.Client{Transport: rt(func(r *http.Request) (*http.Response, error) {
		r.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Result(), nil
	})}}
}

type rt func(*http.Request) (*http.Response, error)

func (f rt) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func status(err error) int {
	var se *SendError
	if errors.As(err, &se) {
		return se.Status
	}
	if err != nil {
		return -1
	}
	return 200
}

func write(t *testing.T, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMyDevicesSendFilesAndFolders(t *testing.T) {
	rg := newRig(t, func() (bool, error) { t.Fatal("asked about my own device"); return false, nil })
	src := t.TempDir()
	write(t, filepath.Join(src, "notes.txt"), "hi")
	write(t, filepath.Join(src, "Album", "a.png"), "A")
	write(t, filepath.Join(src, "Album", "deep", "b.png"), "B")
	os.Symlink("/etc/passwd", filepath.Join(src, "Album", "link"))
	c := rg.from("100.64.0.2:4000")
	ctx := context.Background()

	res, err := c.SendFiles(ctx, []string{filepath.Join(src, "notes.txt"), filepath.Join(src, "Album")}, SendOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Saved, []string{"Album", "notes.txt"}) {
		t.Errorf("saved %v", res.Saved)
	}
	dl := rg.srv.Downloads
	if read(t, filepath.Join(dl, "notes.txt")) != "hi" || read(t, filepath.Join(dl, "Album", "deep", "b.png")) != "B" {
		t.Error("files not saved whole")
	}
	if _, err := os.Lstat(filepath.Join(dl, "Album", "link")); err == nil {
		t.Error("a link was sent")
	}
	// Again: nothing is replaced.
	res, _ = c.SendFiles(ctx, []string{filepath.Join(src, "notes.txt"), filepath.Join(src, "Album")}, SendOptions{})
	if !slices.Equal(res.Saved, []string{"Album (2)", "notes (2).txt"}) {
		t.Errorf("second send saved %v", res.Saved)
	}
	// Into a folder of mine, and onto the clipboard too.
	res, err = c.SendFiles(ctx, []string{filepath.Join(src, "notes.txt")}, SendOptions{Dest: "Pictures/Drops", Clip: true})
	if err != nil || read(t, filepath.Join(rg.home, "Pictures", "Drops", "notes.txt")) != "hi" || !res.Clipboard {
		t.Errorf("dest send: %v %+v", err, res)
	}
	if want := filepath.Join(rg.home, "Pictures", "Drops", "notes.txt"); !slices.Equal(rg.clip.files, []string{want}) {
		t.Errorf("clipboard files %v", rg.clip.files)
	}
	if _, err := c.SendFiles(ctx, []string{filepath.Join(src, "notes.txt")}, SendOptions{Dest: "../outside"}); status(err) != 400 {
		t.Errorf("a folder outside home: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(dl, ".voiddrop-partial-*")); len(left) > 0 {
		t.Errorf("left %v", left)
	}
	if len(rg.got) != 3 || rg.got[0].From != myLaptop {
		t.Errorf("receipts %+v", rg.got)
	}
}

func TestClipboardOnly(t *testing.T) {
	rg := newRig(t, nil)
	c := rg.from("100.64.0.2:4000")
	ctx := context.Background()
	src := t.TempDir()
	write(t, filepath.Join(src, "Folder", "x.txt"), "x")

	res, err := c.SendFiles(ctx, []string{filepath.Join(src, "Folder")}, SendOptions{Only: true})
	if err != nil || !res.Clipboard || len(res.Saved) != 0 || len(rg.clip.data) != 1 {
		t.Fatalf("files only: %v %+v %d", err, res, len(rg.clip.data))
	}
	if _, err := os.Stat(rg.srv.Downloads); err == nil {
		t.Error("clipboard only saved into Downloads")
	}
	if _, err := c.SendText(ctx, "hello", SendOptions{Only: true}); err != nil || rg.clip.text != "hello" {
		t.Errorf("text only: %v %q", err, rg.clip.text)
	}
	png := []byte("\x89PNG\r\n\x1a\n...")
	res, err = c.SendImage(ctx, png, "../../evil.png", SendOptions{Clip: true})
	if err != nil || !bytes.Equal(rg.clip.image, png) || !slices.Equal(res.Saved, []string{"evil.png"}) {
		t.Errorf("image: %v %+v", err, res)
	}
	if read(t, filepath.Join(rg.srv.Downloads, "evil.png")) != string(png) {
		t.Error("image not in Downloads")
	}
}

func TestInterruptedClipboardTransfer(t *testing.T) {
	rg := newRig(t, nil)
	req := httptest.NewRequest("POST", "/v1/files?only=1", strings.NewReader("incomplete archive"))
	req.RemoteAddr = "100.64.0.2:4000"
	rec := httptest.NewRecorder()
	rg.srv.Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusOK || len(rg.clip.data) != 0 {
		t.Fatal("incomplete transfer was offered on the clipboard")
	}
	if entries, err := os.ReadDir(rg.srv.Stage.Dir); err != nil || len(entries) != 0 {
		t.Errorf("stage after failure: %v, %v", entries, err)
	}
}

func TestOtherAccountAsksOnce(t *testing.T) {
	release := make(chan struct{})
	rg := newRig(t, func() (bool, error) { <-release; return true, nil })
	c := rg.from("100.64.0.9:5000")
	ctx := context.Background()

	// Looking for VoidDrop asks nothing.
	if h, err := c.Hello(ctx); err != nil || h.Allowed || rg.asked.Load() != 0 {
		t.Fatalf("hello: %+v %v asked %d", h, err, rg.asked.Load())
	}
	// Two sends at once wait on one question.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range 2 {
		wg.Go(func() { _, errs[i] = c.SendText(ctx, "hi", SendOptions{Only: true}) })
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || rg.asked.Load() != 1 {
		t.Fatalf("errs %v, asked %d", errs, rg.asked.Load())
	}
	// Remembered.
	if _, err := c.SendText(ctx, "hi", SendOptions{Only: true}); err != nil || rg.asked.Load() != 1 {
		t.Errorf("asked again: %v %d", err, rg.asked.Load())
	}
	if l := rg.srv.Trust.List(); len(l) != 1 || !l[0].Allowed || l[0].Login != "alex@example.com" {
		t.Errorf("trust %+v", l)
	}
	// Another account never picks a folder.
	res, err := c.SendText(ctx, "hi", SendOptions{Dest: "Documents"})
	if err != nil || len(res.Saved) != 1 {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(rg.srv.Downloads, res.Saved[0])); err != nil {
		t.Error("another account's send not in Downloads")
	}
	// Forgotten: it asks again.
	rg.srv.Trust.Forget(alex.ID)
	c.SendText(ctx, "hi", SendOptions{Only: true})
	if rg.asked.Load() != 2 {
		t.Errorf("asked %d after forgetting", rg.asked.Load())
	}
}

func TestBlockAndNoAnswer(t *testing.T) {
	answer := func() (bool, error) { return false, nil }
	rg := newRig(t, func() (bool, error) { return answer() })
	c := rg.from("100.64.0.9:5000")
	ctx := context.Background()

	if _, err := c.SendText(ctx, "hi", SendOptions{}); status(err) != 403 {
		t.Errorf("blocked send: %v", err)
	}
	if _, err := c.SendText(ctx, "hi", SendOptions{}); status(err) != 403 || rg.asked.Load() != 1 {
		t.Errorf("block not remembered: %v, asked %d", err, rg.asked.Load())
	}
	if _, err := c.Hello(ctx); status(err) != 403 {
		t.Errorf("blocked hello: %v", err)
	}
	if _, err := os.Stat(rg.srv.Downloads); err == nil {
		t.Error("a refused send saved something")
	}

	// No answer: refused, and asked again next time.
	rg.srv.Trust.Forget(alex.ID)
	answer = func() (bool, error) { return false, context.DeadlineExceeded }
	c.SendText(ctx, "hi", SendOptions{})
	if l := rg.srv.Trust.List(); len(l) != 0 {
		t.Errorf("no answer was remembered: %+v", l)
	}
}

func TestGate(t *testing.T) {
	rg := newRig(t, func() (bool, error) { return true, nil })
	ctx := context.Background()
	if _, err := rg.from("192.168.1.5:4000").Hello(ctx); status(err) != 403 {
		t.Errorf("from the LAN: %v", err)
	}
	if _, err := rg.from("100.64.0.77:4000").Hello(ctx); status(err) != 403 {
		t.Errorf("a device Tailscale doesn't know: %v", err)
	}
	if h, err := rg.from("100.64.0.2:4000").Hello(ctx); err != nil || !h.Allowed || h.Name != "seth-desktop" {
		t.Errorf("hello: %+v %v", h, err)
	}
	rg.srv.SetReceiving(false)
	if _, err := rg.from("100.64.0.2:4000").SendText(ctx, "x", SendOptions{}); status(err) != 503 {
		t.Errorf("while not receiving: %v", err)
	}
}

func TestRefusesBadTars(t *testing.T) {
	rg := newRig(t, nil)
	h := rg.srv.Handler()
	for _, tc := range []struct {
		name string
		hdr  tar.Header
	}{
		{"dotdot", tar.Header{Name: "../evil.txt", Typeflag: tar.TypeReg, Size: 1, Mode: 0o644}},
		{"deep dotdot", tar.Header{Name: "a/../../evil.txt", Typeflag: tar.TypeReg, Size: 1, Mode: 0o644}},
		{"absolute", tar.Header{Name: "/tmp/evil.txt", Typeflag: tar.TypeReg, Size: 1, Mode: 0o644}},
		{"symlink", tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "/etc"}},
		{"hard link", tar.Header{Name: "link", Typeflag: tar.TypeLink, Linkname: "../x"}},
	} {
		var buf bytes.Buffer
		tw := tar.NewWriter(&buf)
		tw.WriteHeader(&tc.hdr)
		if tc.hdr.Size > 0 {
			tw.Write([]byte("x"))
		}
		tw.Close()
		req := httptest.NewRequest("POST", "/v1/files", &buf)
		req.RemoteAddr = "100.64.0.2:4000"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 400 {
			t.Errorf("%s: %d %s", tc.name, rec.Code, rec.Body)
		}
	}
	entries, _ := os.ReadDir(rg.srv.Downloads)
	if len(entries) != 0 {
		t.Errorf("Downloads has %v", entries)
	}
	if _, err := os.Stat(filepath.Join(rg.home, "evil.txt")); err == nil {
		t.Error("wrote outside Downloads")
	}
}

func TestInTailnet(t *testing.T) {
	for addr, want := range map[string]bool{
		"100.64.0.1:1": true, "100.127.255.1:1": true, "[fd7a:115c:a1e0::5]:1": true,
		"100.128.0.1:1": false, "127.0.0.1:1": false, "[::1]:1": false, "bad": false,
	} {
		if inTailnet(addr) != want {
			t.Errorf("%s: %v", addr, !want)
		}
	}
}

func TestRunFollowsTailscale(t *testing.T) {
	recheck = 20 * time.Millisecond
	rg := newRig(t, nil)
	var running atomic.Bool
	running.Store(true)
	read := func(context.Context) (tailnet.Status, error) {
		if running.Load() {
			// The loopback stands in for the Tailscale address.
			return tailnet.Status{State: tailnet.Running, IPv4: "127.0.0.1", UserID: self}, nil
		}
		return tailnet.Status{State: tailnet.Stopped}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { rg.srv.Run(ctx, read); close(done) }()
	defer func() { cancel(); <-done; recheck = 15 * time.Second }()
	c := &Client{Addr: "127.0.0.1"}
	wait := func(want int) {
		t.Helper()
		var err error
		for range 100 {
			_, err = c.Hello(context.Background())
			if status(err) == want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("want %d, got %v", want, err)
	}
	// Up: listening, and the loopback isn't the tailnet.
	wait(403)
	running.Store(false)
	wait(-1) // stopped: nothing listens
}

func TestFolders(t *testing.T) {
	rg := newRig(t, func() (bool, error) { return true, nil })
	os.MkdirAll(filepath.Join(rg.home, "Projects", "game", "assets"), 0o755)
	os.MkdirAll(filepath.Join(rg.home, "Documents"), 0o755)
	os.MkdirAll(filepath.Join(rg.home, ".cache", "x"), 0o755)
	os.Symlink("/etc", filepath.Join(rg.home, "etc-link"))
	c := rg.from("100.64.0.2:4000")
	ctx := context.Background()

	fs, err := c.Folders(ctx, "")
	if err != nil || len(fs) != 2 || fs[0].Name != "Documents" || fs[1].Name != "Projects" || !slices.Equal(fs[1].Kids, []string{"game"}) {
		t.Fatalf("home: %+v %v", fs, err)
	}
	if fs, err := c.Folders(ctx, "Projects/game"); err != nil || len(fs) != 1 || fs[0].Name != "assets" {
		t.Errorf("game: %+v %v", fs, err)
	}
	for _, bad := range []string{"../", "/etc", "etc-link", "Nope"} {
		if _, err := c.Folders(ctx, bad); status(err) < 400 {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if err := c.NewFolder(ctx, "Projects/music/2026"); err != nil {
		t.Fatal(err)
	}
	if err := c.RenameFolder(ctx, "Projects/music", "Projects/songs"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(rg.home, "Projects", "songs", "2026")); err != nil {
		t.Error("not renamed")
	}
	if err := c.RenameFolder(ctx, "Projects/songs", "Documents/songs"); status(err) != 400 {
		t.Errorf("rename into another folder: %v", err)
	}
	if err := c.RenameFolder(ctx, "Projects/songs", "Projects/game"); status(err) != 409 {
		t.Errorf("rename onto a folder: %v", err)
	}
	if err := c.NewFolder(ctx, "../escape"); status(err) != 400 {
		t.Errorf("new folder outside: %v", err)
	}
	// Another account sees none of it.
	if _, err := rg.from("100.64.0.9:5000").Folders(ctx, ""); status(err) != 403 {
		t.Errorf("alex browsed: %v", err)
	}
}

func TestSentCounts(t *testing.T) {
	rg := newRig(t, nil)
	src := t.TempDir()
	write(t, filepath.Join(src, "a", "x.bin"), strings.Repeat("x", 3000))
	write(t, filepath.Join(src, "b.bin"), strings.Repeat("y", 500))
	var sent atomic.Int64
	c := rg.from("100.64.0.2:4000")
	c.Sent = func(n int64) { sent.Add(n) }
	paths := []string{filepath.Join(src, "a"), filepath.Join(src, "b.bin")}
	if Size(paths) != 3500 {
		t.Errorf("size %d", Size(paths))
	}
	if _, err := c.SendFiles(context.Background(), paths, SendOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SendText(context.Background(), "hello", SendOptions{}); err != nil {
		t.Fatal(err)
	}
	if sent.Load() != 3505 {
		t.Errorf("counted %d", sent.Load())
	}
}

func TestImageGoesOnClipboardAsPNG(t *testing.T) {
	rg := newRig(t, nil)
	var jpg bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	jpeg.Encode(&jpg, img, nil)
	if _, err := rg.from("100.64.0.2:4000").SendImage(context.Background(), jpg.Bytes(), "photo.jpg", SendOptions{Clip: true}); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(rg.clip.image, []byte("\x89PNG")) {
		t.Error("clipboard image isn't a PNG")
	}
	if got := read(t, filepath.Join(rg.srv.Downloads, "photo.jpg")); got != jpg.String() {
		t.Error("the file isn't the JPEG sent")
	}
}

// A server (voiddrop serve) has no clipboard, nor anyone to ask: clipboard
// only saves instead, and its owner's devices count as its own.
func TestHeadless(t *testing.T) {
	rg := newRig(t, func() (bool, error) { return false, errors.New("no one to ask") })
	rg.srv.Clip, rg.srv.Stage, rg.srv.Headless = nil, nil, true
	rg.srv.SetSelf(1) // tagged: no account of its own
	ctx := context.Background()
	me := rg.from("100.64.0.2:4000")
	if h, err := me.Hello(ctx); err != nil || !h.Headless {
		t.Fatalf("hello: %+v %v", h, err)
	}
	if _, err := me.SendText(ctx, "hi", SendOptions{}); status(err) != 403 {
		t.Fatalf("a stranger to a tagged server got in: %v", err)
	}
	rg.srv.Owner = func(login string) bool { return login == "seth@example.com" }
	if h, err := me.Hello(ctx); err != nil || !h.Yours {
		t.Fatalf("hello to an owner: %+v %v", h, err)
	}
	res, err := me.SendText(ctx, "hi", SendOptions{Only: true})
	if err != nil || res.Clipboard || len(res.Saved) != 1 {
		t.Fatalf("text only on a server: %+v %v", res, err)
	}
	src := t.TempDir()
	write(t, filepath.Join(src, "a.txt"), "a")
	if _, err := me.SendFiles(ctx, []string{filepath.Join(src, "a.txt")}, SendOptions{Only: true, Dest: "Drops"}); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(rg.home, "Drops", "a.txt")) != "a" {
		t.Error("the owner couldn't choose a folder")
	}
	if _, err := rg.from("100.64.0.9:4000").SendText(ctx, "hi", SendOptions{}); status(err) != 403 {
		t.Errorf("alex got in: %v", err)
	}
}
