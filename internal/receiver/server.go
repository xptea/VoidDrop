package receiver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xptea/voiddrop/internal/clipstage"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// Port is where VoidDrop listens, on the Tailscale address only.
const Port = 47100

// recheck is how often Run reads Tailscale's status.
var recheck = 15 * time.Second

// AskTimeout is how long a send from a new device waits for your answer.
const AskTimeout = 2 * time.Minute

// Clipboard is what the receiver puts on this computer's clipboard.
type Clipboard interface {
	SetText(text string) error
	SetImage(png []byte) error
	SetFiles(paths []string) error
}

// Receipt tells what came in.
type Receipt struct {
	From  tailnet.Peer
	Kind  string   // "files", "text" or "image"
	Paths []string // what was saved, none for clipboard only
	Clip  bool     // it was put on the clipboard
}

// Server takes sends from the tailnet. Set its fields before Serve.
type Server struct {
	// WhoIs says which device and account an address belongs to.
	WhoIs func(ctx context.Context, addr string) (tailnet.Peer, error)
	Trust *Trust
	// Ask asks you whether p, of another account, may send. It returns an
	// error when you didn't answer: the send is refused, and it asks again
	// next time.
	Ask func(ctx context.Context, p tailnet.Peer) (bool, error)
	// Downloads is where things land unless one of my devices names a
	// folder under Home.
	Home, Downloads string
	Stage           *clipstage.Stager
	Clip            Clipboard
	Received        func(Receipt)
	// Name and OS describe this computer to my devices.
	Name, OS string
	// Headless says, in Hello, that it runs with no screen.
	Headless bool
	// Owner, if set, says whether a login's devices count as this
	// computer's own: a server tagged in Tailscale belongs to no account,
	// so its owner's devices would be strangers to it.
	Owner func(login string) bool

	self      atomic.Int64 // the account this computer is logged in as
	receiving atomic.Bool
	asks      sync.Map // device ID → *pendingAsk
}

type pendingAsk struct {
	done  chan struct{}
	allow bool
	err   error
}

// SetSelf sets the account this computer is logged in as.
func (s *Server) SetSelf(userID int64) { s.self.Store(userID) }

// SetReceiving lets sends in, or refuses all of them.
func (s *Server) SetReceiving(on bool) { s.receiving.Store(on) }

type peerKey struct{}

// Handler is the server's routes, behind the gate.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/hello", s.hello)
	mux.HandleFunc("POST /v1/files", s.files)
	mux.HandleFunc("POST /v1/text", s.text)
	mux.HandleFunc("POST /v1/image", s.image)
	mux.HandleFunc("GET /v1/folders", s.folders)
	mux.HandleFunc("POST /v1/folders", s.newFolder)
	mux.HandleFunc("POST /v1/folders/rename", s.renameFolder)
	return s.gate(mux)
}

// gate lets a request through only from a device the trust allows.
func (s *Server) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !inTailnet(r.RemoteAddr) {
			http.Error(w, "not from the tailnet", http.StatusForbidden)
			return
		}
		if !s.receiving.Load() {
			http.Error(w, "not receiving", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		p, err := s.WhoIs(ctx, r.RemoteAddr)
		cancel()
		if err != nil {
			http.Error(w, "unknown device", http.StatusForbidden)
			return
		}
		v := s.Trust.Judge(s.self.Load(), p)
		if s.isMine(p) {
			v = Allow
		}
		switch {
		case v == Refuse:
			http.Error(w, "blocked", http.StatusForbidden)
			return
		case v == Ask && r.URL.Path == "/v1/hello":
			// Looking for VoidDrop asks nothing: only a send does.
			writeJSON(w, s.helloOf(false))
			return
		case v == Ask:
			if !s.askOnce(r.Context(), p) {
				http.Error(w, "not allowed", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), peerKey{}, p)))
	})
}

