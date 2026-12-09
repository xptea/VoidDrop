package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/xptea/voiddrop/internal/receiver"
)

// send sends files and folders, or text, to a device running VoidDrop.
func send(args []string) error {
	fs := flag.NewFlagSet("send", flag.ContinueOnError)
	text := fs.String("text", "", "send this text instead of files")
	clip := fs.Bool("clip", false, "also put it on the device's clipboard")
	only := fs.Bool("only", false, "put it on the device's clipboard only, saving nothing")
	to := fs.String("to", "", "a folder under the device's home to save into, as Pictures/Drops (your own devices only)")
	if len(args) == 0 {
		return errors.New("send needs a device: voiddrop send DEVICE PATH...")
	}
	// The device comes first; flags may come before or after the paths.
	dev, rest := args[0], args[1:]
	var paths []string
	for len(rest) > 0 {
		if err := fs.Parse(rest); err != nil {
			return err
		}
		rest = fs.Args()
		if len(rest) > 0 {
			paths = append(paths, rest[0])
			rest = rest[1:]
		}
	}
	readText := *text != ""
	if len(paths) == 0 && !readText {
		if isTerminal(os.Stdin) {
			return errors.New("nothing to send: give files, --text, or pipe text in")
		}
		data, err := io.ReadAll(io.LimitReader(os.Stdin, 16<<20))
		if err != nil {
			return err
		}
		*text, readText = string(data), true
	}
	if readText && len(paths) > 0 {
		return errors.New("send files or text, not both")
	}
	for i, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		if _, err := os.Stat(abs); err != nil {
			return err
		}
		paths[i] = abs
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	rctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	_, nodes, err := tailnetNow(rctx)
	cancel()
	if err != nil {
		return err
	}
	n, err := findDevice(nodes, dev)
	if err != nil {
		return err
	}
	if !n.Online {
		return fmt.Errorf("%s is offline", n.Name)
	}
	var sent atomic.Int64
	c := &receiver.Client{Addr: n.IPv4, Sent: func(k int64) { sent.Add(k) }}
	hctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	_, err = c.Hello(hctx)
	cancel()
	if err != nil {
		return fmt.Errorf("VoidDrop isn't running on %s", n.Name)
	}
	o := receiver.SendOptions{Dest: *to, Clip: *clip && !*only, Only: *only}

	if readText {
		_, err = c.SendText(ctx, *text, o)
		if err == nil {
			fmt.Printf("Sent text to %s\n", n.Name)
		}
		return explain(n.Name, err)
	}
	total := receiver.Size(paths)
	done := make(chan struct{})
	if isTerminal(os.Stderr) {
		go showProgress(done, &sent, total)
	}
	res, err := c.SendFiles(ctx, paths, o)
	close(done)
	if err != nil {
		return explain(n.Name, err)
	}
	fmt.Printf("Sent %d items to %s\n", len(paths), n.Name)
	_ = res
	return nil
}

// showProgress keeps a line on stderr of how far the send is.
func showProgress(done <-chan struct{}, sent *atomic.Int64, total int64) {
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-done:
			fmt.Fprint(os.Stderr, "\r\033[K")
			return
		case <-tick.C:
			if total > 0 {
				fmt.Fprintf(os.Stderr, "\r%3d%%  %s of %s", sent.Load()*100/total, size(sent.Load()), size(total))
			}
		}
	}
}

func size(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

// explain says in words why a send failed.
func explain(name string, err error) error {
	var se *receiver.SendError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return errors.New("stopped")
	case errors.As(err, &se) && se.Status == 403:
		return fmt.Errorf("%s didn't let it in: it asks first, or it blocked this device", name)
	case errors.As(err, &se) && se.Status == 503:
		return fmt.Errorf("%s isn't receiving right now", name)
	}
	return fmt.Errorf("couldn't send to %s: %w", name, err)
}
