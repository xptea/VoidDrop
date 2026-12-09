package tailnet

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// Node is another device of the tailnet, as this computer sees it.
type Node struct {
	ID       string // Tailscale's stable ID, which stays as it is renamed
	Name     string // its machine name, the first label of its MagicDNS name
	HostName string // the name the device gives itself
	OS       string // "linux", "windows", "macOS", "iOS", "android"…
	IPv4     string
	Online   bool
	UserID   int64 // the account it is logged in as
	Tagged   bool  // owned by tags, as a server, rather than an account
	// Owner is the display name of its account, "Alex", and OwnerLogin
	// the account's login; both empty for a tagged device.
	Owner, OwnerLogin string
}

type rawPeers struct {
	Peer map[string]struct {
		ID           string
		HostName     string
		DNSName      string
		OS           string
		TailscaleIPs []string
		Online       bool
		UserID       int64
		Tags         []string
	}
	User map[string]struct {
		LoginName   string
		DisplayName string
	}
}

// ReadPeers asks Tailscale for this computer's status and the other
// devices of its tailnet.
func ReadPeers(ctx context.Context) (Status, []Node, error) {
	out, err := tailscale(ctx, "status", "--json")
	if err != nil && len(out) == 0 {
		st, rerr := Read(ctx)
		return st, nil, rerr
	}
	st, err := Parse(out)
	if err != nil {
		return st, nil, err
	}
	nodes, err := ParsePeers(out)
	return st, nodes, err
}

// ParsePeers reads the other devices from `tailscale status --json`, by
// name.
func ParsePeers(data []byte) ([]Node, error) {
	var r rawPeers
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	var nodes []Node
	for _, p := range r.Peer {
		n := Node{ID: p.ID, HostName: p.HostName, OS: p.OS, Online: p.Online, UserID: p.UserID, Tagged: len(p.Tags) > 0}
		if u, ok := r.User[strconv.FormatInt(p.UserID, 10)]; ok && !n.Tagged {
			n.Owner, n.OwnerLogin = u.DisplayName, u.LoginName
		}
		n.Name, _, _ = strings.Cut(p.DNSName, ".")
		if n.Name == "" {
			n.Name = p.HostName
		}
		for _, ip := range p.TailscaleIPs {
			if !strings.Contains(ip, ":") {
				n.IPv4 = ip
			}
		}
		if n.ID != "" {
			nodes = append(nodes, n)
		}
	}
	slices.SortFunc(nodes, func(a, b Node) int { return strings.Compare(a.Name, b.Name) })
	return nodes, nil
}
