package tailnet

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
)

// Peer is a device on the tailnet, as Tailscale vouches for it: who
// connects is known from its key, not from anything it says.
type Peer struct {
	ID          string `json:"id"`   // the node's stable ID
	Name        string `json:"name"` // its machine name, "alex-laptop"
	UserID      int64  `json:"userId"`
	Login       string `json:"login"` // its account, "alex@example.com"
	DisplayName string `json:"displayName"`
	OS          string `json:"os"`
}

type whoisJSON struct {
	Node struct {
		StableID     string
		ComputedName string
		User         int64
		Hostinfo     struct{ OS string }
	}
	UserProfile struct {
		ID          int64
		LoginName   string
		DisplayName string
	}
}

// localSocket is where tailscaled answers on Linux.
const localSocket = "/var/run/tailscale/tailscaled.sock"

// WhoIs asks Tailscale which device and account an address of the
// tailnet, "100.x.y.z:port", belongs to.
func WhoIs(ctx context.Context, addr string) (Peer, error) {
	var data []byte
	var err error
	if _, serr := os.Stat(localSocket); serr == nil && runtime.GOOS == "linux" {
		data, err = whoisSocket(ctx, addr)
	} else {
		data, err = exec.CommandContext(ctx, command(), "whois", "--json", addr).Output()
	}
	if err != nil {
		return Peer{}, err
	}
	return ParseWhoIs(data)
}

// whoisSocket asks tailscaled's local API, as the tailscale command does.
func whoisSocket(ctx context.Context, addr string) ([]byte, error) {
	c := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", localSocket)
		},
	}}
	req, err := http.NewRequestWithContext(ctx, "GET",
		"http://local-tailscaled.sock/localapi/v0/whois?addr="+url.QueryEscape(addr), nil)
	if err != nil {
		return nil, err
	}
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tailnet: whois %s: %s", addr, res.Status)
	}
	var buf json.RawMessage
	if err := json.NewDecoder(res.Body).Decode(&buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// ParseWhoIs reads the JSON of a whois.
func ParseWhoIs(data []byte) (Peer, error) {
	var w whoisJSON
	if err := json.Unmarshal(data, &w); err != nil {
		return Peer{}, err
	}
	if w.Node.StableID == "" {
		return Peer{}, fmt.Errorf("tailnet: whois names no device")
	}
	return Peer{
		ID: w.Node.StableID, Name: w.Node.ComputedName,
		UserID: w.UserProfile.ID, Login: w.UserProfile.LoginName, DisplayName: w.UserProfile.DisplayName,
		OS: w.Node.Hostinfo.OS,
	}, nil
}
