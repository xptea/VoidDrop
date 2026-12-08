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

<p align="center"><sub>Needs <a href="https://tailscale.com/download">Tailscale</a> on each computer. VoidDrop keeps itself up to date.</sub></p>

## Features

- **Drop, paste or pick.** Drag files and folders in, or press Ctrl+V (⌘V on a Mac) to paste files, an image or text. Click an image to see it big. Hover the stack to fan it out, and scroll to turn through everything you've added.
- **See it go.** While a send runs, VoidDrop shows about how long is left; hover that for the speed and how much remains. Hover Send to cancel.
- **Choose where it lands.** Sends go to Downloads unless you pick another folder. You can browse the other computer's real folders, make new ones and rename them. Each device can have its own default save location.
- **Straight to the clipboard.** Images and text can also go on the other computer's clipboard. With **Clipboard only**, nothing is saved: files and folders are held in a hidden folder and paste as a move, so they never take space twice.
- **Your devices, found for you.** The devices of your Tailscale account show up on their own. A device shows as online while VoidDrop runs on it. Rename devices, change their icons, reorder, hide or remove them.
- **Lives in the tray.** Closing the window keeps VoidDrop ready in the tray (on desktops without one, closing quits). It starts at login unless you turn that off, and can start without opening its window.
- **Fits your desktop.** Light, dark or follow the system, with a choice of accent colors. The window keeps your system's own window buttons, on whichever side they go.
- **Notifications.** When something arrives, VoidDrop tells you, and clicking the notification shows it in its folder.

## Who can send to you

VoidDrop knows who is connecting from Tailscale itself, never from anything the sender says.

- **Your own devices**, those logged into your Tailscale account, can send to you.
- **Someone else's device** asks you first: *"Alex Laptop wants to send you files"*, with **Allow** and **Block**. Your answer is remembered, and you can take it back in **Settings → This computer**.
- **Everyone else is refused.** VoidDrop listens only on your Tailscale address (port 47100), never on your local network or the internet, and **Receive from my devices** turns receiving off altogether.

Other people's devices always save into your Downloads. Only your own devices can choose another folder or see your folders.

## Requirements

- [Tailscale](https://tailscale.com/download), installed and connected, on every computer you send between
- VoidDrop running on the computer you send to

VoidDrop is built with [MyGo](https://github.com/egoist/mygo), a native UI toolkit for Go. It is developed on Linux; macOS and Windows builds have not been tested yet.

## Install

Download VoidDrop from the [latest release](https://github.com/xptea/voiddrop/releases/latest):

- **macOS** (Apple silicon): [VoidDrop-macOS.dmg](https://github.com/xptea/voiddrop/releases/latest/download/VoidDrop-macOS.dmg)
- **Windows** (64-bit): [VoidDrop-Windows-Setup.exe](https://github.com/xptea/voiddrop/releases/latest/download/VoidDrop-Windows-Setup.exe)
- **Linux** (64-bit): [VoidDrop-Linux.tar.gz](https://github.com/xptea/voiddrop/releases/latest/download/VoidDrop-Linux.tar.gz), or install it with its menu entry by running

  ```bash
  curl -fsSL https://github.com/xptea/voiddrop/releases/latest/download/install.sh | sh
  ```

VoidDrop checks for updates in the background and offers to install them. **Settings → System → Check for updates** checks now.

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

## License

VoidDrop is free software: you can redistribute it and/or modify it under the terms of the [GNU General Public License, version 3](LICENSE), or (at your option) any later version. It comes with no warranty.

In short, you can use, change and share VoidDrop, but if you share a changed version, you must share its source under the same license.
