// Package receiver takes what other devices send to this computer, over
// Tailscale. Who sends is known from Tailscale, not from anything the
// sender says: devices of this computer's own account are let in; a
// device of another account is let in only once you allow it, which is
// remembered, as is a block; nothing else gets in.
package receiver

import (
	"slices"
	"strings"
	"sync"

	"github.com/xptea/voiddrop/internal/tailnet"
)

// Verdict is what the trust says of a device.
type Verdict int

const (
	Ask    Verdict = iota // another account's device not seen yet
	Allow                 // one of mine, or allowed
	Refuse                // blocked
)

// Known is another account's device you answered for.
type Known struct {
	ID      string `json:"id"` // Tailscale's stable ID of the device
	Name    string `json:"name"`
	Login   string `json:"login"`
	Allowed bool   `json:"allowed"` // false: blocked
}

// Trust remembers the devices of other accounts you allowed or blocked.
// It is safe to use from any goroutine.
type Trust struct {
	mu    sync.Mutex
	known map[string]Known
	// OnChange, if set, gets the list after each change, on the goroutine
	// that made it.
	OnChange func([]Known)
}

func NewTrust(known []Known) *Trust {
	t := &Trust{known: map[string]Known{}}
	for _, k := range known {
		if k.ID != "" {
			t.known[k.ID] = k
		}
	}
	return t
}

// Judge says whether p gets in, for a computer logged in as account self.
func (t *Trust) Judge(self int64, p tailnet.Peer) Verdict {
	if self != 0 && p.UserID == self {
		return Allow
	}
	t.mu.Lock()
	k, ok := t.known[p.ID]
	t.mu.Unlock()
	switch {
	case !ok:
		return Ask
	case k.Allowed:
		return Allow
	}
	return Refuse
}

// Set replaces the devices answered for, as when another process changed
// them.
func (t *Trust) Set(known []Known) {
	t.mu.Lock()
	t.known = map[string]Known{}
	for _, k := range known {
		if k.ID != "" {
			t.known[k.ID] = k
		}
	}
	t.mu.Unlock()
}

// Decide remembers your answer for p.
func (t *Trust) Decide(p tailnet.Peer, allow bool) {
	t.mu.Lock()
	t.known[p.ID] = Known{ID: p.ID, Name: p.Name, Login: p.Login, Allowed: allow}
	t.mu.Unlock()
	t.changed()
}

// Forget drops the answer for a device: it asks again next time.
func (t *Trust) Forget(id string) {
	t.mu.Lock()
	_, ok := t.known[id]
	delete(t.known, id)
	t.mu.Unlock()
	if ok {
		t.changed()
	}
}

// List is the devices answered for, by name.
func (t *Trust) List() []Known {
	t.mu.Lock()
	list := make([]Known, 0, len(t.known))
	for _, k := range t.known {
		list = append(list, k)
	}
	t.mu.Unlock()
	slices.SortFunc(list, func(a, b Known) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	return list
}

func (t *Trust) changed() {
	if t.OnChange != nil {
		t.OnChange(t.List())
	}
}
