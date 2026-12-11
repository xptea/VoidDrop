package views

import (
	"context"
	"errors"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"

	"github.com/egoist/mygo/ui"
)

// fakeNet is another computer: a home of folders, and the sends it took.
type fakeNet struct {
	mu      sync.Mutex
	dirs    map[string]bool // folders under home, "" for home
	sends   []app.SendPlan
	addrs   []string
	sent    [][]model.Item
	fail    error
	renamed []string
}

func newFakeNet(dirs ...string) *fakeNet {
	f := &fakeNet{dirs: map[string]bool{"": true}}
	for _, d := range dirs {
		for p := d; p != "."; p = path.Dir(p) {
			f.dirs[p] = true
		}
	}
	return f
}

func (f *fakeNet) Send(_ context.Context, addr string, its []model.Item, plan app.SendPlan, progress func(done, total int64)) error {
	progress(1, 2)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.addrs = append(f.addrs, addr)
	f.sends = append(f.sends, plan)
	f.sent = append(f.sent, its)
	return f.fail
}

func (f *fakeNet) kids(rel string) []string {
	var out []string
	for d := range f.dirs {
		if d != "" && path.Dir(d) == rel || rel == "" && d != "" && !strings.Contains(d, "/") {
			out = append(out, path.Base(d))
		}
	}
	slices.Sort(out)
	return out
}

func (f *fakeNet) Folders(_ context.Context, _, rel string) ([]receiver.FolderInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.dirs[rel] {
		return nil, &receiver.SendError{Status: 404}
	}
	var out []receiver.FolderInfo
	for _, k := range f.kids(rel) {
		out = append(out, receiver.FolderInfo{Name: k, Kids: f.kids(path.Join(rel, k))})
	}
	return out, nil
}

func (f *fakeNet) NewFolder(_ context.Context, _, rel string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dirs[rel] = true
	return nil
}

func (f *fakeNet) RenameFolder(_ context.Context, _, from, to string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.dirs[from] {
		return errors.New("no such folder")
	}
	delete(f.dirs, from)
	f.dirs[to] = true
	f.renamed = append(f.renamed, from+" → "+to)
	return nil
}

func settle(tt *ui.Tester) {
	for range 30 {
		tt.Advance(20 * time.Millisecond)
	}
}

// Advancing the test clock alone doesn't guarantee that a background
// transport goroutine has run or that its result has reached the UI.
func waitForRemote(t *testing.T, tt *ui.Tester, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for the remote operation: %q", tt.Texts())
		}
		runtime.Gosched()
		tt.Advance(20 * time.Millisecond)
	}
}

func TestSyncPeers(t *testing.T) {
	st, tt := start(t)
	st.UseDeviceSettings([]model.DeviceSettings{
		{ID: "nMac", Host: "seths-macbook-air", OS: "macOS", Nick: "Air", SaveTo: "Home/Pictures"},
		{ID: "nOld", Host: "old-box", OS: "linux"},
	}, []string{"nGone"})
	settle(tt)
	if st.Target.Peek() != st.Devices.Peek()[0] || !tt.HasText("Air") {
		t.Fatalf("kept devices: target %q, texts %q", st.Target.Peek().Host, tt.Texts())
	}
	st.SyncPeers(7, []tailnet.Node{
		{ID: "nMac", Name: "seths-macbook-air", OS: "macOS", IPv4: "100.64.0.5", Online: true, UserID: 7},
		{ID: "nDesk", Name: "seth-desktop", OS: "windows", IPv4: "100.64.0.6", Online: true, UserID: 7},
		{ID: "nGone", Name: "removed-pc", OS: "linux", IPv4: "100.64.0.7", Online: true, UserID: 7},
		{ID: "nSrv", Name: "server", OS: "linux", IPv4: "100.64.0.8", Online: true, UserID: 7, Tagged: true},
		{ID: "nAlex", Name: "alex-laptop", OS: "linux", IPv4: "100.64.0.9", Online: true, UserID: 9},
	}, map[string]bool{"nDesk": true})
	settle(tt)
	var hosts []string
	for _, d := range st.Devices.Peek() {
		hosts = append(hosts, d.Host)
	}
	if !slices.Equal(hosts, []string{"seths-macbook-air", "seth-desktop"}) {
		t.Errorf("devices %v", hosts)
	}
	mac := st.Devices.Peek()[0]
	if mac.Nick.Peek() != "Air" || mac.SaveTo.Peek() != "Home/Pictures" || mac.Addr != "100.64.0.5" || mac.Online.Peek() {
		t.Errorf("mac %+v online %v", mac.Settings(), mac.Online.Peek())
	}
	// The online one is the target, as VoidDrop chose the other.
	if st.Target.Peek().Host != "seth-desktop" {
		t.Errorf("target %q", st.Target.Peek().Host)
	}
	shot(t, tt, "real-devices")
	// Tailscale stops: the devices stay, offline.
	st.SyncPeers(0, nil, nil)
	if len(st.Devices.Peek()) != 2 || st.Devices.Peek()[1].Online.Peek() {
		t.Error("devices lost or online while Tailscale is down")
	}
	// Removed comes back by name.
	if msg := st.AddDevice("removed-pc"); msg != "" || len(st.Devices.Peek()) != 3 {
		t.Errorf("add back: %q", msg)
	}
	// Another account's device can be added by name too, as shared.
	if msg := st.AddDevice("alex-laptop"); msg != "" || !st.Devices.Peek()[3].Shared {
		t.Errorf("add another account's: %q", msg)
	}
}

