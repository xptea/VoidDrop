package system

import (
	"bufio"
	"crypto/rand"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

// clipboard is this computer's clipboard, as the receiver and clipstage
// take it.
//
// GNOME, and other Wayland desktops, ignore what an app puts on the
// clipboard while none of its windows has the focus, and VoidDrop is
// mostly in the tray when something comes in: text and files sent "to the
// clipboard" never got there. An X11 app may take the clipboard at any
// time, and the desktop hands it on to Wayland apps. So on Wayland, with
// XWayland, a copy of VoidDrop started on X11 holds the clipboard
// (HoldClipboard), until something else is copied.
type clipboard struct{}

func (clipboard) ReadFiles() ([]string, error) { return mygo.Clipboard.ReadFiles() }

func (c clipboard) SetText(text string) error { return c.Write(transfer.TextData(text)) }

func (c clipboard) SetImage(png []byte) error {
	return c.Write(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, png))))
}

func (c clipboard) SetFiles(paths []string) error {
	d, err := transfer.FileData(paths...)
	if err != nil {
		return err
	}
	return c.Write(d)
}

func (clipboard) Write(d transfer.Data) error {
	if holdOnX11() {
		err := holdElsewhere(d)
		if err == nil {
			return nil
		}
		log.Print("clipboard: ", err)
	}
	return mygo.Clipboard.Write(d)
}

// HoldClipboardArg starts VoidDrop as the copy that holds the clipboard.
const HoldClipboardArg = "--hold-clipboard"

// holdOnX11 tells that the clipboard is held by an X11 copy of VoidDrop.
func holdOnX11() bool {
	return runtime.GOOS == "linux" && os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("DISPLAY") != ""
}

// held is the clipboard as it goes to the copy that holds it.
type held struct {
	Items [][]heldRep
}

type heldRep struct {
	Format string
	Data   []byte
}

// holdElsewhere starts the copy of VoidDrop that holds d, and waits until
// it holds it.
func holdElsewhere(d transfer.Data) error {
	var h held
	for _, it := range d.Snapshot().Items() {
		var reps []heldRep
		for _, f := range it.Formats() {
			b, err := it.Read(f)
			if err != nil {
				return err
			}
			reps = append(reps, heldRep{string(f), b})
		}
		h.Items = append(h.Items, reps)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, HoldClipboardArg)
	cmd.Env = append(os.Environ(), "GDK_BACKEND=x11")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // it outlives the send, and even VoidDrop
	go func() {
		gob.NewEncoder(in).Encode(h)
		in.Close()
	}()
	answer := make(chan string, 1)
	go func() {
		line, _ := bufio.NewReader(out).ReadString('\n')
		answer <- strings.TrimSpace(line)
	}()
	select {
	case a := <-answer:
		if a != "ok" {
			return fmt.Errorf("the copy that holds the clipboard: %q", a)
		}
		return nil
	case <-time.After(10 * time.Second):
		cmd.Process.Kill()
		return errors.New("the copy that holds the clipboard didn't start")
	}
}

// heldMark marks what this copy put on the clipboard, to tell when
// something else replaces it.
const heldMark transfer.Format = "application/x-voiddrop-held"

// heldFor is the longest a copy holds the clipboard.
const heldFor = 24 * time.Hour

// HoldClipboard runs VoidDrop as the copy that holds the clipboard: it
// reads what to hold from stdin, says "ok" on stdout once it holds it, and
// quits once something else is copied.
func HoldClipboard() {
	var h held
	if err := gob.NewDecoder(io.LimitReader(os.Stdin, 1<<30)).Decode(&h); err != nil {
		fmt.Println("error:", err)
		return
	}
	var b [8]byte
	rand.Read(b[:])
	mark := hex.EncodeToString(b[:])
	var items []transfer.Item
	for i, reps := range h.Items {
		var rs []transfer.Representation
		for _, r := range reps {
			rs = append(rs, transfer.Bytes(transfer.Format(r.Format), r.Data))
		}
		if i == 0 {
			rs = append(rs, transfer.Bytes(heldMark, []byte(mark)))
		}
		items = append(items, transfer.NewItem(rs...))
	}
	mygo.App.WhenReady(func() {
		if err := mygo.Clipboard.Write(transfer.New(items...)); err != nil {
			fmt.Println("error:", err)
			mygo.App.Quit()
			return
		}
		fmt.Println("ok")
		mygo.Clipboard.OnChanged(func() {
			if got, err := mygo.Clipboard.ReadFormat(heldMark); err != nil || string(got) != mark {
				mygo.App.Quit()
			}
		})
		time.AfterFunc(heldFor, func() { mygo.RunOnMain(mygo.App.Quit) })
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Println("error:", err)
	}
}
