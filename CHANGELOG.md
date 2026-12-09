# Changelog

Each version's section is what the update window shows.

## 0.1.4

- A new pink icon.
- Fixed: on Windows, "Check again" didn't notice Tailscale once it was installed, until VoidDrop restarted.

## 0.1.3

- Fixed: on Windows, a terminal window flashed up every few seconds.
- Fixed: a send could stay stuck on "Sending" after everything had arrived.

## 0.1.2

- Press Enter to send when you have files, images or text queued in the drop zone.
- On macOS, VoidDrop now hides from the Dock when its window is closed, staying only in the menu bar tray until reopened.

## 0.1.1

- Fixed: on macOS, VoidDrop could say Tailscale isn't running while it was connected.
- Fixed: on Linux, text and files sent to the clipboard didn't arrive there while VoidDrop was in the tray.
- Fixed: on macOS, the window buttons could sit off center in the title bar.
- Right-click a device to rename it, or to check again whether it's online.
- VoidDrop remembers the device you last sent to and your clipboard settings.
- Settings are now kept in `~/.VoidDrop`, and moved there from where they were.

## 0.1.0

The first release.

- Send files, folders, images and text to your own computers over Tailscale.
- Choose where sends land on the other computer, or put them on its clipboard.
- Other people's devices ask before they can send to you.
- Light and dark themes, with a choice of accent colors.
- Updates itself.
