package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
)

// ShownDevices are the devices of the row: those settings shows.
func (st *State) ShownDevices() []*model.Device {
	var out []*model.Device
	for _, d := range st.Devices.Get() {
		if d.Shown.Get() {
			out = append(out, d)
		}
	}
	return out
}

// ChooseDevice sends to another device, back to Downloads: a folder chosen
// on one computer means nothing on another.
func (st *State) ChooseDevice(d *model.Device) {
	st.userChose = true
	if d != nil && d.ID != "" && st.savedTarget != d.ID {
		st.savedTarget = d.ID
		st.SavePrefs()
	}
	st.choose(d)
}

// UseTarget remembers the device ID last chosen so KeepTarget prefers it
// once it is shown and online.
func (st *State) UseTarget(id string) {
	st.savedTarget = id
	st.KeepTarget()
}

func (st *State) choose(d *model.Device) {
	if st.Target.Peek() == d {
		return
	}
	st.Target.Set(d)
	st.Dest.Set(ToDownloads)
	st.Folder.Set("")
}

// KeepTarget moves the target to another device when it is hidden or
// removed, and from an offline one VoidDrop chose itself: to the saved
// target if shown and online, else the first shown and online, else the
// first shown.
func (st *State) KeepTarget() {
	t := st.Target.Peek()
	if t.Shown.Peek() && st.has(t) && (t.Online.Peek() || st.userChose) {
		return
	}
	var first, firstOnline, savedOffline *model.Device
	for _, d := range st.Devices.Peek() {
		if !d.Shown.Peek() {
			continue
		}
		if d.Online.Peek() {
			if st.savedTarget != "" && d.ID == st.savedTarget {
				st.choose(d)
				return
			}
			if firstOnline == nil {
				firstOnline = d
			}
		} else if st.savedTarget != "" && d.ID == st.savedTarget {
			savedOffline = d
		}
		if first == nil {
			first = d
		}
	}
	if firstOnline != nil {
		st.choose(firstOnline)
		return
	}
	if savedOffline != nil {
		st.choose(savedOffline)
		return
	}
	if t.Shown.Peek() && st.has(t) {
		return // the offline one it has is as good as any
	}
	if first == nil {
		first = model.Nobody
	}
	st.userChose = false
	st.choose(first)
}

func (st *State) has(d *model.Device) bool {
	for _, x := range st.Devices.Peek() {
		if x == d {
			return true
		}
	}
	return false
}

// MoveDevices moves the devices at rows to before the one at index to, as
// a list's Reorder reports them.
func (st *State) MoveDevices(rows []int, to int) {
	st.Devices.Set(ui.MoveItems(st.Devices.Peek(), rows, to))
}

// RemoveDevice takes a device off VoidDrop's list.
func (st *State) RemoveDevice(d *model.Device) {
	if d.ID != "" {
		if st.removed == nil {
			st.removed = map[string]bool{}
		}
		st.removed[d.ID] = true
	}
	var kept []*model.Device
	for _, x := range st.Devices.Peek() {
		if x != d {
			kept = append(kept, x)
		}
	}
	st.Devices.Set(kept)
	st.KeepTarget()
}

// AddDevice adds a device by its Tailscale name or address, and returns
// what is wrong with it, if anything. With Tailscale read, it brings back
// a device of mine that was removed.
func (st *State) AddDevice(typed string) string {
	t := strings.TrimSpace(typed)
	if t == "" {
		return "Enter a Tailscale name or address."
	}
	for _, d := range st.Devices.Peek() {
		if strings.EqualFold(d.Host, t) || d.Addr == t {
			return d.PeekName() + " is already here."
		}
	}
	if st.lastNodes != nil {
		for _, n := range st.lastNodes {
			if strings.EqualFold(n.Name, t) || strings.EqualFold(n.HostName, t) || n.IPv4 == t {
				delete(st.removed, n.ID)
				os := model.OSOf(n.OS)
				d := model.NewDevice(n.Name, n.IPv4, model.KindOf(os), os, false)
				d.ID = n.ID
				st.Devices.Set(append(slices.Clone(st.Devices.Peek()), d))
				st.SavePrefs()
				return ""
			}
		}
		return "None of your devices on Tailscale is " + t + "."
	}
	host, addr := t, ""
	if strings.Count(t, ".") == 3 && strings.Trim(t, "0123456789.") == "" {
		host, addr = "device-"+strings.ReplaceAll(t, ".", "-"), t
	}
	d := model.NewDevice(host, addr, model.Desktop, model.OSUnknown, false)
	st.Devices.Set(append(append([]*model.Device(nil), st.Devices.Peek()...), d))
	return ""
}

// RenameDevice gives a device the user's name; empty, or Tailscale's own
// name, goes back to Tailscale's.
func (st *State) RenameDevice(d *model.Device, name string) {
	name = strings.TrimSpace(name)
	if name == model.PrettyHost(d.Host) {
		name = ""
	}
	d.Nick.Set(name)
}

// RefreshDevice checks whether d (and the other devices) are online now.
func (st *State) RefreshDevice(d *model.Device) {
	if st.Rescan == nil {
		return
	}
	if d != nil {
		d.Checking.Set(true)
	}
	st.Rescan()
}
