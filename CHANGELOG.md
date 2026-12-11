# Changelog

Each version's section is what the update window shows.

## 0.3.2

- Quick Paste is smaller, with just VoidDrop in the title bar. On Mac, the default shortcut is now Control+Shift+Z (⌃⇧Z). Custom shortcuts stay the same.
- Fixed a crash when reopening Quick Paste during a send. Your items, folder and clipboard settings in the main window are restored when Quick Paste finishes, even if a background send fails.
- With Clipboard only, you can now paste multiple items together as files. Text snippets become .txt files, and items with the same name get numbered copies.
- Copying something else during a transfer no longer clears files that are still arriving. Pasted images stay in memory instead of leaving temporary files behind.
- Renaming a folder on one computer no longer changes the saved destination on another.
- In the demo, Quick Paste sends now progress and finish even when the main window is hidden.

## 0.3.1

- Quick Paste's shortcut is now Super+Shift+Z (Win+Shift+Z on Windows, ⌃⌘Z on a Mac): PowerToys and other apps take Win+Shift+V. If you set your own keys, they stay.
- Fixed: on Windows, files sent to the clipboard couldn't be pasted. Windows showed a moment of loading, then nothing.
- Fixed: on Windows and macOS, Quick Paste's popup didn't show. It now opens at the bottom of the screen the pointer is on, and pastes at once.
- If another app already uses the Quick Paste shortcut, Settings → System says so, so you can choose other keys.
- Quick Paste is also in the tray menu.

## 0.3.0

- Quick Paste: press Super+Shift+V (Win+Shift+V on Windows, ⌃⌘V on a Mac) in any app. What you copied pops up in a card at the bottom of the screen; click one of your computers and it goes straight onto that computer's clipboard. Click off the card, press Esc or click × to close it.
- Turn Quick Paste off, or give it another shortcut, in Settings → System.

## 0.2.0

- Devices other people share with you, and tagged devices, show up once VoidDrop runs on them. Other people's devices are marked with whose they are.
- VoidDrop for servers: run it on a Linux VPS or Raspberry Pi with no screen. It shows up in the app as a server.
- Opening VoidDrop again shows the window that's already open instead of starting a second copy.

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
