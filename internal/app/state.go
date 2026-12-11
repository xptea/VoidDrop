// Package app holds VoidDrop's state, in signals the views follow, and the
// actions that change it. It makes no elements: package views draws it.
package app

import (
	"context"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/tailnet"
)

// Dest is where a send goes on the target device.
type Dest int

const (
	ToDownloads Dest = iota
	ToFolder
)

// Phase is where a send is.
type Phase int

const (
	Idle    Phase = iota
	Sending       // the items are on their way: Progress says how far
	Sent          // just done: the window shows it for a moment
)

// Clipboard says which kinds of things a send also puts on the other
// computer's clipboard.
type Clipboard struct {
	Images, Text, Files, Folders *ui.Signal[bool]
	// The ...Only switches start sends of their kind with Clipboard only
	// checked. Images and text then save nothing; files and folders land
	// once in a hidden folder and paste as cut, moving into place.
	ImagesOnly, TextOnly, FilesOnly, FoldersOnly *ui.Signal[bool]
}

// OnlyByDefault reports whether a stack of its starts as Clipboard only:
// all of them images or text whose kind says so.
func (c Clipboard) OnlyByDefault(its []model.Item) bool {
	for _, it := range its {
		switch {
		case it.Kind == model.ImageItem && c.Images.Peek() && c.ImagesOnly.Peek():
		case it.Kind == model.TextItem && c.Text.Peek() && c.TextOnly.Peek():
		case it.Kind == model.FileItem && c.Files.Peek() && c.FilesOnly.Peek():
		case it.Kind == model.FolderItem && c.Folders.Peek() && c.FoldersOnly.Peek():
		default:
			return false
		}
	}
	return len(its) > 0
}

// Of is the switch for things of kind k.
func (c Clipboard) Of(k model.ItemKind) *ui.Signal[bool] {
	switch k {
	case model.ImageItem:
		return c.Images
	case model.TextItem:
		return c.Text
	case model.FolderItem:
		return c.Folders
	}
	return c.Files
}

// State is everything the window shows.
type State struct {
	Win *mygo.Window

	Devices      *ui.Signal[[]*model.Device]
	Target       *ui.Signal[*model.Device] // the device files go to
	SettingsOpen *ui.Signal[bool]
	SettingsPage *ui.Signal[int] // 0 Devices, 1 Sending

	Items  *ui.Signal[[]model.Item] // what is waiting to be sent
	nextID int

	ClipOnly *ui.Signal[bool] // to the target's clipboard alone, saving nothing
	Dest     *ui.Signal[Dest]
	Folder   *ui.Signal[string] // the folder chosen, when Dest is ToFolder

	Phase    *ui.Signal[Phase]
	Progress *ui.Signal[float32] // from 0 to 1 while Sending
	Moved    Moved               // bytes and speed while Sending
	SentTo   *ui.Signal[string]  // what the last send said, while Sent

	// Settings.
	Look      Look
	Clipboard Clipboard
	Sys       System
	Net       Net
	// ReadTailnet reads Tailscale's status: tailnet.Read, or a fake in
	// tests; nil reads nothing.
	ReadTailnet func(ctx context.Context) (tailnet.Status, error)

	// Platform is the computer, for the System settings; nil in tests.
	Platform Platform
	// HasTray is true once the tray icon is up: closing the window then
	// hides it there.
	HasTray bool

	Picker Picker

	Quick QuickPaste // the window the global shortcut opens

	ViewerOpen *ui.Signal[bool] // an image of the stack shows big
	Viewing    *ui.Signal[int]  // the ID of the item it shows

	Status *ui.Signal[string] // what went wrong with the last paste

	Trusts

	// Transport reaches other devices; nil plays the demo.
	Transport   Transport
	lastNodes   map[string]tailnet.Node // the devices of the tailnet, last read
	lastSelf    int64                   // my account, last read
	removed     map[string]bool         // IDs of devices the user removed
	sending     []int                   // the IDs of the items on their way
	cancelSend  func()
	userChose   bool   // the user chose the target, rather than VoidDrop
	savedTarget string // ID of the device the user last chose, kept in prefs
	// DemoAsk, in the demo, shows the prompt of a new device asking.
	DemoAsk func()
	// Rescan reads the devices again now, not at the next turn.
	Rescan func()
}

// Picker is the state of the folder picker.
type Picker struct {
	Open     *ui.Signal[bool]
	Tree     *ui.Signal[[]*model.Folder] // the target's folders
	Pick     *ui.Signal[string]          // the folder chosen in the tree
	Expanded *ui.Set[string]
	Renaming *ui.Signal[string] // the folder whose name is being edited
	PathText *ui.Signal[string] // the path bar
	Err      *ui.Signal[string]
	// ForDevice is the device whose save folder the picker chooses, from
	// settings; nil while it chooses this send's folder.
	ForDevice *ui.Signal[*model.Device]
	loaded    map[string]bool // folders read from the device, by tree path
	ops       *opQueue        // changes of its folders, in order
}

func New() *State {
	devs := model.DemoDevices()
	return &State{
		Devices:      ui.NewSignalFunc(devs, slices.Equal[[]*model.Device]),
		Target:       ui.NewSignal(devs[1]),
		SettingsOpen: ui.NewSignal(false),
		SettingsPage: ui.NewSignal(0),
		// Stack items are immutable and each addition gets a new ID.
		Items: ui.NewSignalFunc(nil, func(a, b []model.Item) bool {
			return slices.EqualFunc(a, b, func(x, y model.Item) bool { return x.ID == y.ID })
		}),
		Dest:     ui.NewSignal(ToDownloads),
		ClipOnly: ui.NewSignal(false),
		Folder:   ui.NewSignal(""),
		Phase:    ui.NewSignal(Idle),
		Progress: ui.NewSignal[float32](0),
		Moved:    newMoved(),
		SentTo:   ui.NewSignal(""),
		Sys:      newSystem(),
		Look:     newLook(),
		Net:      newNet(),
		Clipboard: Clipboard{
			Images:      ui.NewSignal(true),
			Text:        ui.NewSignal(true),
			Files:       ui.NewSignal(false),
			Folders:     ui.NewSignal(false),
			ImagesOnly:  ui.NewSignal(false),
			TextOnly:    ui.NewSignal(false),
			FilesOnly:   ui.NewSignal(false),
			FoldersOnly: ui.NewSignal(false),
		},
		Picker: Picker{
			Open: ui.NewSignal(false),
			// A changed tree is always new nodes: never equal.
			Tree:      ui.NewSignalFunc(model.DemoFolders(), func(_, _ []*model.Folder) bool { return false }),
			Pick:      ui.NewSignal(model.HomePath),
			Expanded:  ui.NewSet(model.HomePath),
			Renaming:  ui.NewSignal(""),
			PathText:  ui.NewSignal(""),
			Err:       ui.NewSignal(""),
			ForDevice: ui.NewSignal[*model.Device](nil),
			ops:       &opQueue{},
		},
		ViewerOpen: ui.NewSignal(false),
		Viewing:    ui.NewSignal(0),
		Status:     ui.NewSignal(""),
		Trusts:     newTrusts(),
		Quick:      newQuickPaste(),
	}
}
