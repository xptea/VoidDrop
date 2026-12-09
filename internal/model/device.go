// Package model holds VoidDrop's data: the devices of the tailnet, the
// items waiting to be sent, and the folders of another computer. It draws
// nothing.
package model

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// Kind is what a device is.
type Kind int

const (
	Laptop Kind = iota
	Desktop
	Phone
	Server // VoidDrop runs on it with no screen (voiddrop serve)
)

// OS is a device's operating system, as Tailscale reports it.
type OS int

const (
	OSUnknown OS = iota
	Linux
	Windows
	MacOS
	Android
	IOS
)

func (o OS) String() string {
	return [...]string{"Unknown", "Linux", "Windows", "macOS", "Android", "iOS"}[o]
}

// Icon is the picture a device shows. IconAuto follows its OS.
type Icon int

const (
	IconAuto Icon = iota
	IconApple
	IconWindows
	IconLinux
	IconAndroid
	IconComputer
	IconLaptop
	IconPhone
	IconServer
)

// Icons are the icons a user can choose, in the order the picker shows them.
var Icons = []Icon{IconApple, IconWindows, IconLinux, IconAndroid, IconComputer, IconLaptop, IconPhone, IconServer}

func (i Icon) String() string {
	return [...]string{"Automatic", "Apple", "Windows", "Linux", "Android", "Computer", "Laptop", "Phone", "Server"}[i]
}

// Device is a device of the tailnet. ID, Host, Addr, Kind, OS and Online
// come from Tailscale; Nick, Shown, Icon and SaveTo are the user's.
type Device struct {
	ID   string // Tailscale's stable ID; "" for the demo's
	Host string
	Addr string
	Kind Kind
	OS   OS
	// Online is true while VoidDrop on it answers.
	Online *ui.Signal[bool]
	// Checking is true while VoidDrop is refreshing whether the device is online.
	Checking *ui.Signal[bool]

	Nick  *ui.Signal[string] // the user's name for it; empty for none
	Shown *ui.Signal[bool]   // in the row of devices
	Icon  *ui.Signal[Icon]   // the icon the user chose
	// SaveTo is the folder on the device sends land in unless one is
	// chosen for a send: "" for its Downloads. Phones keep Downloads.
	SaveTo *ui.Signal[string]

	// Shared is a device of another account, or a tagged one, which
	// VoidDrop runs on: sends to it land in its Downloads. Owner is its
	// account's display name, empty for a tagged device.
	Shared bool
	Owner  string
}

func NewDevice(host, addr string, kind Kind, os OS, online bool) *Device {
	return &Device{Host: host, Addr: addr, Kind: kind, OS: os, Online: ui.NewSignal(online), Checking: ui.NewSignal(false),
		Nick: ui.NewSignal(""), Shown: ui.NewSignal(true), Icon: ui.NewSignal(IconAuto), SaveTo: ui.NewSignal("")}
}

// Name is what VoidDrop calls the device: the user's name for it, or its
// Tailscale name made readable ("seth-desktop" shows as "Seth Desktop").
func (d *Device) Name() string {
	if n := strings.TrimSpace(d.Nick.Get()); n != "" {
		return n
	}
	return PrettyHost(d.Host)
}

// PeekName is Name without following the device's name.
func (d *Device) PeekName() string { return ui.Untrack(d.Name) }

// ShownIcon is the icon the device shows: the user's choice, else its OS,
// else what it is.
func (d *Device) ShownIcon() Icon {
	if i := d.Icon.Get(); i != IconAuto {
		return i
	}
	return d.AutoIcon()
}

// AutoIcon is the icon VoidDrop picks for the device by itself.
func (d *Device) AutoIcon() Icon {
	if d.Kind == Server {
		return IconServer
	}
	switch d.OS {
	case MacOS, IOS:
		return IconApple
	case Windows:
		return IconWindows
	case Linux:
		return IconLinux
	case Android:
		return IconAndroid
	}
	switch d.Kind {
	case Desktop:
		return IconComputer
	case Phone:
		return IconPhone
	}
	return IconLaptop
}

