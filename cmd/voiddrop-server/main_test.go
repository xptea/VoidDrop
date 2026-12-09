package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

func TestPublicKeyIsTheApps(t *testing.T) {
	data, err := os.ReadFile("../../mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Updates struct{ PublicKey string } `json:"updates"`
	}
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if c.Updates.PublicKey != publicKey {
		t.Fatalf("publicKey %q, mygo.json's %q", publicKey, c.Updates.PublicKey)
	}
}

func TestVerify(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	digest := sha256.Sum256([]byte("archive"))
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, digest[:]))
	key := base64.StdEncoding.EncodeToString(pub)
	if err := verifyWith(key, digest[:], sig); err != nil {
		t.Fatal(err)
	}
	other := sha256.Sum256([]byte("tampered"))
	if verifyWith(key, other[:], sig) == nil {
		t.Fatal("a tampered archive passed")
	}
	if verify(digest[:], sig) == nil {
		t.Fatal("another key's signature passed the app's key")
	}
}

func TestExtract(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{"README": "hi", "voiddrop": "binary"} {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})
		tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	var out bytes.Buffer
	if err := extract(&buf, "voiddrop", &out); err != nil || out.String() != "binary" {
		t.Fatalf("extract: %q, %v", out.String(), err)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"0.1.4", "0.1.4", 0}, {"0.1.10", "0.1.9", 1}, {"v0.2.0", "0.1.9", 1}, {"0.1.4", "0.2", -1}} {
		if got := compareVersions(c.a, c.b); (got > 0) != (c.want > 0) || (got < 0) != (c.want < 0) {
			t.Errorf("compare(%s, %s) = %d", c.a, c.b, got)
		}
	}
}

func TestFindDevice(t *testing.T) {
	nodes := []tailnet.Node{
		{ID: "n1", Name: "seth-desktop", HostName: "Seth-Desktop", IPv4: "100.64.0.1"},
		{ID: "n2", Name: "seth-laptop", IPv4: "100.64.0.2"},
		{ID: "n3", Name: "ras-server", IPv4: "100.64.0.3"},
	}
	for want, name := range map[string]string{"n1": "Seth-Desktop", "n2": "100.64.0.2", "n3": "ras"} {
		if n, err := findDevice(nodes, name); err != nil || n.ID != want {
			t.Errorf("%q: %v %v", name, n.ID, err)
		}
	}
	if _, err := findDevice(nodes, "seth"); err == nil {
		t.Error("an ambiguous name found one")
	}
	if _, err := findDevice(nodes, "nope"); err == nil {
		t.Error("a missing name found one")
	}
}

func TestConfig(t *testing.T) {
	t.Setenv("VOIDDROP_CONFIG", filepath.Join(t.TempDir(), "server.json"))
	c, err := loadConfig()
	if err != nil || len(c.Owners)+len(c.Devices) != 0 {
		t.Fatalf("empty: %+v %v", c, err)
	}
	c.Owners = []string{"Seth@Example.com"}
	c.Devices = []receiver.Known{{ID: "n9", Name: "alex-laptop", Allowed: true}}
	if err := c.save(); err != nil {
		t.Fatal(err)
	}
	got, err := loadConfig()
	if err != nil || !got.isOwner("seth@example.com") || got.isOwner("alex@example.com") || len(got.Devices) != 1 {
		t.Fatalf("loaded %+v %v", got, err)
	}
	// forget a login and a device.
	if err := forget([]string{"seth@example.com"}); err != nil {
		t.Fatal(err)
	}
	if err := forget([]string{"alex-laptop"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := loadConfig(); len(got.Owners)+len(got.Devices) != 0 {
		t.Fatalf("after forget %+v", got)
	}
}

func TestInstallUpdate(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "voiddrop", Mode: 0o755, Size: 3, Typeflag: tar.TypeReg})
	tw.Write([]byte("new"))
	tw.Close()
	gz.Close()
	archive := buf.Bytes()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(archive) }))
	defer srv.Close()
	digest := sha256.Sum256(archive)
	m := serverManifest{Version: "9.9.9", URL: srv.URL, Size: int64(len(archive)),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, digest[:]))}
	key := base64.StdEncoding.EncodeToString(pub)
	exe := filepath.Join(t.TempDir(), "voiddrop")
	os.WriteFile(exe, []byte("old"), 0o755)

	// Signed with another key: refused, the binary as it was.
	other, _, _ := ed25519.GenerateKey(nil)
	if install(context.Background(), m, exe, base64.StdEncoding.EncodeToString(other)) == nil {
		t.Fatal("installed an update signed with another key")
	}
	if b, _ := os.ReadFile(exe); string(b) != "old" {
		t.Fatal("a refused update changed the binary")
	}
	if err := install(context.Background(), m, exe, key); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(exe)
	info, _ := os.Stat(exe)
	if string(b) != "new" || info.Mode().Perm() != 0o755 {
		t.Fatalf("installed %q mode %v", b, info.Mode())
	}
	// Nothing left over beside it.
	if entries, _ := os.ReadDir(filepath.Dir(exe)); len(entries) != 1 {
		t.Errorf("left %d files", len(entries))
	}
}

func TestEveryCommandHasHelp(t *testing.T) {
	for _, c := range []string{"serve", "devices", "send", "allow", "block", "forget", "allowed", "update", "version"} {
		if helps[c] == "" {
			t.Errorf("no help for %s", c)
		}
	}
}
