package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// tailnetNow reads this computer's status and the other devices, failing
// when Tailscale isn't up.
func tailnetNow(ctx context.Context) (tailnet.Status, []tailnet.Node, error) {
	st, nodes, err := tailnet.ReadPeers(ctx)
	switch {
	case st.State == tailnet.NotInstalled:
		return st, nil, errors.New("Tailscale isn't installed: https://tailscale.com/download")
	case st.State == tailnet.NeedsLogin:
		return st, nil, errors.New("Tailscale isn't signed in: run sudo tailscale up")
	case err != nil:
		return st, nil, fmt.Errorf("reading Tailscale: %w", err)
	case st.State != tailnet.Running:
		return st, nil, errors.New("Tailscale isn't running: run sudo tailscale up")
	}
	return st, nodes, nil
}

// probe asks each device online whether VoidDrop runs on it.
func probe(nodes []tailnet.Node) map[string]receiver.Hello {
	hellos := map[string]receiver.Hello{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, n := range nodes {
		if !n.Online || n.IPv4 == "" {
			continue
		}
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if h, err := (&receiver.Client{Addr: n.IPv4}).Hello(ctx); err == nil && h.App == "VoidDrop" {
				mu.Lock()
				hellos[n.ID] = h
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return hellos
}

func devices(args []string) error {
	if len(args) > 0 {
		return errors.New("devices takes no arguments")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	st, nodes, err := tailnetNow(ctx)
	if err != nil {
		return err
	}
	hellos := probe(nodes)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "DEVICE\tWHOSE\tVOIDDROP")
	for _, n := range nodes {
		whose := n.Owner
		switch {
		case n.Tagged:
			whose = "tagged"
		case n.UserID == st.UserID:
			whose = "yours"
		case whose == "":
			whose = n.OwnerLogin
		}
		state := "offline"
		if n.Online {
			state = "not running"
		}
		if h, ok := hellos[n.ID]; ok {
			state = "ready"
			if h.Headless {
				state = "ready (server)"
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", n.Name, whose, state)
	}
	return w.Flush()
}

// findDevice is the device of the tailnet called name: its machine name,
// the name it gives itself, or its address; or the one whose name starts
// with it.
func findDevice(nodes []tailnet.Node, name string) (tailnet.Node, error) {
	want := lower(name)
	var starts []tailnet.Node
	for _, n := range nodes {
		if lower(n.Name) == want || lower(n.HostName) == want || n.IPv4 == name || n.ID == name {
			return n, nil
		}
		if strings.HasPrefix(lower(n.Name), want) {
			starts = append(starts, n)
		}
	}
	switch len(starts) {
	case 1:
		return starts[0], nil
	case 0:
		return tailnet.Node{}, fmt.Errorf("no device on your tailnet is called %q (voiddrop devices lists them)", name)
	}
	var names []string
	for _, n := range starts {
		names = append(names, n.Name)
	}
	return tailnet.Node{}, fmt.Errorf("%q could be %s", name, strings.Join(names, ", "))
}
