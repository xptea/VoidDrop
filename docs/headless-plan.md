# Plan: VoidDrop on a server with no screen (VPS, Raspberry Pi)

Status: not started. Written 2026-12-08.

## The goal

Run VoidDrop on a machine with no desktop, such as a VPS or a Raspberry Pi
("Ras Server"). It shows up in the app on your other computers like any
device, so you can drop files on it, and it can send files and text back.

## What it looks like

Install, the same one-liner as the desktop:

```bash
curl -fsSL https://github.com/xptea/voiddrop/releases/latest/download/install.sh | sh
```

The installer sees there's no desktop, installs the command-line version and
sets it up as a service that starts on boot.

On the server:

```bash
voiddrop devices                            # my devices, and which are online
voiddrop send seth-laptop build.log         # send files or folders
cat error.txt | voiddrop send seth-laptop --text   # straight onto its clipboard
voiddrop allow some-device                  # let another person's device send
voiddrop update                             # update now
```

## Why it's doable

The parts that matter don't need a screen. `internal/receiver` and
`internal/tailnet` only use MyGo's `transfer` package, not its UI. The window
code (`internal/app`, `internal/views`, `model`) is what pulls in MyGo's UI,
and the server version doesn't need it.

## Steps, in order

1. **Receive.** A new `cmd/voiddrop-cli` (or a `voiddrop serve` command)
   that doesn't import MyGo's UI. It runs `receiver.Server`:
   - Files land in `~/VoidDrop`, or `--dir`.
   - No clipboard: `Clip` is nil, and a "clipboard only" send gets saved as
     a file.
   - Trust: my own devices can send. Other people's are refused until
     `voiddrop allow <device>`, since there's no popup to ask with. Kept in
     a small config file.
2. **Show it properly in the app.** The server says it's headless in its
   `Hello` answer, and the desktop app then:
   - gives it a server icon;
   - hides "Clipboard only" for it;
   - still shows its folders in the folder picker.
3. **Send.** `voiddrop devices` and `voiddrop send`, reusing the existing
   client (`receiver.Client`) and the device list from `tailnet.ReadPeers`.
4. **Install and updates:**
   - `install.sh` detects no desktop (no `DISPLAY` or `WAYLAND_DISPLAY`)
     and installs the CLI, plus a systemd unit: a user service with
     `loginctl enable-linger`, or a system service.
   - The release workflow builds the CLI for `linux/amd64` and
     `linux/arm64` (Pis and many VPSes are ARM).
   - `voiddrop update` checks the same signed update files as the app, and
     an optional daily timer runs it.

Steps 1 and 2 together are the first useful milestone: the server receives
files from the desktop app.

## Gotchas

- **Tailscale in "userspace" mode** (Docker, some cheap VPSes): there's no
  tailnet address to listen on. The fix is embedding Tailscale in VoidDrop
  (`tsnet`), which is much more work. Do it later, and only if needed.
- **Tailscale run as root:** looking up which device sent something can need
  permission. The installer can run `tailscale set --operator=$USER`.
- **Disk space:** add a size limit for incoming sends, and a clear error when
  the disk is full.
- **The release rule still holds:** builds start only by hand
  (`workflow_dispatch`). Don't add push, pull request or schedule triggers.
