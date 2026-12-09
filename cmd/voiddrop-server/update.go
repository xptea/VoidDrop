package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// publicKey checks updates: the app's own update key, mygo.json's
// updates.publicKey (TestPublicKeyIsTheApps keeps them the same). The
// release workflow signs the server's archives with its private half.
const publicKey = "ifNJ7glbiLLzCk6HJeu1C2YSZg2MRaHYO3uX9fJI5Es="

var errNotFound = errors.New("not found")

// latestURL is where the newest release's files are.
const latestURL = "https://github.com/xptea/voiddrop/releases/latest/download/"

// serverManifest describes the server's archive of one release, for one
// architecture: server-update-linux-<arch>.json.
type serverManifest struct {
	Version   string `json:"version"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	Signature string `json:"signature"` // Ed25519, of the archive's SHA-256
	Notes     string `json:"notes,omitempty"`
}

// manifestName is the manifest's file name for this computer.
func manifestName() string { return "server-update-" + runtime.GOOS + "-" + runtime.GOARCH + ".json" }

// update replaces this binary with the newest release's, once its
// signature checks out, and restarts the service.
func update(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	check := fs.Bool("check", false, "only say whether there is a newer version")
	quiet := fs.Bool("quiet", false, "say nothing when up to date (for the timer)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	m, err := fetchManifest(ctx, latestURL+manifestName())
	if err != nil {
		return err
	}
	if version != "dev" && compareVersions(m.Version, version) <= 0 {
		if !*quiet {
			fmt.Printf("voiddrop %s is the newest.\n", version)
		}
		return nil
	}
	if *check {
		fmt.Printf("voiddrop %s is out (this is %s). voiddrop update installs it.\n", m.Version, version)
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	fmt.Printf("Updating voiddrop %s to %s…\n", version, m.Version)
	if err := install(ctx, m, exe, publicKey); err != nil {
		return err
	}
	fmt.Printf("Updated to %s.\n", m.Version)
	restartService()
	return nil
}

func fetchManifest(ctx context.Context, url string) (serverManifest, error) {
	var m serverManifest
	body, err := get(ctx, url, 1<<20)
	if errors.Is(err, errNotFound) {
		return m, errors.New("checking for updates: the newest release has no server version")
	}
	if err != nil {
		return m, fmt.Errorf("checking for updates: %w", err)
	}
	defer body.Close()
	if err := json.NewDecoder(body).Decode(&m); err != nil {
		return m, fmt.Errorf("checking for updates: %w", err)
	}
	if m.Version == "" || m.URL == "" || m.Signature == "" {
		return m, errors.New("checking for updates: the release's manifest is incomplete")
	}
	return m, nil
}

// install downloads m's archive next to exe, checks its signature with
// the key pub, and puts its voiddrop in exe's place.
func install(ctx context.Context, m serverManifest, exe, pub string) error {
	body, err := get(ctx, m.URL, 512<<20)
	if err != nil {
		return err
	}
	defer body.Close()
	dir := filepath.Dir(exe)
	archive, err := os.CreateTemp(dir, ".voiddrop-update-*.tar.gz")
	if err != nil {
		return fmt.Errorf("can't write next to %s: %w (run it as the user that installed it)", exe, err)
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(archive, h), body)
	if err != nil {
		return err
	}
	if m.Size > 0 && n != m.Size {
		return fmt.Errorf("the download is %d bytes, not %d", n, m.Size)
	}
	if err := verifyWith(pub, h.Sum(nil), m.Signature); err != nil {
		return err
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}
	bin, err := os.CreateTemp(dir, ".voiddrop-new-*")
	if err != nil {
		return err
	}
	defer os.Remove(bin.Name())
	if err := extract(archive, "voiddrop", bin); err != nil {
		bin.Close()
		return err
	}
	if err := bin.Chmod(0o755); err != nil {
		bin.Close()
		return err
	}
	if err := bin.Close(); err != nil {
		return err
	}
	return os.Rename(bin.Name(), exe)
}

// verify checks that signature is the update key's, of digest.
func verify(digest []byte, signature string) error { return verifyWith(publicKey, digest, signature) }

func verifyWith(pub string, digest []byte, signature string) error {
	key, err := base64.StdEncoding.DecodeString(pub)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("the update key is broken")
	}
	sig, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || !ed25519.Verify(ed25519.PublicKey(key), digest, sig) {
		return errors.New("the update is not signed with VoidDrop's key: not installing it")
	}
	return nil
}

// extract copies the file called name out of a .tar.gz.
func extract(r io.Reader, name string, w io.Writer) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("the update has no %s", name)
		}
		if err != nil {
			return err
		}
		if filepath.Base(hd.Name) == name && hd.Typeflag == tar.TypeReg {
			_, err = io.Copy(w, io.LimitReader(tr, 512<<20))
			return err
		}
	}
}

func get(ctx context.Context, url string, limit int64) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "voiddrop-server/"+version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(resp.Body, limit), resp.Body}, nil
}

// restartService restarts the voiddrop service, if one runs, so the new
// version takes over.
func restartService() {
	args := []string{"--user", "try-restart", "voiddrop.service"}
	if os.Geteuid() == 0 {
		args = args[1:]
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		fmt.Println("Restart voiddrop serve to use it.")
		return
	}
	if err := exec.Command("systemctl", args...).Run(); err != nil {
		fmt.Println("Restart voiddrop serve to use it.")
	}
}

// compareVersions compares versions such as 0.1.4 and 0.2.0 part by part,
// numerically.
func compareVersions(a, b string) int {
	pa := strings.Split(strings.TrimPrefix(a, "v"), ".")
	pb := strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := range max(len(pa), len(pb)) {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(strings.SplitN(pa[i], "-", 2)[0])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(strings.SplitN(pb[i], "-", 2)[0])
		}
		if x != y {
			return x - y
		}
	}
	return 0
}
