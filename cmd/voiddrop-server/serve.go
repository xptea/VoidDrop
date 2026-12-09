package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// serve receives sends on the Tailscale address until stopped. It has no
// one to ask: a device of another account is refused until
// `voiddrop allow` lets it in.
func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	dir := fs.String("dir", "", "where sends land (default ~/VoidDrop)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if *dir == "" {
		*dir = filepath.Join(home, "VoidDrop")
	}
	if *dir, err = filepath.Abs(*dir); err != nil {
		return err
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	var cur atomic.Pointer[config]
	cur.Store(&cfg)
	trust := receiver.NewTrust(cfg.Devices)
	host, _ := os.Hostname()
	srv := &receiver.Server{
		WhoIs:     tailnet.WhoIs,
		Trust:     trust,
		Ask:       refuse,
		Home:      home,
		Downloads: *dir,
		Received:  logReceipt,
		Name:      host,
		OS:        runtime.GOOS,
		Headless:  true,
		Owner:     func(login string) bool { return cur.Load().isOwner(login) },
	}
	srv.SetReceiving(true)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go watchConfig(ctx, func(c config) {
		cur.Store(&c)
		trust.Set(c.Devices)
		log.Print("settings changed: read them again")
	})
	log.Printf("voiddrop %s: sends land in %s", version, *dir)
	srv.Run(ctx, tailnet.Read)
	return nil
}

// refuse is serve's answer to a device of another account: no, with a
// hint. It is an error, not a block, so the device is asked about again
// next time.
func refuse(_ context.Context, p tailnet.Peer) (bool, error) {
	who := p.Login
	if who == "" {
		who = "a tagged device"
	}
	log.Printf("refused %s (%s): to let it send, run: voiddrop allow %s", p.Name, who, p.Name)
	if p.Login != "" {
		log.Printf("  or, to let all of %s's devices send: voiddrop allow %s", p.Login, p.Login)
	}
	return false, errors.New("no one to ask")
}

func logReceipt(r receiver.Receipt) {
	what := r.Kind
	if r.Kind == "files" {
		what = fmt.Sprintf("%d items", len(r.Paths))
	}
	where := ""
	if len(r.Paths) > 0 {
		where = " into " + filepath.Dir(r.Paths[0])
	}
	log.Printf("received %s from %s%s", what, r.From.Name, where)
}

// watchConfig calls changed with the config each time another command
// writes it.
func watchConfig(ctx context.Context, changed func(config)) {
	p, err := configPath()
	if err != nil {
		return
	}
	last := modTime(p)
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
		if t := modTime(p); !t.Equal(last) {
			last = t
			c, err := loadConfig()
			if err != nil {
				log.Print("settings: ", err)
				continue
			}
			changed(c)
		}
	}
}

func modTime(p string) time.Time {
	if info, err := os.Stat(p); err == nil {
		return info.ModTime()
	}
	return time.Time{}
}

// isTerminal reports whether f is a terminal rather than a pipe or file.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func lower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
