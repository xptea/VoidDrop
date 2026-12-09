// Command voiddrop is VoidDrop for a computer with no screen, such as a
// VPS or a Raspberry Pi: it receives what your devices send it, sends files
// and text to them, and updates itself. It shows up in the VoidDrop app on
// your other computers as a server.
//
// It is built on its own, without MyGo's UI, as one static binary:
//
//	CGO_ENABLED=0 go build -o voiddrop ./cmd/voiddrop-server
package main

import (
	"fmt"
	"os"
)

// version is set by the release build (-ldflags "-X main.version=0.2.0").
var version = "dev"

const usage = `VoidDrop for servers: send files and text between your computers over Tailscale.

Usage:
  voiddrop serve [--dir DIR]          receive sends, until stopped (the service runs this)
  voiddrop devices                    list the devices of your tailnet, and which run VoidDrop
  voiddrop send DEVICE PATH...        send files and folders
  voiddrop send DEVICE --text TEXT    send text; with no PATH or --text, it reads stdin
  voiddrop allow DEVICE|LOGIN         let another person's device send, or all of a login's
  voiddrop block DEVICE               refuse a device
  voiddrop forget DEVICE|LOGIN        drop an allow or a block
  voiddrop allowed                    list who may send
  voiddrop update [--check]           update to the newest release
  voiddrop version

Sends land in ~/VoidDrop unless serve is given --dir.
voiddrop help COMMAND (or voiddrop COMMAND --help) says more of each command.
https://github.com/xptea/voiddrop
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	if _, ok := helps[cmd]; ok && wantsHelp(args) {
		args, cmd = []string{cmd}, "help"
	}
	var err error
	switch cmd {
	case "serve":
		err = serve(args)
	case "devices":
		err = devices(args)
	case "send":
		err = send(args)
	case "allow":
		err = allow(args, true)
	case "block":
		err = allow(args, false)
	case "forget":
		err = forget(args)
	case "allowed":
		err = allowed(args)
	case "update":
		err = update(args)
	case "version", "--version", "-v":
		fmt.Println("voiddrop", version)
	case "help", "--help", "-h":
		err = help(args)
	default:
		fmt.Fprintf(os.Stderr, "voiddrop: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "voiddrop:", err)
		os.Exit(1)
	}
}
