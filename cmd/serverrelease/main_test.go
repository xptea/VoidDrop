package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSignsWhatServersCheck(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	t.Setenv("MYGO_UPDATER_PRIVATE_KEY", base64.StdEncoding.EncodeToString(priv))
	dir := t.TempDir()
	archive, out := filepath.Join(dir, "a.tar.gz"), filepath.Join(dir, "m.json")
	os.WriteFile(archive, []byte("archive"), 0o644)
	if err := run("v1.2.3", archive, "https://example.com/a.tar.gz", out); err != nil {
		t.Fatal(err)
	}
	var m struct {
		Version, URL, Signature string
		Size                    int64
	}
	data, _ := os.ReadFile(out)
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("archive"))
	sig, _ := base64.StdEncoding.DecodeString(m.Signature)
	if m.Version != "1.2.3" || m.Size != 7 || !ed25519.Verify(pub, digest[:], sig) {
		t.Fatalf("manifest %+v", m)
	}
	t.Setenv("MYGO_UPDATER_PRIVATE_KEY", "")
	if run("1", archive, "u", out) == nil {
		t.Error("signed with no key")
	}
}
