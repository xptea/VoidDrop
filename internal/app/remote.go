package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// Transport is how VoidDrop reaches VoidDrop on other devices, at their
// Tailscale address. main gives the real one; a State without one, as in
// tests, plays sends as a demo and shows demo folders.
type Transport interface {
	// Send sends its, reporting how many bytes of how many it has sent,
	// from any goroutine.
	Send(ctx context.Context, addr string, its []model.Item, plan SendPlan, progress func(done, total int64)) error
	Folders(ctx context.Context, addr, rel string) ([]receiver.FolderInfo, error)
	NewFolder(ctx context.Context, addr, rel string) error
	RenameFolder(ctx context.Context, addr, from, to string) error
}

// SendPlan says where a send goes on the other device.
type SendPlan struct {
	Dest string // a folder under its home, "" for Downloads
	Only bool   // its clipboard only
	// Clip says which kinds also go on its clipboard.
	Clip map[model.ItemKind]bool
}

// SyncPeers makes the devices those of my account on the tailnet, and
// the others VoidDrop runs on: self is the account, nodes the other
// devices, and running those whose VoidDrop answers.
func (st *State) SyncPeers(self int64, nodes []tailnet.Node, running map[string]bool) {
	hellos := map[string]receiver.Hello{}
	for id, ok := range running {
		if ok {
			hellos[id] = receiver.Hello{App: "VoidDrop"}
		}
	}
	st.SyncPeersWith(self, nodes, hellos)
}

// SyncPeersWith is SyncPeers with what VoidDrop on each device answered.
// The devices are those of my account; those of other accounts, shared
// with me, and tagged ones, such as servers, once VoidDrop answers on
// them. Devices keep what the user set; those gone from the tailnet go,
// and those the user removed stay away.
func (st *State) SyncPeersWith(self int64, nodes []tailnet.Node, hellos map[string]receiver.Hello) {
	if self == 0 {
		// Tailscale isn't up: the devices are as they were, offline.
		for _, d := range st.Devices.Peek() {
			d.Online.Set(false)
			d.Checking.Set(false)
		}
		st.KeepTarget()
		return
	}
	byID := map[string]*model.Device{}
	for _, d := range st.Devices.Peek() {
		if d.ID != "" {
			byID[d.ID] = d
		}
	}
	st.lastSelf = self
	st.lastNodes = map[string]tailnet.Node{}
	listed := map[string]tailnet.Node{}
	for _, n := range nodes {
		st.lastNodes[n.ID] = n
		_, answers := hellos[n.ID]
		if isMine(self, n) || answers || byID[n.ID] != nil {
			listed[n.ID] = n
		}
	}
	var list []*model.Device
	for _, d := range st.Devices.Peek() {
		if n, ok := listed[d.ID]; ok {
			updateDevice(d, n, self, hellos)
			list = append(list, d)
		}
	}
	for _, n := range nodes {
		if _, ok := listed[n.ID]; !ok || byID[n.ID] != nil || st.removed[n.ID] {
			continue
		}
		list = append(list, newDevice(n, self, hellos))
	}
	if !slices.Equal(list, st.Devices.Peek()) {
		st.Devices.Set(list)
	}
	st.KeepTarget()
}

// isMine reports whether n is a device of my account, rather than another
// account's or a tagged one.
func isMine(self int64, n tailnet.Node) bool { return self != 0 && n.UserID == self && !n.Tagged }

func newDevice(n tailnet.Node, self int64, hellos map[string]receiver.Hello) *model.Device {
	os := model.OSOf(n.OS)
	d := model.NewDevice(n.Name, n.IPv4, model.KindOf(os), os, false)
	d.ID = n.ID
	updateDevice(d, n, self, hellos)
	return d
}

func updateDevice(d *model.Device, n tailnet.Node, self int64, hellos map[string]receiver.Hello) {
	d.Host, d.Addr = n.Name, n.IPv4
	d.OS = model.OSOf(n.OS)
	h, answers := hellos[n.ID]
	switch {
	case answers && h.Headless:
		d.Kind = model.Server
	case answers || d.Kind != model.Server:
		// A server stays one while it doesn't answer.
		d.Kind = model.KindOf(d.OS)
	}
	// A tagged server I own says so: it lets me choose its folders.
	d.Shared, d.Owner = !isMine(self, n) && !(answers && h.Yours), n.Owner
	d.Online.Set(answers)
	d.Checking.Set(false)
}

