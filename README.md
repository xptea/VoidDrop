<p align="center">
  <img src=".github/assets/banner.png" alt="VoidDrop: drop files, images and text onto your other computers, straight over Tailscale." width="100%">
</p>

<p align="center">
  <img src=".github/assets/screenshots.png" alt="Drop or paste, send, done" width="100%">
</p>

VoidDrop sends files, folders, images and text between your own computers. Pick a computer, drop or paste what you want to send, and press Send. It goes straight to the other computer over [Tailscale](https://tailscale.com), with no cloud, no account and no pairing codes.

<p align="center">
  <a href="https://github.com/xptea/voiddrop/releases/latest/download/VoidDrop-macOS.dmg"><img src=".github/assets/download-macos.svg" alt="Download for macOS (Apple silicon)" height="60"></a>
  &nbsp;
  <a href="https://github.com/xptea/voiddrop/releases/latest/download/VoidDrop-Windows-Setup.exe"><img src=".github/assets/download-windows.svg" alt="Download for Windows (64-bit)" height="60"></a>
  &nbsp;
  <a href="https://github.com/xptea/voiddrop/releases/latest/download/VoidDrop-Linux.tar.gz"><img src=".github/assets/download-linux.svg" alt="Download for Linux (64-bit)" height="60"></a>
</p>

<p align="center"><sub>Needs <a href="https://tailscale.com/download">Tailscale</a> on each computer. VoidDrop keeps itself up to date.<br>Running a VPS or Raspberry Pi with no screen? <a href="#on-a-server">Install it on a server</a> with one command.</sub></p>

## Features

- **Drop, paste or pick.** Drag files and folders in, or press Ctrl+V (⌘V on a Mac) to paste files, an image or text. Click an image to see it big. Hover the stack to fan it out, and scroll to turn through everything you've added.
- **Quick Paste.** Press Control+Shift+Z (⌃⇧Z) on a Mac, Win+Shift+Z on Windows, or Super+Shift+Z on Linux. What you copied pops up at the bottom of the screen. Click a computer to put it on that computer's clipboard. Change the shortcut or turn it off in **Settings → System**.
- **See it go.** While a send runs, VoidDrop shows about how long is left; hover that for the speed and how much remains. Hover Send to cancel.
- **Choose where it lands.** Sends go to Downloads unless you pick another folder. You can browse the other computer's real folders, make new ones and rename them. Each device can have its own default save location.
- **Straight to the clipboard.** With **Clipboard only**, a single image or text snippet goes directly onto the other computer's clipboard. Files, folders and multi-item sends are held in a hidden folder so you can paste everything together. Text in a multi-item send becomes a `.txt` file. In Finder, use ⌘V to copy the files or ⌥⌘V to move them.
- **Your devices, found for you.** The devices of your Tailscale account show up on their own, and so do devices shared with you or tagged, once VoidDrop runs on them. A device shows as online while VoidDrop runs on it. Rename devices, change their icons, reorder, hide or remove them.
- **Lives in the tray.** Closing the window keeps VoidDrop ready in the tray (on desktops without one, closing quits). It starts at login unless you turn that off, and can start without opening its window.
- **Fits your desktop.** Light, dark or follow the system, with a choice of accent colors. The window keeps your system's own window buttons, on whichever side they go.
- **Notifications.** When something arrives, VoidDrop tells you, and clicking the notification shows it in its folder.

## Who can send to you

VoidDrop knows who is connecting from Tailscale itself, never from anything the sender says.

- **Your own devices**, those logged into your Tailscale account, can send to you.
- **Someone else's device** asks you first: *"Alex Laptop wants to send you files"*, with **Allow** and **Block**. Your answer is remembered, and you can take it back in **Settings → This computer**.
- **Everyone else is refused.** VoidDrop listens only on your Tailscale address (port 47100), never on your local network or the internet, and **Receive from my devices** turns receiving off altogether.

Other people's devices always save into your Downloads. Only your own devices can choose another folder or see your folders.

## On a server

VoidDrop also runs on a Linux computer with no screen, such as a VPS or a Raspberry Pi (64-bit Intel/AMD or ARM). With Tailscale connected there, install it with:

```sh
curl -fsSL https://github.com/xptea/voiddrop/releases/latest/download/install-server.sh | sh
```

It runs as a service, updates itself once a day, and shows up in the app on your other computers as a server. Sends land in `~/VoidDrop`. From the server:

```sh
voiddrop devices                     # your tailnet, and which devices run VoidDrop
voiddrop send seth-laptop report.pdf # send files or folders
echo hi | voiddrop send seth-laptop  # send text
voiddrop allow alex-laptop           # let another person's device send
voiddrop allow you@example.com       # a tagged server: let your own devices in
voiddrop update                      # update now
```

A server has no one to ask, so another person's device is refused until you `voiddrop allow` it; the log (`journalctl --user -u voiddrop`, or without `--user` when installed as root) says what to run.

## Requirements

- [Tailscale](https://tailscale.com/download), installed and connected, on every computer you send between
- VoidDrop running on the computer you send to

VoidDrop is built with [MyGo](https://github.com/egoist/mygo), a native UI toolkit for Go. It is developed on Linux; macOS and Windows builds have not been tested yet.

## Run it from source

You need [Go](https://go.dev/dl/) 1.27.4 or later. MyGo comes with the project.

```bash
go tool mygo dev
```

This builds VoidDrop, opens it, and rebuilds it as you change the code.

To try it with sample devices and folders, as in the screenshots, run the demo. It sends nothing, saves no settings, and shows made-up Tailscale details. In the demo, Ctrl+Shift+A shows the prompt a new device brings up.

```bash
VOIDDROP_DEMO=1 go run .
```

`VOIDDROP_DEMO=no-tailscale`, `stopped`, `signed-out` or `no-devices` shows what VoidDrop looks like without Tailscale, or with no other devices.

To build the app for your system:

```bash
go tool mygo build
```

## Tests

```bash
go test ./...
```

Two tests send over your real Tailscale connection, from this computer to itself. They run only when asked:

```bash
VOIDDROP_LIVE=1 go test ./internal/receiver ./internal/system
```

## Releasing

Releases are built by the [Release workflow](.github/workflows/release.yml), which runs only when you start it. Nothing builds on a push.

1. Set `version` in `mygo.json`, add its section to `CHANGELOG.md` (the update window shows it), commit and push.
2. Tag the commit and push the tag: `git tag v0.2.0 && git push origin v0.2.0`.
3. In GitHub, go to **Actions → Release → Run workflow** and enter the tag.
4. When it finishes, look over the draft release and publish it. Installed copies update to it from then on.

Updates are signed. The workflow needs the secret key in the repository secret `MYGO_UPDATER_PRIVATE_KEY`; the public key is in `mygo.json`. [docs/updates.md](docs/updates.md) explains the whole update system.

## How it's put together

| Package | What it does |
|---|---|
| `internal/model` | Devices, the things to send, and folders, as plain data |
| `internal/app` | The app's state and the actions that change it |
| `internal/views` | The window, one file per part, and its shaders in `views/fx` |
| `internal/tailnet` | Tailscale's status, your devices, and who an address belongs to |
| `internal/receiver` | Takes sends over Tailscale, letting in only trusted devices, and sends to other devices |
| `internal/clipstage` | Holds files received "clipboard only" so a paste moves them into place |
| `internal/system` | The computer: settings, start at login, tray, clipboard and notifications |
| `internal/icons`, `internal/theme` | Icons, colors and shared styles |
| `cmd/voiddrop-server` | VoidDrop for servers: the `voiddrop` command, with no window |

## License

VoidDrop is free software: you can redistribute it and/or modify it under the terms of the [GNU General Public License, version 3](LICENSE), or (at your option) any later version. It comes with no warranty.

In short, you can use, change and share VoidDrop, but if you share a changed version, you must share its source under the same license.
