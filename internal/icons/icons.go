// Package icons holds VoidDrop's icons: outlines in the style of Tabler,
// drawn in the color of the text.
package icons

import (
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
)

func icon(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

// filled makes an icon of filled shapes. Shapes inside a shape of the same
// path (eyes, a belly) are cut out of it, by the even-odd rule.
func filled(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" fill-rule="evenodd">` + paths + `</svg>`))
}

// Devices, all filled.
var (
	Laptop   = filled(`<path d="M6 4h12a1 1 0 0 1 1 1v11H5V5a1 1 0 0 1 1-1z"/><path d="M2 17.5h20v1a1.5 1.5 0 0 1-1.5 1.5h-17A1.5 1.5 0 0 1 2 18.5z"/>`)
	Computer = filled(`<path d="M4 3.5h16a1.5 1.5 0 0 1 1.5 1.5v10a1.5 1.5 0 0 1-1.5 1.5H4A1.5 1.5 0 0 1 2.5 15V5A1.5 1.5 0 0 1 4 3.5z"/><path d="M10 16h4v3h-4z"/><path d="M7 19h10a1 1 0 0 1 0 2H7a1 1 0 0 1 0-2z"/>`)
	// Server is a rack of two units, each with a light.
	Server = filled(`<path d="M5 3.5h14A1.5 1.5 0 0 1 20.5 5v4a1.5 1.5 0 0 1-1.5 1.5H5A1.5 1.5 0 0 1 3.5 9V5A1.5 1.5 0 0 1 5 3.5zM7 6.25a.75.75 0 1 0 0 1.5.75.75 0 0 0 0-1.5z"/><path d="M5 13.5h14a1.5 1.5 0 0 1 1.5 1.5v4a1.5 1.5 0 0 1-1.5 1.5H5A1.5 1.5 0 0 1 3.5 19v-4A1.5 1.5 0 0 1 5 13.5zM7 16.25a.75.75 0 1 0 0 1.5.75.75 0 0 0 0-1.5z"/>`)
	Phone  = filled(`<path d="M8 2h8a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2zM10.75 4a.75.75 0 0 0 0 1.5h2.5a.75.75 0 0 0 0-1.5z"/>`)
	// Apple and Windows are the companies' logos.
	Apple   = filled(`<path d="M16.37 12.7c-.02-2.33 1.9-3.45 1.99-3.5-1.09-1.59-2.78-1.8-3.38-1.83-1.43-.15-2.8.85-3.53.85-.73 0-1.85-.83-3.04-.81-1.56.02-3 .91-3.81 2.31-1.62 2.82-.41 6.99 1.17 9.28.77 1.12 1.69 2.38 2.9 2.33 1.16-.05 1.6-.75 3.01-.75 1.4 0 1.8.75 3.03.73 1.25-.02 2.04-1.14 2.81-2.27.88-1.3 1.25-2.56 1.27-2.62-.03-.01-2.43-.93-2.45-3.7zM14.06 5.86c.64-.78 1.08-1.86.96-2.94-.93.04-2.05.62-2.71 1.39-.6.69-1.12 1.79-.98 2.85 1.03.08 2.09-.53 2.73-1.3z"/>`)
	Windows = filled(`<path d="M3.5 3.5h8v8h-8zM12.5 3.5h8v8h-8zM3.5 12.5h8v8h-8zM12.5 12.5h8v8h-8z"/>`)
	// Linux is Tux: a solid penguin with a belly outlined, eyes, a beak and feet.
	Linux = filled(`<path d="M12 2c-2.4 0-3.9 1.9-3.9 4.4 0 1.2-.3 2-1 3-1.4 1.8-2.6 3.8-2.6 6.2 0 1.5.5 2.8 1.3 3.8h12.4c.8-1 1.3-2.3 1.3-3.8 0-2.4-1.2-4.4-2.6-6.2-.7-1-1-1.8-1-3C15.9 3.9 14.4 2 12 2zM12 10.4c-2.2 0-3.7 2.3-3.7 5 0 1.6.5 3 1.2 4h5c.7-1 1.2-2.4 1.2-4 0-2.7-1.5-5-3.7-5zM12 11.3c-1.7 0-2.9 1.9-2.9 4.2 0 1.5.4 2.8 1 3.9h3.8c.6-1.1 1-2.4 1-3.9 0-2.3-1.2-4.2-2.9-4.2zM10.7 4.5c-.55 0-.95.5-.95 1.1s.4 1.1.95 1.1.95-.5.95-1.1-.4-1.1-.95-1.1zM13.3 4.5c-.55 0-.95.5-.95 1.1s.4 1.1.95 1.1.95-.5.95-1.1-.4-1.1-.95-1.1zM10.6 7.9c.4-.4.9-.6 1.4-.6s1 .2 1.4.6c-.4.6-.9 1-1.4 1s-1-.4-1.4-1z"/><path d="M10.85 5.3a.4.4 0 1 0 0 .8.4.4 0 0 0 0-.8zM13.15 5.3a.4.4 0 1 0 0 .8.4.4 0 0 0 0-.8z"/><path d="M4 21.3c0-.8 1.3-1.3 3-1.3s2.8.5 2.8 1.3c0 .4-.3.7-.8.7H4.8c-.5 0-.8-.3-.8-.7z"/><path d="M20 21.3c0-.8-1.3-1.3-3-1.3s-2.8.5-2.8 1.3c0 .4.3.7.8.7h4.4c.5 0 .8-.3.8-.7z"/>`)
	// Android is the robot: a head with eyes and antennae, a body, arms and legs.
	Android = filled(`<path d="M7 9.2a5 5 0 0 1 10 0zM9.6 6.5a.75.75 0 1 0 0 1.5.75.75 0 0 0 0-1.5zM14.4 6.5a.75.75 0 1 0 0 1.5.75.75 0 0 0 0-1.5z"/><path d="M7.9 2.4l.9-.45 1.3 2.6-.9.45z"/><path d="M16.1 2.4l-.9-.45-1.3 2.6.9.45z"/><path d="M7 10.2h10v7a1.5 1.5 0 0 1-1.5 1.5h-7A1.5 1.5 0 0 1 7 17.2z"/><path d="M4.5 10.2a1 1 0 0 1 1 1v4.5a1 1 0 0 1-2 0v-4.5a1 1 0 0 1 1-1z"/><path d="M19.5 10.2a1 1 0 0 1 1 1v4.5a1 1 0 0 1-2 0v-4.5a1 1 0 0 1 1-1z"/><path d="M9 18.5h2v2.5a1 1 0 0 1-2 0z"/><path d="M13 18.5h2v2.5a1 1 0 0 1-2 0z"/>`)
)

// Items and folders.
var (
	File   = icon(`<path d="M14 3v4a1 1 0 0 0 1 1h4"/><path d="M17 21H7a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h7l5 5v11a2 2 0 0 1-2 2z"/>`)
	Folder = icon(`<path d="M5 4h4l3 3h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2"/>`)
	Photo  = icon(`<path d="M15 8h.01"/><path d="M3 6a3 3 0 0 1 3-3h12a3 3 0 0 1 3 3v12a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3z"/><path d="M3 16l5-5c.928-.893 2.072-.893 3 0l5 5"/><path d="M14 14l1-1c.928-.893 2.072-.893 3 0l3 3"/>`)
	Text   = icon(`<path d="M4 6h16"/><path d="M4 12h16"/><path d="M4 18h10"/>`)
	Home   = icon(`<path d="M5 12H3l9-9 9 9h-2"/><path d="M5 12v7a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-7"/><path d="M9 21v-6a2 2 0 0 1 2-2h2a2 2 0 0 1 2 2v6"/>`)
	NewDir = icon(`<path d="M12 19H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h4l3 3h7a2 2 0 0 1 2 2v3.5"/><path d="M16 19h6"/><path d="M19 16v6"/>`)
)

// Actions.
var (
	Download  = icon(`<path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/><path d="M7 11l5 5 5-5"/><path d="M12 4v12"/>`)
	Sun       = icon(`<path d="M12 12m-4 0a4 4 0 1 0 8 0a4 4 0 1 0-8 0"/><path d="M3 12h1m8-9v1m8 8h1m-9 8v1M5.6 5.6l.7.7m12.1-.7l-.7.7m0 11.4l.7.7m-12.1-.7l-.7.7"/>`)
	Moon      = icon(`<path d="M12 3c.132 0 .263 0 .393 0a7.5 7.5 0 0 0 7.92 12.446A9 9 0 1 1 12 2.992z"/>`)
	Devices   = icon(`<path d="M13 9a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1h-6a1 1 0 0 1-1-1z"/><path d="M18 8V5a1 1 0 0 0-1-1H4a1 1 0 0 0-1 1v12a1 1 0 0 0 1 1h9"/><path d="M16 9h2"/>`)
	Send      = icon(`<path d="M10 14L21 3"/><path d="M21 3l-6.5 18a.55.55 0 0 1-1 0L10 14l-7-3.5a.55.55 0 0 1 0-1z"/>`)
	Palette   = icon(`<path d="M12 21a9 9 0 0 1 0-18c4.97 0 9 3.582 9 8 0 1.06-.474 2.078-1.318 2.828S17.693 15 16.5 15H14a2 2 0 0 0-1 3.75A1.3 1.3 0 0 1 12 21"/><path d="M7.5 10.5m-1 0a1 1 0 1 0 2 0a1 1 0 1 0-2 0"/><path d="M11.5 7.5m-1 0a1 1 0 1 0 2 0a1 1 0 1 0-2 0"/><path d="M15.5 10.5m-1 0a1 1 0 1 0 2 0a1 1 0 1 0-2 0"/>`)
	Unplugged = icon(`<path d="M20 16l-4 4"/><path d="M7 12l5 5-1.5 1.5a3.536 3.536 0 1 1-5-5z"/><path d="M17 12l-5-5 1.5-1.5a3.536 3.536 0 1 1 5 5z"/><path d="M3 21l2.5-2.5"/><path d="M18.5 5.5L21 3"/><path d="M10 11l-2 2"/><path d="M13 14l-2 2"/><path d="M16 16l4 4"/>`)
	User      = icon(`<path d="M8 7a4 4 0 1 0 8 0 4 4 0 0 0-8 0"/><path d="M6 21v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2"/>`)
	External  = icon(`<path d="M12 6H6a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-6"/><path d="M11 13l9-9"/><path d="M15 4h5v5"/>`)
	Monitor   = icon(`<path d="M3 5a1 1 0 0 1 1-1h16a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z"/><path d="M7 20h10"/><path d="M9 16v4"/><path d="M15 16v4"/>`)
	Upload    = icon(`<path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/><path d="M7 9l5-5 5 5"/><path d="M12 4v12"/>`)
	X         = icon(`<path d="M18 6L6 18"/><path d="M6 6l12 12"/>`)
	Up        = icon(`<path d="M12 5v14"/><path d="M18 11l-6-6-6 6"/>`)
	Power     = icon(`<path d="M7 6a7.75 7.75 0 1 0 10 0"/><path d="M12 4v8"/>`)
	Refresh   = icon(`<path d="M20 11A8.1 8.1 0 0 0 4.5 9M4 5v4h4"/><path d="M4 13a8.1 8.1 0 0 0 15.5 2m.5 4v-4h-4"/>`)
	Copy      = icon(`<path d="M7 9.667A2.667 2.667 0 0 1 9.667 7h8.666A2.667 2.667 0 0 1 21 9.667v8.666A2.667 2.667 0 0 1 18.333 21H9.667A2.667 2.667 0 0 1 7 18.333z"/><path d="M4.012 16.737A2.005 2.005 0 0 1 3 15V5c0-1.1.9-2 2-2h10c.75 0 1.158.385 1.5 1"/>`)
	Check     = icon(`<path d="M5 12l5 5L20 7"/>`)
	Plus      = icon(`<path d="M12 5v14"/><path d="M5 12h14"/>`)
	Trash     = icon(`<path d="M4 7h16"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M5 7l1 12a2 2 0 0 0 2 2h8a2 2 0 0 0 2-2l1-12"/><path d="M9 7V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v3"/>`)
	Grip      = icon(`<path d="M9 5v.01"/><path d="M9 12v.01"/><path d="M9 19v.01"/><path d="M15 5v.01"/><path d="M15 12v.01"/><path d="M15 19v.01"/>`)
	Eye       = icon(`<path d="M10 12a2 2 0 1 0 4 0 2 2 0 0 0-4 0"/><path d="M21 12c-2.4 4-5.4 6-9 6s-6.6-2-9-6c2.4-4 5.4-6 9-6s6.6 2 9 6"/>`)
	EyeOff    = icon(`<path d="M10.585 10.587a2 2 0 0 0 2.829 2.828"/><path d="M16.681 16.673A8.717 8.717 0 0 1 12 18c-3.6 0-6.6-2-9-6 1.272-2.12 2.712-3.678 4.32-4.674m2.86-1.146A9.055 9.055 0 0 1 12 6c3.6 0 6.6 2 9 6-.666 1.11-1.379 2.067-2.138 2.87"/><path d="M3 3l18 18"/>`)
	Settings  = icon(`<path d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 0 0 2.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 0 0 1.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 0 0-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 0 0-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 0 0-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 0 0-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 0 0 1.066-2.573c-.94-1.543.826-3.31 2.37-2.37 1 .608 2.296.07 2.572-1.065z"/><path d="M9 12a3 3 0 1 0 6 0 3 3 0 0 0-6 0"/>`)
)

// Window buttons.
var (
	Minimize = icon(`<path d="M6 12h12"/>`)
	Maximize = icon(`<rect x="6" y="6" width="12" height="12" rx="1"/>`)
	Close    = icon(`<path d="M17 7L7 17"/><path d="M7 7l10 10"/>`)
)

// ForDevice is the picture of a device icon.
func ForDevice(i model.Icon) *ui.SVG {
	switch i {
	case model.IconApple:
		return Apple
	case model.IconWindows:
		return Windows
	case model.IconLinux:
		return Linux
	case model.IconAndroid:
		return Android
	case model.IconComputer:
		return Computer
	case model.IconPhone:
		return Phone
	case model.IconServer:
		return Server
	}
	return Laptop
}

// ForItem is the picture of an item with no preview.
func ForItem(k model.ItemKind) *ui.SVG {
	switch k {
	case model.FolderItem:
		return Folder
	case model.ImageItem:
		return Photo
	case model.TextItem:
		return Text
	}
	return File
}