// UseDeviceSettings puts back the devices as they were kept, offline
// until Tailscale says, and the ones removed.
func (st *State) UseDeviceSettings(kept []model.DeviceSettings, removed []string) {
	var list []*model.Device
	for _, k := range kept {
		if k.ID != "" {
			list = append(list, model.DeviceFrom(k))
		}
	}
	st.Devices.Set(list)
	st.removed = map[string]bool{}
	for _, id := range removed {
		st.removed[id] = true
	}
	st.Target.Set(model.Nobody)
	st.KeepTarget()
}

// DeviceSettings are the devices' settings in order, following them.
func (st *State) DeviceSettings() []model.DeviceSettings {
	var out []model.DeviceSettings
	for _, d := range st.Devices.Get() {
		if d.ID != "" {
			out = append(out, d.Settings())
		}
	}
	return out
}

// removedIDs are the devices the user removed, to keep.
func (st *State) removedIDs() []string {
	var ids []string
	for id := range st.removed {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// destRel is where the send lands on d, as a folder under its home.
func (st *State) destRel(d *model.Device) string {
	switch {
	case d.Kind == model.Phone, d.Shared:
		return ""
	case ui.Untrack(st.ToFolder):
		return model.RelPath(st.Folder.Peek())
	case d.SaveTo.Peek() != "":
		return model.RelPath(d.SaveTo.Peek())
	}
	return ""
}

// sendReal sends the stack over the Transport. Progress follows it, and
// FinishSend or SendFailed ends it, on the window's thread.
func (st *State) sendReal(d *model.Device, its []model.Item) {
	plan := SendPlan{Dest: st.destRel(d), Only: ui.Untrack(st.ToClipboard), Clip: map[model.ItemKind]bool{}}
	for _, k := range []model.ItemKind{model.FileItem, model.FolderItem, model.ImageItem, model.TextItem} {
		plan.Clip[k] = st.Clipboard.Of(k).Peek()
	}
	ctx, cancel := context.WithCancel(context.Background())
	st.cancelSend = cancel
	tr, c, addr := st.Transport, st.uiContext(), d.Addr
	var last atomic.Int64
	progress := func(done, total int64) {
		// At most about 30 times a second, and always the end.
		now := time.Now().UnixNano()
		if prev := last.Load(); done < total && (now-prev < int64(33*time.Millisecond) || !last.CompareAndSwap(prev, now)) {
			return
		}
		c.Post(func() { st.SendMoved(done, total) })
	}
	go func() {
		err := tr.Send(ctx, addr, its, plan, progress)
		cancel()
		c.Post(func() {
			st.cancelSend = nil
			if err != nil {
				st.SendFailed(d, err)
				return
			}
			st.FinishSend()
		})
	}()
}

// CancelSend stops the send under way.
func (st *State) CancelSend() {
	if st.cancelSend != nil {
		st.cancelSend()
	}
}

// SendFailed ends a send that didn't make it: the stack stays, and the
// window says why.
func (st *State) SendFailed(d *model.Device, err error) {
	st.Phase.Set(Idle)
	st.Progress.Set(0)
	st.sending = nil
	if st.Quick.gone {
		st.EndQuickPaste()
	}
	st.Status.Set(whyNot(d.PeekName(), err))
}

// whyNot says, in words, why a send to name failed.
func whyNot(name string, err error) string {
	var se *receiver.SendError
	var ne net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return "Stopped sending"
	case errors.As(err, &se) && se.Status == 503:
		return name + " isn't receiving right now"
	case errors.As(err, &se) && se.Status == 403:
		return name + " didn't let it in"
	case errors.As(err, &se):
		return fmt.Sprintf("%s couldn't take it: %s", name, strings.TrimSpace(se.Msg))
	case errors.As(err, &ne), strings.Contains(err.Error(), "connection refused"):
		return "Can't reach " + name
	}
	return "Couldn't send to " + name + ": " + err.Error()
}
