package receiver

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xptea/voiddrop/internal/tailnet"
)

// TestLive sends from this computer to itself over its Tailscale address,
// with Tailscale's own whois: VOIDDROP_LIVE=1 runs it.
func TestLive(t *testing.T) {
	if os.Getenv("VOIDDROP_LIVE") == "" {
		t.Skip("VOIDDROP_LIVE=1 runs it, with Tailscale up")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	st, err := tailnet.Read(ctx)
	if err != nil || st.State != tailnet.Running {
		t.Fatalf("tailscale: %+v %v", st, err)
	}
	home := t.TempDir()
	var asked bool
	srv := &Server{
		WhoIs: tailnet.WhoIs, Trust: NewTrust(nil),
		Ask:  func(context.Context, tailnet.Peer) (bool, error) { asked = true; return false, nil },
		Home: home, Downloads: filepath.Join(home, "Downloads"),
	}
	srv.SetSelf(st.UserID)
	srv.SetReceiving(true)
	ln, err := net.Listen("tcp", net.JoinHostPort(st.IPv4, "0"))
	if err != nil {
		t.Fatal(err)
	}
	hs := &http.Server{Handler: srv.Handler()}
	go hs.Serve(ln)
	defer hs.Close()

	// The request leaves from the Tailscale address too, as another of
	// my devices' would.
	d := &net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(st.IPv4)}}
	c := &Client{Addr: ln.Addr().String(), HTTP: &http.Client{Transport: &http.Transport{DialContext: d.DialContext}}}
	h, err := c.Hello(ctx)
	if err != nil || !h.Allowed {
		t.Fatalf("hello: %+v %v", h, err)
	}
	src := filepath.Join(t.TempDir(), "hello.txt")
	os.WriteFile(src, []byte("over tailscale"), 0o644)
	res, err := c.SendFiles(ctx, []string{src}, SendOptions{})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(home, "Downloads", "hello.txt"))
	if string(got) != "over tailscale" || asked {
		t.Errorf("saved %v %q, asked %v", res.Saved, got, asked)
	}
	t.Logf("sent over %s, user %d", ln.Addr(), st.UserID)

}