// CanBrowse reports whether VoidDrop can show the device's folders: an
// online computer, which runs VoidDrop too. Phones only get Downloads.
// Another account's device only takes sends into its Downloads.
func (d *Device) CanBrowse() bool { return d.Online.Get() && d.Kind != Phone && !d.Shared }

// Nobody is the target while there is no device to send to.
var Nobody = NewDevice("", "", Desktop, OSUnknown, false)

// OSOf reads an OS as Tailscale names it.
func OSOf(name string) OS {
	switch strings.ToLower(name) {
	case "linux":
		return Linux
	case "windows":
		return Windows
	case "macos":
		return MacOS
	case "android":
		return Android
	case "ios":
		return IOS
	}
	return OSUnknown
}

// KindOf guesses what a device is from its OS.
func KindOf(os OS) Kind {
	switch os {
	case Android, IOS:
		return Phone
	case MacOS:
		return Laptop
	}
	return Desktop
}

// DeviceSettings are what the user set for a device, kept between
// launches.
type DeviceSettings struct {
	ID     string `json:"id"`
	Host   string `json:"host"`
	OS     string `json:"os,omitempty"`
	Addr   string `json:"addr,omitempty"`
	Nick   string `json:"nick,omitempty"`
	Icon   Icon   `json:"icon,omitempty"`
	Hidden bool   `json:"hidden,omitempty"`
	SaveTo string `json:"saveTo,omitempty"`
	Shared bool   `json:"shared,omitempty"`
	Owner  string `json:"owner,omitempty"`
	Server bool   `json:"server,omitempty"`
}

// Settings are the device's, following its signals.
func (d *Device) Settings() DeviceSettings {
	return DeviceSettings{ID: d.ID, Host: d.Host, OS: d.OS.String(), Addr: d.Addr,
		Nick: d.Nick.Get(), Icon: d.Icon.Get(), Hidden: !d.Shown.Get(), SaveTo: d.SaveTo.Get(),
		Shared: d.Shared, Owner: d.Owner, Server: d.Kind == Server}
}

// DeviceFrom makes a device as kept, offline until Tailscale says.
func DeviceFrom(s DeviceSettings) *Device {
	os := OSOf(s.OS)
	d := NewDevice(s.Host, s.Addr, KindOf(os), os, false)
	d.ID = s.ID
	d.Nick.Set(s.Nick)
	d.Icon.Set(s.Icon)
	d.Shown.Set(!s.Hidden)
	d.SaveTo.Set(s.SaveTo)
	d.Shared, d.Owner = s.Shared, s.Owner
	if s.Server {
		d.Kind = Server
	}
	return d
}

// RelPath is a tree path as a folder under home: "Home/Pictures" is
// "Pictures", home itself "".
func RelPath(p string) string {
	if p == HomePath {
		return ""
	}
	return strings.TrimPrefix(p, HomePath+"/")
}

// Info is the device as Tailscale knows it, in a line.
func (d *Device) Info() string { return d.Host + " · " + d.OS.String() }

// PrettyHost makes a Tailscale name readable: "seth-desktop" is "Seth
// Desktop".
func PrettyHost(h string) string {
	words := strings.FieldsFunc(h, func(r rune) bool { return r == '-' || r == '_' || r == '.' })
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

// DemoDevices stand in for the tailnet until Tailscale is wired in.
func DemoDevices() []*Device {
	return []*Device{
		NewDevice("seth-laptop", "100.101.12.4", Laptop, MacOS, true),
		NewDevice("seth-desktop", "100.88.40.17", Desktop, Linux, true),
		NewDevice("pixel-9", "100.72.5.90", Phone, Android, true),
		NewDevice("old-thinkpad", "100.97.31.2", Laptop, Windows, false),
	}
}

// SaveName is where sends to the device land by default, in words.
func (d *Device) SaveName() string {
	if f := d.SaveTo.Get(); f != "" && d.Kind != Phone {
		return DisplayPath(f)
	}
	return "Downloads"
}