// askOnce asks you about p, once for all its requests waiting together,
// and remembers the answer.
func (s *Server) askOnce(ctx context.Context, p tailnet.Peer) bool {
	if s.Ask == nil {
		return false
	}
	a := &pendingAsk{done: make(chan struct{})}
	if was, loaded := s.asks.LoadOrStore(p.ID, a); loaded {
		a = was.(*pendingAsk)
		select {
		case <-a.done:
			return a.err == nil && a.allow
		case <-ctx.Done():
			return false
		}
	}
	actx, cancel := context.WithTimeout(context.Background(), AskTimeout)
	a.allow, a.err = s.Ask(actx, p)
	cancel()
	if a.err == nil {
		s.Trust.Decide(p, a.allow)
	}
	s.asks.Delete(p.ID)
	close(a.done)
	return a.err == nil && a.allow
}

// inTailnet reports whether an address is one Tailscale gives devices.
func inTailnet(addr string) bool {
	ap, err := netip.ParseAddrPort(addr)
	if err != nil {
		return false
	}
	ip := ap.Addr().Unmap()
	return netip.MustParsePrefix("100.64.0.0/10").Contains(ip) ||
		netip.MustParsePrefix("fd7a:115c:a1e0::/48").Contains(ip)
}

func peerOf(r *http.Request) tailnet.Peer {
	p, _ := r.Context().Value(peerKey{}).(tailnet.Peer)
	return p
}

// mine reports whether the request is from a device of my own account,
// or of an owner's.
func (s *Server) mine(r *http.Request) bool { return s.isMine(peerOf(r)) }

func (s *Server) isMine(p tailnet.Peer) bool {
	self := s.self.Load()
	return self != 0 && p.UserID == self || p.Login != "" && s.Owner != nil && s.Owner(p.Login)
}

// destOf is the folder a request saves into: Downloads, or the folder
// under Home one of my devices names, as "Pictures/Drops". Other
// accounts' devices always save into Downloads.
func (s *Server) destOf(r *http.Request) (string, error) {
	rel := r.URL.Query().Get("dest")
	if rel == "" || !s.mine(r) {
		return s.Downloads, nil
	}
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("refused folder %q", rel)
	}
	return filepath.Join(s.Home, local), nil
}

func flag(r *http.Request, name string) bool { return r.URL.Query().Get(name) == "1" }

func (s *Server) hello(w http.ResponseWriter, r *http.Request) {
	h := s.helloOf(true)
	h.Yours = s.mine(r)
	writeJSON(w, h)
}

// Hello is what VoidDrop tells a device looking for it.
type Hello struct {
	App     string `json:"app"` // "VoidDrop"
	Name    string `json:"name"`
	OS      string `json:"os"`
	Allowed bool   `json:"allowed"` // false: a send asks first
	// Headless is VoidDrop on a server with no screen (voiddrop serve):
	// no clipboard, and no one to ask.
	Headless bool `json:"headless,omitempty"`
	// Yours says the asking device counts as this computer's own: the same
	// account, or an owner's (voiddrop allow you@example.com).
	Yours bool `json:"yours,omitempty"`
}

func (s *Server) helloOf(allowed bool) Hello {
	return Hello{App: "VoidDrop", Name: s.Name, OS: s.OS, Allowed: allowed, Headless: s.Headless}
}

// files takes a tar stream of files and folders. ?only=1 puts them on
// the clipboard only, as cut, staged where a paste moves them; ?clip=1
// saves them and also puts them on the clipboard.
func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	rc := Receipt{From: peerOf(r), Kind: "files"}
	if flag(r, "only") && s.Stage != nil {
		batch, err := s.Stage.NewBatch()
		if err == nil {
			err = extract(r.Body, batch)
		}
		if err == nil {
			err = s.Stage.Offer(batch)
		}
		if err != nil {
			if batch != "" {
				s.Stage.Discard(batch)
			}
			fail(w, err)
			return
		}
		rc.Clip = true
		s.done(w, rc)
		return
	}
	dest, err := s.destOf(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	rc.Paths, err = receiveInto(r.Body, dest)
	if err != nil {
		fail(w, err)
		return
	}
	if flag(r, "clip") && s.Clip != nil {
		rc.Clip = s.Clip.SetFiles(rc.Paths) == nil
	}
	s.done(w, rc)
}

