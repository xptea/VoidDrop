// Command serverrelease writes the manifest of a release's server archive,
// signed with the update key, for `voiddrop update` on servers. The release
// workflow runs it; the key comes from MYGO_UPDATER_PRIVATE_KEY and is
// never printed.
//
//	go run ./cmd/serverrelease -version 0.2.0 -archive dist/voiddrop-server-0.2.0-linux-arm64.tar.gz \
//		-url https://github.com/xptea/voiddrop/releases/download/v0.2.0/voiddrop-server-0.2.0-linux-arm64.tar.gz \
//		-out dist/server-update-linux-arm64.json
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	version := flag.String("version", "", "the release's version, as 0.2.0")
	archive := flag.String("archive", "", "the archive to sign")
	url := flag.String("url", "", "where the archive is downloaded from")
	out := flag.String("out", "", "the manifest to write")
	flag.Parse()
	if err := run(*version, *archive, *url, *out); err != nil {
		fmt.Fprintln(os.Stderr, "serverrelease:", err)
		os.Exit(1)
	}
}

func run(version, archive, url, out string) error {
	if version == "" || archive == "" || url == "" || out == "" {
		return errors.New("-version, -archive, -url and -out are all needed")
	}
	key, err := privateKey()
	if err != nil {
		return err
	}
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return err
	}
	m := map[string]any{
		"version":   strings.TrimPrefix(version, "v"),
		"url":       url,
		"size":      n,
		"signature": base64.StdEncoding.EncodeToString(ed25519.Sign(key, h.Sum(nil))),
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(out, append(data, '\n'), 0o644)
}

// privateKey reads the update key: base64 of Ed25519's 64-byte private key,
// as mygo keygen writes it.
func privateKey() (ed25519.PrivateKey, error) {
	text := strings.TrimSpace(os.Getenv("MYGO_UPDATER_PRIVATE_KEY"))
	if text == "" {
		return nil, errors.New("MYGO_UPDATER_PRIVATE_KEY is not set")
	}
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(b) != ed25519.PrivateKeySize {
		return nil, errors.New("MYGO_UPDATER_PRIVATE_KEY is not an update key")
	}
	return ed25519.PrivateKey(b), nil
}
