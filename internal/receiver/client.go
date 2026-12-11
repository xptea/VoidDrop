package receiver

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Client sends to VoidDrop on another device of the tailnet.
type Client struct {
	HTTP *http.Client // nil: http.DefaultClient
	// Addr is the device's address, its Tailscale IP or MagicDNS name;
	// the port is Port unless it says one.
	Addr string
	// Sent, if set, gets the bytes of content as they go out, from the
	// goroutine sending them.
	Sent func(n int64)
}

// counter counts what goes through it for Client.Sent.
type counter struct {
	w    io.Writer
	r    io.Reader
	sent func(int64)
}

func (c counter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	if c.sent != nil && n > 0 {
		c.sent(int64(n))
	}
	return n, err
}

func (c counter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if c.sent != nil && n > 0 {
		c.sent(int64(n))
	}
	return n, err
}

// SendOptions say where a send goes on the other device.
type SendOptions struct {
	Dest string // a folder under its home, "" for Downloads
	Clip bool   // also put it on its clipboard
	Only bool   // put it on its clipboard only, saving nothing
}

// Result is what the other device saved.
type Result struct {
	Saved     []string `json:"saved"`
	Clipboard bool     `json:"clipboard"`
}

func (c *Client) url(route string, q url.Values) string {
	host := c.Addr
	if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(host, fmt.Sprint(Port))
	}
	u := url.URL{Scheme: "http", Host: host, Path: route, RawQuery: q.Encode()}
	return u.String()
}

func (o SendOptions) query() url.Values {
	q := url.Values{}
	if o.Dest != "" {
		q.Set("dest", filepath.ToSlash(o.Dest))
	}
	if o.Clip {
		q.Set("clip", "1")
	}
	if o.Only {
		q.Set("only", "1")
	}
	return q
}

func (c *Client) do(req *http.Request, out any) error {
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	res, err := h.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return &SendError{Status: res.StatusCode, Msg: strings.TrimSpace(string(msg))}
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// SendError is the other device turning a send down.
type SendError struct {
	Status int
	Msg    string
}

func (e *SendError) Error() string { return fmt.Sprintf("voiddrop: %d %s", e.Status, e.Msg) }

// Hello asks whether the device runs VoidDrop, and what it is.
func (c *Client) Hello(ctx context.Context) (Hello, error) {
	var h Hello
	req, err := http.NewRequestWithContext(ctx, "GET", c.url("/v1/hello", nil), nil)
	if err == nil {
		err = c.do(req, &h)
	}
	return h, err
}

// SendFiles sends files and folders, whole, as a tar stream.
func (c *Client) SendFiles(ctx context.Context, paths []string, o SendOptions) (Result, error) {
	return c.SendBatch(ctx, paths, nil, o)
}

// Attachment is a file held in memory, such as a clipboard snapshot.
type Attachment struct {
	Name string
	Data []byte
}

// SendBatch transfers disk files and pasted items in one file list so
// a single paste can recover all of them.
func (c *Client) SendBatch(ctx context.Context, paths []string, extra []Attachment, o SendOptions) (Result, error) {
	pr, pw := io.Pipe()
	go func() { pw.CloseWithError(writeTar(pw, paths, extra, c.Sent)) }()
	req, err := http.NewRequestWithContext(ctx, "POST", c.url("/v1/files", o.query()), pr)
	if err != nil {
		pr.Close()
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/x-tar")
	var res Result
	err = c.do(req, &res)
	pr.Close()
	return res, err
}

// SendText sends text.
func (c *Client) SendText(ctx context.Context, text string, o SendOptions) (Result, error) {
	return c.sendBytes(ctx, "/v1/text", o.query(), []byte(text), "text/plain; charset=utf-8")
}

// SendImage sends a PNG, saved as name.
func (c *Client) SendImage(ctx context.Context, png []byte, name string, o SendOptions) (Result, error) {
	q := o.query()
	q.Set("name", name)
	return c.sendBytes(ctx, "/v1/image", q, png, "image/png")
}

func (c *Client) sendBytes(ctx context.Context, route string, q url.Values, data []byte, typ string) (Result, error) {
	body := counter{r: bytes.NewReader(data), sent: c.Sent}
	req, err := http.NewRequestWithContext(ctx, "POST", c.url(route, q), body)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", typ)
	req.ContentLength = int64(len(data))
	var res Result
	return res, c.do(req, &res)
}

// writeTar writes each path, a file or a folder with all it holds, under
// its own name. Links inside folders are left out.
func writeTar(w io.Writer, paths []string, extra []Attachment, sent func(int64)) error {
	tw := tar.NewWriter(w)
	// Files from different folders and repeated pastes can share a name.
	// Reserve each top-level name once, including on case-insensitive disks.
	used := make(map[string]bool)
	reserve := func(name string) string {
		ext := filepath.Ext(name)
		base := strings.TrimSuffix(name, ext)
		for i := 2; used[strings.ToLower(name)]; i++ {
			name = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		used[strings.ToLower(name)] = true
		return name
	}
	for _, p := range paths {
		p = filepath.Clean(p)
		top := reserve(filepath.Base(p))
		err := filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(p, path)
			if err != nil {
				return err
			}
			h, err := tar.FileInfoHeader(info, "")
			if err != nil {
				return err
			}
			h.Name = filepath.ToSlash(filepath.Join(top, rel))
			if d.IsDir() {
				h.Name += "/"
			}
			h.Uname, h.Gname, h.Uid, h.Gid = "", "", 0, 0
			if err := tw.WriteHeader(h); err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(counter{w: tw, sent: sent}, f)
			return err
		})
		if err != nil {
			return err
		}
	}
	for _, file := range extra {
		h := &tar.Header{Name: reserve(filepath.Base(file.Name)), Mode: 0o600, Size: int64(len(file.Data))}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if _, err := (counter{w: tw, sent: sent}).Write(file.Data); err != nil {
			return err
		}
	}
	return tw.Close()
}

// Folders lists the folders in rel, a folder under the device's home
// ("" for home), each with the folders in it.
func (c *Client) Folders(ctx context.Context, rel string) ([]FolderInfo, error) {
	q := url.Values{"path": {filepath.ToSlash(rel)}}
	req, err := http.NewRequestWithContext(ctx, "GET", c.url("/v1/folders", q), nil)
	if err != nil {
		return nil, err
	}
	var out struct{ Folders []FolderInfo }
	return out.Folders, c.do(req, &out)
}

// NewFolder makes the folder rel under the device's home.
func (c *Client) NewFolder(ctx context.Context, rel string) error {
	return c.post(ctx, "/v1/folders", url.Values{"path": {filepath.ToSlash(rel)}})
}

// RenameFolder renames the folder from to to, both under the device's
// home and in the same folder.
func (c *Client) RenameFolder(ctx context.Context, from, to string) error {
	return c.post(ctx, "/v1/folders/rename", url.Values{"from": {filepath.ToSlash(from)}, "to": {filepath.ToSlash(to)}})
}

func (c *Client) post(ctx context.Context, route string, q url.Values) error {
	req, err := http.NewRequestWithContext(ctx, "POST", c.url(route, q), nil)
	if err != nil {
		return err
	}
	var out map[string]any
	return c.do(req, &out)
}

// Size is how many bytes of content sending paths sends.
func Size(paths []string) int64 {
	var n int64
	for _, p := range paths {
		filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				if info, err := d.Info(); err == nil {
					n += info.Size()
				}
			}
			return nil
		})
	}
	return n
}