// text takes text: onto the clipboard with ?clip=1 or ?only=1, and saved
// as a .txt file unless ?only=1.
func (s *Server) text(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	s.small(w, r, Receipt{From: peerOf(r), Kind: "text"}, data,
		"Text "+time.Now().Format("2006-01-02 15.04.05")+".txt",
		func() error { return s.Clip.SetText(string(data)) })
}

// image takes an image file, as text is taken; ?name= names its file.
// The clipboard gets it as a PNG.
func (s *Server) image(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
		return
	}
	name := filepath.Base(filepath.FromSlash(r.URL.Query().Get("name")))
	if name == "." || name == string(filepath.Separator) || !filepath.IsLocal(name) {
		name = "Image " + time.Now().Format("2006-01-02 15.04.05") + ".png"
	}
	s.small(w, r, Receipt{From: peerOf(r), Kind: "image"}, data, name,
		func() error {
			png, err := asPNG(data)
			if err != nil {
				return err
			}
			return s.Clip.SetImage(png)
		})
}

func (s *Server) small(w http.ResponseWriter, r *http.Request, rc Receipt, data []byte, name string, clip func() error) {
	// With no clipboard, as on a server, clipboard only saves it instead.
	only := flag(r, "only") && s.Clip != nil
	if (only || flag(r, "clip")) && s.Clip != nil {
		err := clip()
		if err != nil && only {
			fail(w, err)
			return
		}
		// Saved, it still comes when the clipboard can't take it.
		rc.Clip = err == nil
	}
	if !only {
		dest, err := s.destOf(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		p, err := saveBytes(data, dest, name)
		if err != nil {
			fail(w, err)
			return
		}
		rc.Paths = []string{p}
	}
	s.done(w, rc)
}

func (s *Server) done(w http.ResponseWriter, rc Receipt) {
	if s.Received != nil {
		s.Received(rc)
	}
	names := make([]string, len(rc.Paths))
	for i, p := range rc.Paths {
		names[i] = filepath.Base(p)
	}
	writeJSON(w, map[string]any{"saved": names, "clipboard": rc.Clip})
}

func fail(w http.ResponseWriter, err error) {
	log.Print("receive: ", err)
	code := http.StatusInternalServerError
	if strings.HasPrefix(err.Error(), "receiver: refused") {
		code = http.StatusBadRequest
	}
	http.Error(w, err.Error(), code)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// Run keeps the server listening on this computer's Tailscale address,
// as read reports it, until ctx ends: it starts once Tailscale runs,
// stops while it doesn't, and moves when the address changes.
func (s *Server) Run(ctx context.Context, read func(context.Context) (tailnet.Status, error)) {
	var srv *http.Server
	var at string
	stop := func() {
		if srv != nil {
			srv.Close()
			srv, at = nil, ""
		}
	}
	defer stop()
	for {
		rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		st, err := read(rctx)
		cancel()
		want := ""
		if err == nil && st.State == tailnet.Running && st.IPv4 != "" {
			s.SetSelf(st.UserID)
			want = net.JoinHostPort(st.IPv4, fmt.Sprint(Port))
		}
		if want != at {
			stop()
			if want != "" {
				if ln, err := net.Listen("tcp", want); err != nil {
					log.Print("receiver: ", err)
				} else {
					srv = &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
					at = want
					go func(srv *http.Server) {
						if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
							log.Print("receiver: ", err)
						}
					}(srv)
					log.Print("receiver: listening on ", want)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(recheck):
		}
	}
}
