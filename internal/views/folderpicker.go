package views

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/theme"
)

// The folder picker works as a file manager's: a path bar at the top that
// takes a typed or pasted path, and a tree whose folders a right click makes
// or renames. A double click chooses a folder.

var treeBox = s.Of(s.Height(240), s.Radius(10), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

// FolderPicker is the dialog, open while st.Picker.Open is.
func FolderPicker(st *app.State) {
	p := &st.Picker
	ui.Watch(p.Open.Get, func(open, was bool) {
		if was && !open {
			st.PickerClosed()
		}
	})
	ui.Dialog(p.Open, func(panel ui.Element) {
		panel.Label("Choose folder").Style(s.Width(500), s.Gap(12))
		ui.Watch(p.Pick.Get, func(fp, _ string) {
			p.PathText.Set(model.DisplayPath(fp))
			p.Err.Set("")
		})
		ui.Shortcut(0, ui.KeyF2, func() { st.StartRename(p.Pick.Peek()) })
		// The computer's folders are read as they open or are chosen.
		ui.Watch(func() string { return strings.Join(p.Expanded.Keys(), "\n") + "\n" + p.Pick.Get() },
			func(_, _ string) {
				for _, k := range p.Expanded.PeekKeys() {
					st.LoadFolder(k)
				}
				st.LoadFolder(p.Pick.Peek())
			})

		ui.Text(func() string {
			if d := p.ForDevice.Get(); d != nil {
				return "Where " + d.Name() + " saves"
			}
			return "Choose a folder on " + st.Target.Get().Name()
		}).
			Style(s.FontSize(17), s.FontWeight(s.Bold))
		pathBar(st)
		ui.Show(func() bool { return p.Err.Get() != "" }, func() {
			ui.Text(p.Err).Style(theme.ErrorText)
		})

		ui.Tree(p.Tree,
			func(f *model.Folder) string { return f.Path },
			func(f *model.Folder) []*model.Folder { return f.Kids },
			func(f *model.Folder, _ ui.TreeRow) { folderRow(st, f) },
		).Select(p.Pick).Expanded(p.Expanded).
			// A double click opens a folder, as in a file manager: the
			// button below chooses it.
			OnActivate(func(f *model.Folder) { p.Expanded.Toggle(f.Path) }).
			RowLabel(func(f *model.Folder) string { return model.DisplayName(f.Path) }).
			Label("Folders").
			Style(treeBox).
			ContextMenu(func(m *ui.Menu) {
				m.Item("New folder").OnClick(func() { st.NewFolder(p.Pick.Peek()) })
			})

		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Button("").Label("New folder").Style(s.Gap(6)).
				OnClick(func() { st.NewFolder(p.Pick.Peek()) }).
				Children(func() {
					ui.Icon(icons.NewDir)
					ui.Text("New folder")
				})
			ui.Spacer()
			ui.Button(func() string {
				if p.ForDevice.Get() != nil {
					return "Use Downloads"
				}
				return "Use " + st.Target.Get().SaveName()
			}).OnClick(st.UseDownloads)
			ui.PrimaryButton("Use this folder").Style(theme.AccentButton).
				OnClick(func() { st.UseFolder(p.Pick.Peek()) })
		})
	})
}

// pathBar is the Up button and the path field, which takes a pasted path.
func pathBar(st *app.State) {
	p := &st.Picker
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Button("").Label("Up").Style(theme.IconButton).
			Disabled(func() bool { return p.Pick.Get() == model.HomePath }).
			OnClick(st.GoUp).
			Children(func() { ui.Icon(icons.Up).Style(theme.SmallIcon) })
		ui.TextInput(p.PathText).Placeholder("~/Projects").OnSubmit(st.GoToPath).
			Label("Folder path").Style(s.Grow(1))
	})
}

// folderRow is one folder of the tree, with its right-click menu, and a
// field in place of its name while it is renamed.
func folderRow(st *app.State, f *model.Folder) {
	editing := func() bool { return st.Picker.Renaming.Get() == f.Path }
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Grow(1)).
		ContextMenu(func(m *ui.Menu) {
			m.Item("New folder").OnClick(func() { st.NewFolder(f.Path) })
			m.Item("Rename").Shortcut(0, ui.KeyF2).Disabled(f.Path == model.HomePath).
				OnClick(func() { st.StartRename(f.Path) })
			m.Separator()
			m.Item("Choose this folder").OnClick(func() { st.UseFolder(f.Path) })
		}).
		Children(func() {
			ui.Icon(func() *ui.SVG {
				if f.Path == model.HomePath {
					return icons.Home
				}
				return icons.Folder
			}).Style(s.TextColor(s.Palette.TextMuted))
			ui.Show(editing, func() {
				nameField(model.DisplayName(f.Path),
					func(name string) { st.FinishRename(f.Path, name) },
					st.CancelRename)
			}, func() {
				ui.Text(model.DisplayName(f.Path)).Style(s.NoWrap(true))
			})
		})
}

// nameField edits a name in place: Enter or leaving it keeps what was
// typed, Escape goes back.
func nameField(start string, done func(name string), cancel func()) {
	draft := ui.NewSignal(start)
	finished := false
	commit := func() {
		if !finished {
			finished = true
			done(draft.Peek())
		}
	}
	in := ui.TextInput(draft).OnSubmit(commit).Label("Name").
		Style(s.Height(26), s.Grow(1), s.TextColor(s.Palette.Text), s.Background(s.Palette.Background))
	in.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyEscape {
			finished = true
			cancel()
			return true
		}
		return false
	})
	in.OnFocusLeave(commit)
	in.Focus()
}
