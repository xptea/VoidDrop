package system

import (
	"context"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/receiver"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// Remote is app.Transport over Tailscale: VoidDrop's receiver on the
// other device, at its Tailscale address.
type Remote struct{}

func (Remote) Send(ctx context.Context, addr string, its []model.Item, plan app.SendPlan, progress func(done, total int64)) error {
	var total int64
	var plain, clipped, only []string
	for _, it := range its {
		switch it.Kind {
		case model.TextItem:
			total += int64(len(it.Text))
		case model.ImageItem:
			if info, err := os.Stat(it.Path); err == nil {
				total += info.Size()
			}
		default:
			total += receiver.Size([]string{it.Path})
			switch {
			case plan.Only:
				only = append(only, it.Path)
			case plan.Clip[it.Kind]:
				clipped = append(clipped, it.Path)
			default:
				plain = append(plain, it.Path)
			}
		}
	}
	var done atomic.Int64
	c := &receiver.Client{Addr: addr, Sent: func(n int64) {
		progress(min(done.Add(n), total), total)
	}}
	opts := func(clip bool) receiver.SendOptions {
		return receiver.SendOptions{Dest: plan.Dest, Only: plan.Only, Clip: clip && !plan.Only}
	}
	for _, it := range its {
		var err error
		switch it.Kind {
		case model.TextItem:
			_, err = c.SendText(ctx, it.Text, opts(plan.Clip[model.TextItem]))
		case model.ImageItem:
			var data []byte
			if data, err = os.ReadFile(it.Path); err == nil {
				_, err = c.SendImage(ctx, data, it.Name, opts(plan.Clip[model.ImageItem]))
			}
		}
		if err != nil {
			return err
		}
	}
	for _, group := range []struct {
		paths []string
		clip  bool
	}{{plain, false}, {clipped, true}, {only, false}} {
		if len(group.paths) == 0 {
			continue
		}
		if _, err := c.SendFiles(ctx, group.paths, opts(group.clip)); err != nil {
			return err
		}
	}
	progress(total, total)
	return nil
}

func (Remote) Folders(ctx context.Context, addr, rel string) ([]receiver.FolderInfo, error) {
	return (&receiver.Client{Addr: addr}).Folders(ctx, rel)
}

func (Remote) NewFolder(ctx context.Context, addr, rel string) error {
	return (&receiver.Client{Addr: addr}).NewFolder(ctx, rel)
}

func (Remote) RenameFolder(ctx context.Context, addr, from, to string) error {
	return (&receiver.Client{Addr: addr}).RenameFolder(ctx, from, to)
}

// peersEvery is how often the devices are read again.
const peersEvery = 10 * time.Second

// StartPeers keeps the devices those of my account on Tailscale, online
// while VoidDrop on them answers, until VoidDrop quits.
func StartPeers(st *app.State) {
	wake := make(chan struct{}, 1)
	st.Rescan = func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	}
	go func() {
		for {
			wait := peersEvery
			if !syncPeers(st) {
				wait = time.Second // the window isn't up yet
			}
			select {
			case <-time.After(wait):
			case <-wake:
			}
		}
	}()
}

func syncPeers(st *app.State) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	status, nodes, err := tailnet.ReadPeers(ctx)
	cancel()
	if err != nil || status.State != tailnet.Running {
		if err != nil {
			log.Print("peers: ", err)
		}
		return st.Post(func() {
			st.Net.Status.Set(status)
			st.SyncPeers(0, nil, nil)
		})
	}
	running := probe(status.UserID, nodes)
	return st.Post(func() {
		st.Net.Status.Set(status)
		st.SyncPeers(status.UserID, nodes, running)
	})
}

// probe asks VoidDrop on each of my devices online whether it runs.
func probe(self int64, nodes []tailnet.Node) map[string]bool {
	running := map[string]bool{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, n := range nodes {
		if n.UserID != self || !n.Online || n.IPv4 == "" {
			continue
		}
		wg.Go(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			h, err := (&receiver.Client{Addr: n.IPv4}).Hello(ctx)
			cancel()
			if err == nil && h.App == "VoidDrop" {
				mu.Lock()
				running[n.ID] = true
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	return running
}
