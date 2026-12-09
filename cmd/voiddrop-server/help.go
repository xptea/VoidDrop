package main

import (
	"fmt"
	"slices"
)

// helps is each command's full help, for `voiddrop help COMMAND` and
// `voiddrop COMMAND --help`.
var helps = map[string]string{
	"serve": `voiddrop serve [--dir DIR]

Receives what your devices send, until stopped. The service the install
script sets up runs this, so you rarely run it yourself.

  --dir DIR   where sends land (default ~/VoidDrop)

Your own devices, those of this server's Tailscale account, may send and
choose a folder under this server's home. Anyone else is refused until
you run voiddrop allow; the log says what to run. Read the log with:

  journalctl --user -u voiddrop -f     (installed as a user)
  journalctl -u voiddrop -f            (installed as root)
`,
	"devices": `voiddrop devices

Lists the devices of your tailnet: whose each one is, and whether VoidDrop
is running there ("ready"), it's on but VoidDrop isn't running ("not
running"), or it's offline. Use a name from here with send and allow.
`,
	"send": `voiddrop send DEVICE PATH...
voiddrop send DEVICE --text TEXT
COMMAND | voiddrop send DEVICE

Sends files and folders, or text, to a device running VoidDrop. DEVICE is
its name from voiddrop devices, or the start of it ("seth-lap" for
seth-laptop), or its Tailscale IP.

  --text TEXT   send this text; with no PATH and no --text, text is read
                from what's piped in
  --clip        also put it on the device's clipboard
  --only        put it on the device's clipboard only, saving nothing
  --to FOLDER   save into FOLDER under the device's home, as
                Pictures/Drops (your own devices only; default Downloads)

Examples:
  voiddrop send seth-laptop backup.tar.gz
  voiddrop send seth-laptop ./logs --to Documents/Logs
  journalctl -n 100 | voiddrop send seth-laptop --clip
`,
	"allow": `voiddrop allow DEVICE
voiddrop allow LOGIN

Lets another person's device send to this server. Its sends land in
~/VoidDrop; it can't choose a folder.

With a login (anything with an @, as you@example.com), every device of that
Tailscale account counts as this server's own: they send without asking
and may choose a folder. A server tagged in Tailscale belongs to no
account, so this is how you let your own devices in:

  voiddrop allow you@example.com

A running voiddrop serve picks the change up in a couple of seconds.
`,
	"block": `voiddrop block DEVICE

Refuses a device, even one that was allowed. voiddrop forget undoes it.
`,
	"forget": `voiddrop forget DEVICE|LOGIN

Drops what voiddrop allow or block said of a device or login.
`,
	"allowed": `voiddrop allowed

Lists the logins and devices allowed, and the devices blocked. The list is
kept in ~/.VoidDrop/server.json.
`,
	"update": `voiddrop update [--check]

Updates voiddrop to the newest release, checking it's signed with
VoidDrop's key, and restarts the service. The install script also sets up
a daily update, so you only need this to update right away.

  --check   only say whether there's a newer version
  --quiet   say nothing when it's up to date
`,
	"version": `voiddrop version

Prints the version.
`,
}

// wantsHelp reports whether args ask for help.
func wantsHelp(args []string) bool {
	return slices.ContainsFunc(args, func(a string) bool { return a == "-h" || a == "--help" || a == "-help" })
}

// help prints the help of the command named in args, or the overview.
func help(args []string) error {
	if len(args) == 0 {
		fmt.Print(usage)
		return nil
	}
	h, ok := helps[args[0]]
	if !ok {
		return fmt.Errorf("no command %q: voiddrop help lists them", args[0])
	}
	fmt.Print(h)
	return nil
}