func TestSharedAndTaggedDevices(t *testing.T) {
	st, tt := start(t)
	st.UseDeviceSettings(nil, nil)
	nodes := []tailnet.Node{
		{ID: "nDesk", Name: "seth-desktop", OS: "linux", IPv4: "100.64.0.6", Online: true, UserID: 7},
		{ID: "nSrv", Name: "ras-server", OS: "linux", IPv4: "100.64.0.8", Online: true, UserID: 1, Tagged: true},
		{ID: "nAlex", Name: "alex-laptop", OS: "windows", IPv4: "100.64.0.9", Online: true, UserID: 9, Owner: "Alex"},
		{ID: "nBo", Name: "bo-phone", OS: "android", IPv4: "100.64.0.10", Online: true, UserID: 10, Owner: "Bo"},
	}
	st.SyncPeersWith(7, nodes, map[string]receiver.Hello{
		"nDesk": {App: "VoidDrop"},
		"nSrv":  {App: "VoidDrop", Headless: true},
		"nAlex": {App: "VoidDrop"},
	})
	settle(tt)
	byHost := map[string]*model.Device{}
	var hosts []string
	for _, d := range st.Devices.Peek() {
		byHost[d.Host] = d
		hosts = append(hosts, d.Host)
	}
	// Bo's phone runs no VoidDrop: not listed.
	if !slices.Equal(hosts, []string{"seth-desktop", "ras-server", "alex-laptop"}) {
		t.Fatalf("devices %v", hosts)
	}
	srv, alex := byHost["ras-server"], byHost["alex-laptop"]
	if srv.Kind != model.Server || srv.ShownIcon() != model.IconServer || !srv.Shared {
		t.Errorf("server: kind %v icon %v shared %v", srv.Kind, srv.ShownIcon(), srv.Shared)
	}
	if !alex.Shared || alex.Owner != "Alex" || ui.Untrack(alex.CanBrowse) || byHost["seth-desktop"].Shared {
		t.Errorf("alex: shared %v owner %q", alex.Shared, alex.Owner)
	}
	if !tt.HasText("Alex") {
		t.Errorf("owner not shown: %q", tt.Texts())
	}
	shot(t, tt, "shared-devices")
	// A tagged server that counts me as its owner is mine to browse.
	st.SyncPeersWith(7, nodes, map[string]receiver.Hello{"nSrv": {App: "VoidDrop", Headless: true, Yours: true}})
	if srv.Shared || !ui.Untrack(srv.CanBrowse) {
		t.Error("my own tagged server is someone else's")
	}
	st.SyncPeersWith(7, nodes, map[string]receiver.Hello{"nSrv": {App: "VoidDrop", Headless: true}})
	// Kept between launches, the server and Alex's laptop stay what they
	// are while offline.
	var kept []model.DeviceSettings
	for _, d := range st.Devices.Peek() {
		kept = append(kept, d.Settings())
	}
	st.UseDeviceSettings(kept, nil)
	st.SyncPeersWith(7, nodes, nil)
	for _, d := range st.Devices.Peek() {
		if d.Host == "ras-server" && (d.Kind != model.Server || d.Online.Peek()) {
			t.Error("offline server forgot it's a server")
		}
		if d.Host == "alex-laptop" && (!d.Shared || d.Owner != "Alex") {
			t.Error("alex's laptop forgot it's shared")
		}
	}
}

