package system

import (
	"archive/tar"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/clipstage"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"

	"github.com/egoist/mygo/transfer"
)

func TestClipboardOnlyBatch(t *testing.T) {
	// The receiving clipboard has one selection. All five items must
	// arrive together, including two files with the same name.
	got := make(chan map[string]string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/files" || r.URL.Query().Get("only") != "1" {
			t.Errorf("unexpected clipboard request %s", r.URL)
			http.Error(w, "expected one file list", http.StatusBadRequest)
			return
		}
		tr := tar.NewReader(r.Body)
		files := make(map[string]string)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Error(err)
				http.Error(w, "bad header", http.StatusBadRequest)
				return
			}
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Error(err)
				http.Error(w, "bad file", http.StatusBadRequest)
				return
			}
			files[h.Name] = string(data)
		}
		got <- files
		io.WriteString(w, `{"clipboard":true}`)
	}))
	defer srv.Close()
	var items []model.Item
	for i, content := range []string{"first", "second"} {
		path := filepath.Join(t.TempDir(), "notes.txt")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		items = append(items, model.ItemFromPath(i+1, path))
	}
	items = append(items, model.TextItemOf(3, "hello"), model.TextItemOf(4, "again"),
		model.Item{ID: 5, Name: "Pasted image.png", Kind: model.ImageItem, PastedPNG: []byte("image")})
	err := Remote{}.Send(t.Context(), srv.Listener.Addr().String(), items, app.SendPlan{Only: true}, func(_, _ int64) {})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"notes.txt": "first", "notes (2).txt": "second", "Text.txt": "hello",
		"Text (2).txt": "again", "Pasted image.png": "image",
	}
	if files := <-got; !reflect.DeepEqual(files, want) {
		t.Errorf("received %v, want %v", files, want)
	}
}

type liveClip struct{ text string }

func (c *liveClip) SetText(t string) error       { c.text = t; return nil }
func (c *liveClip) SetImage([]byte) error        { return nil }
func (c *liveClip) SetFiles([]string) error      { return nil }
func (c *liveClip) Write(transfer.Data) error    { return nil }
func (c *liveClip) ReadFiles() ([]string, error) { return nil, nil }

// TestLiveRemote sends a stack, as the Send button does, to this
// computer's own receiver over its Tailscale address, and browses its
// folders: VOIDDROP_LIVE=1 runs it.
func TestLiveRemote(t *testing.T) {
	if os.Getenv("VOIDDROP_LIVE") == "" {
		t.Skip("VOIDDROP_LIVE=1 runs it, with Tailscale up")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	st, _, err := tailnet.ReadPeers(ctx)
	if err != nil || st.State != tailnet.Running {
		t.Fatalf("tailscale: %+v %v", st, err)
	}
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "Pictures", "Drops"), 0o755)
	clip := &liveClip{}
	srv := &receiver.Server{WhoIs: tailnet.WhoIs, Trust: receiver.NewTrust(nil),
		Home: home, Downloads: filepath.Join(home, "Downloads"),
		Stage: &clipstage.Stager{Dir: filepath.Join(home, "stage"), Clip: clip}, Clip: clip}
	srv.SetSelf(st.UserID)
	srv.SetReceiving(true)
	ln, err := net.Listen("tcp", net.JoinHostPort(st.IPv4, "0"))
	if err != nil {
		t.Fatal(err)
	}
	hs := &http.Server{Handler: srv.Handler()}
	go hs.Serve(ln)
	defer hs.Close()

	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "notes.txt"), []byte("notes"), 0o644)
	os.MkdirAll(filepath.Join(src, "Album"), 0o755)
	os.WriteFile(filepath.Join(src, "Album", "a.bin"), make([]byte, 1<<20), 0o644)
	its := []model.Item{
		model.ItemFromPath(1, filepath.Join(src, "notes.txt")),
		model.ItemFromPath(2, filepath.Join(src, "Album")),
		model.TextItemOf(3, "over tailscale"),
	}
	var last, of int64 = -1, 0
	err = Remote{}.Send(ctx, ln.Addr().String(), its, app.SendPlan{Dest: "Pictures/Drops",
		Clip: map[model.ItemKind]bool{model.TextItem: true}}, func(d, t int64) { last, of = d, t })
	if err != nil {
		t.Fatal(err)
	}
	drops := filepath.Join(home, "Pictures", "Drops")
	for _, p := range []string{"notes.txt", "Album/a.bin"} {
		if _, err := os.Stat(filepath.Join(drops, p)); err != nil {
			t.Error(err)
		}
	}
	if clip.text != "over tailscale" || last != of || of < 1<<20 {
		t.Errorf("clipboard %q, progress %v", clip.text, last)
	}
	fs, err := Remote{}.Folders(ctx, ln.Addr().String(), "Pictures")
	if err != nil || len(fs) != 1 || fs[0].Name != "Drops" {
		t.Errorf("folders %+v %v", fs, err)
	}
	t.Logf("sent to %s", ln.Addr())
}

func TestLivePeers(t *testing.T) {
	if os.Getenv("VOIDDROP_LIVE") == "" {
		t.Skip("VOIDDROP_LIVE=1 runs it, with Tailscale up")
	}
	st, nodes, err := tailnet.ReadPeers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	hellos := probe(nodes)
	for _, n := range nodes {
		h, ok := hellos[n.ID]
		t.Logf("%s %s online=%v mine=%v voiddrop=%v headless=%v", n.Name, n.OS, n.Online, n.UserID == st.UserID, ok, h.Headless)
	}
}