func realStart(t *testing.T, net *fakeNet) (*app.State, *ui.Tester) {
	st, tt := start(t)
	st.Transport = net
	st.UseDeviceSettings([]model.DeviceSettings{{ID: "nDesk", Host: "seth-desktop", OS: "linux", SaveTo: "Home/Drops"}}, nil)
	st.SyncPeers(7, []tailnet.Node{{ID: "nDesk", Name: "seth-desktop", OS: "linux", IPv4: "100.64.0.6", Online: true, UserID: 7}},
		map[string]bool{"nDesk": true})
	settle(tt)
	return st, tt
}

func TestRealSend(t *testing.T) {
	net := newFakeNet()
	st, tt := realStart(t, net)
	st.Add(model.TextItemOf(1, "hello"))
	settle(tt)
	click(t, tt, "Send to Seth Desktop")
	waitForRemote(t, tt, func() bool { return st.Phase.Peek() != app.Sending })
	if len(net.sends) != 1 || net.addrs[0] != "100.64.0.6" || net.sends[0].Dest != "Drops" || !net.sends[0].Clip[model.TextItem] {
		t.Fatalf("sends %+v to %v", net.sends, net.addrs)
	}
	if len(st.Items.Peek()) != 0 || st.Phase.Peek() == app.Idle && st.Status.Peek() != "" {
		t.Errorf("after send: items %d, status %q", len(st.Items.Peek()), st.Status.Peek())
	}
	settle(tt)
	tt.Advance(3 * time.Second)

	// Refused: the stack stays, and says why.
	net.fail = &receiver.SendError{Status: 503, Msg: "not receiving"}
	st.Add(model.TextItemOf(2, "again"))
	settle(tt)
	click(t, tt, "Send to Seth Desktop")
	waitForRemote(t, tt, func() bool { return st.Phase.Peek() != app.Sending })
	settle(tt)
	if st.Phase.Peek() != app.Idle || len(st.Items.Peek()) != 1 || !tt.HasText("Seth Desktop isn't receiving right now") {
		t.Errorf("failed send: phase %v items %d texts %q", st.Phase.Peek(), len(st.Items.Peek()), tt.Texts())
	}
	shot(t, tt, "send-failed")
}

func TestRemotePicker(t *testing.T) {
	net := newFakeNet("Documents", "Pictures/Screenshots", "Projects/game/assets")
	st, tt := realStart(t, net)
	p := &st.Picker
	st.OpenPicker()
	waitForRemote(t, tt, func() bool { return model.FindFolder(p.Tree.Peek(), "Home/Projects/game") != nil })
	settle(tt)
	shot(t, tt, "remote-picker")
	// Opening a folder reads one more level.
	p.Expanded.Add("Home/Projects/game")
	waitForRemote(t, tt, func() bool { return model.FindFolder(p.Tree.Peek(), "Home/Projects/game/assets") != nil })
	// A typed path is asked for.
	p.PathText.Set("~/Pictures/Screenshots")
	st.GoToPath()
	waitForRemote(t, tt, func() bool { return p.Pick.Peek() != model.HomePath || p.Err.Peek() != "" })
	if p.Pick.Peek() != "Home/Pictures/Screenshots" {
		t.Errorf("pick %q, err %q", p.Pick.Peek(), p.Err.Peek())
	}
	p.PathText.Set("~/Nope")
	st.GoToPath()
	waitForRemote(t, tt, func() bool { return p.Err.Peek() != "" })
	if !strings.Contains(p.Err.Peek(), "no folder at ~/Nope") {
		t.Errorf("err %q", p.Err.Peek())
	}
	// New folder, renamed: made, then renamed, on the computer.
	st.NewFolder("Home/Documents")
	settle(tt)
	st.FinishRename("Home/Documents/New folder", "Taxes")
	waitForRemote(t, tt, func() bool {
		net.mu.Lock()
		defer net.mu.Unlock()
		return len(net.renamed) > 0
	})
	if !net.dirs["Documents/Taxes"] || net.dirs["Documents/New folder"] {
		t.Errorf("dirs %v, renamed %v", net.dirs, net.renamed)
	}
	st.UseFolder(p.Pick.Peek())
	if st.Folder.Peek() != "Home/Documents/Taxes" {
		t.Errorf("folder %q", st.Folder.Peek())
	}
}
