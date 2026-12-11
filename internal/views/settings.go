package views

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/theme"
)

// Settings has two pages: Devices, the devices of the tailnet, which drag
// to reorder, rename, take another icon, hide or go; and Sending, where
// sends land and what goes on the other computer's clipboard.

const (
	deviceRowH  = 54
	maxRowsShow = 4
)

var (
	settingsPanel = s.Of(s.Width(580), s.MaxWidth(580), s.Gap(10), s.Padding(18))
	deviceRow     = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8), s.Align(s.Center), s.PaddingX(4))
	section       = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.MarginTop(4))
	settingLine   = s.Of(s.Gap(10), s.Align(s.Center), s.Height(34))
	iconChoice    = s.Of(s.Width(34), s.Height(34), s.Padding(0), s.Radius(8), s.BorderWidth(1),
		s.BorderColor(s.Transparent), s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	iconChosen   = s.Of(iconChoice, s.BorderColor(theme.Accent), s.Background(theme.Accent.Alpha(0.14)))
	settingsBody = s.Of(s.Height(340), s.Gap(10))
	// A setting that turns on and off: a click anywhere on its line flips
	// it, and the line lights up under the pointer.
	toggleRow = s.Of(s.Gap(10), s.Align(s.Center), s.Height(38), s.PaddingX(8), s.MarginX(-8), s.Radius(8),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	// subOption is one under a setting, while that is on.
	subOption = s.Of(toggleRow, s.PaddingLeft(36), s.Height(34),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true, Height: true}),
		s.Enter(s.Opacity(0), s.Y(-6), s.Height(0)), s.Exit(s.Opacity(0), s.Y(-6), s.Height(0)))
	saveLink = s.Of(s.Gap(6), s.Height(28), s.PaddingX(8), s.Radius(8), s.BorderWidth(0), s.FontSize(13),
		s.NoShrink(true), s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Disabled(s.Opacity(0.6)))
	tabGroup = s.Of(s.Align(s.Stretch), s.Padding(2), s.Gap(2), s.Radius(6),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	tabSegment = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Gap(5), s.Padding(5, 8), s.Radius(4), s.FontSize(13),
		s.NoShrink(true), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Checked(s.TextColor(s.Palette.Text), s.Background(s.LightDark(s.Palette.Background, s.Palette.SurfacePressed)),
			s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.12)})))
	linkButton = s.Of(s.Gap(6), s.Height(32), s.BorderWidth(0), s.Background(s.Transparent),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.TextColor(theme.Accent))
)

// Settings is the dialog, open while st.SettingsOpen is.
func Settings(st *app.State) {
	ui.Dialog(st.SettingsOpen, func(panel ui.Element) {
		panel.Label("Settings").Style(settingsPanel)
		page := st.SettingsPage

		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			settingsTabs(page)
			ui.Spacer()
			ui.Button("").Label("Close settings").Style(theme.GhostIcon).
				OnClick(func() { st.SettingsOpen.Set(false) }).
				Children(func() { ui.Icon(icons.X).Style(theme.SmallIcon) })
		})
		// Every page is as high, so switching doesn't resize the dialog.
		ui.Column().Style(settingsBody).Children(func() {
			ui.Show(func() bool { return page.Get() == 0 }, func() { devicesPage(st) })
			ui.Show(func() bool { return page.Get() == 1 }, func() {
				// It scrolls, as other people's devices add up.
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.Gap(10), s.PaddingRight(12)).
					Children(func() { thisComputerPage(st) })
			})
			ui.Show(func() bool { return page.Get() == 2 }, func() { sendingPage(st) })
			ui.Show(func() bool { return page.Get() == 3 }, func() { appearancePage(st) })
			ui.Show(func() bool { return page.Get() == 4 }, func() { systemPage(st) })
		})
	})
}

// settingsTabs are the pages, each with its icon: a segmented control
// with the theme's look.
func settingsTabs(page *ui.Signal[int]) {
	tabs := []struct {
		icon  *ui.SVG
		label string
	}{
		{icons.Devices, "Devices"},
		{icons.Monitor, "This computer"},
		{icons.Send, "Sending"},
		{icons.Palette, "Appearance"},
		{icons.Settings, "System"},
	}
	seg := ui.SegmentedBase(page)
	seg.Group.Label("Settings page").Style(tabGroup).Children(func() {
		for _, t := range tabs {
			seg.Segment().Label(t.label).Style(tabSegment).Children(func() {
				ui.Icon(t.icon).Style(s.Width(15), s.Height(15), s.NoShrink(true))
				ui.Text(t.label).Style(s.SingleLine(true))
			})
		}
	})
}

func devicesPage(st *app.State) {
	renaming := ui.NewSignal[*model.Device](nil)

	ui.List(st.Devices, func(d *model.Device) *model.Device { return d }, func(d *model.Device, _ ui.ListRow) {
		settingsDevice(st, d, renaming)
	}).
		RowHeight(deviceRowH).
		Reorder(st.MoveDevices).
		MoveAnimation(ui.Snappy).
		OnActivate(func(d *model.Device) { renaming.Set(d) }).
		RowLabel(func(d *model.Device) string { return d.PeekName() }).
		Label("Devices").
		Style(s.Dynamic(func() s.Attr {
			return s.Height(float32(min(len(st.Devices.Get()), maxRowsShow) * deviceRowH))
		}))

	addDevice(st)
}

// settingsDevice is one row of the devices: a grip, the icon, which
// changes on a click, the name over its host and OS, its status, and
// buttons to hide and to remove it.
func settingsDevice(st *app.State, d *model.Device, renaming *ui.Signal[*model.Device]) {
	ui.Row().Style(deviceRow, s.Dynamic(func() s.Attr {
		if d.Shown.Get() {
			return s.Attr{}
		}
		return s.Opacity(0.5)
	})).
		ContextMenu(func(m *ui.Menu) {
			m.Item("Rename").OnClick(func() { renaming.Set(d) })
			m.Item(hideLabel(d)).OnClick(func() { d.Shown.Set(!d.Shown.Peek()) })
			m.Separator()
			m.Item("Remove").OnClick(func() { st.RemoveDevice(d) })
		}).
		Children(func() {
			ui.Icon(icons.Grip).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
			iconPicker(d)
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(1), s.Align(s.Start)).Children(func() {
				ui.Show(func() bool { return renaming.Get() == d }, func() {
					nameField(d.PeekName(),
						func(name string) { st.RenameDevice(d, name); renaming.Set(nil) },
						func() { renaming.Set(nil) })
				}, func() {
					ui.Text(d.Name).Style(s.FontSize(14), s.SingleLine(true))
				})
				ui.Text(d.Host).Style(theme.Muted, s.SingleLine(true))
			})
			saveToLink(st, d)
			ui.Button("").Label(func() string { return hideLabel(d) + " " + d.Host }).Style(theme.GhostIcon).
				OnClick(func() { d.Shown.Set(!d.Shown.Peek()) }).
				Children(func() {
					ui.Icon(func() *ui.SVG {
						if d.Shown.Get() {
							return icons.Eye
						}
						return icons.EyeOff
					}).Style(theme.SmallIcon, s.TextColor(s.Palette.TextMuted))
				})
			ui.Button("").Label("Remove " + d.Host).Tooltip("Remove").Style(theme.GhostIcon).
				OnClick(func() { st.RemoveDevice(d) }).
				Children(func() {
					ui.Icon(icons.Trash).Style(theme.SmallIcon, s.TextColor(s.Palette.TextMuted))
				})
		})
}

func hideLabel(d *model.Device) string {
	if d.Shown.Get() {
		return "Hide"
	}
	return "Show"
}

// saveToLink is where sends to the device land; a click chooses another
// folder on it. Phones, and devices offline, keep theirs.
func saveToLink(st *app.State, d *model.Device) {
	ui.Button("").Label("Save location of " + d.Host).
		Tooltip(func() string {
			switch {
			case d.Kind == model.Phone:
				return "Phones save to Downloads"
			case d.Shared:
				return "Other people's devices save to Downloads"
			case !d.Online.Get():
				return "Choose once it's online"
			}
			return "Change where it saves"
		}).
		Disabled(func() bool { return !d.CanBrowse() }).
		Style(saveLink).
		OnClick(func() { st.OpenSaveToPicker(d) }).
		Children(func() {
			ui.Icon(icons.Folder).Style(s.Width(14), s.Height(14))
			ui.Text(d.SaveName).Style(s.SingleLine(true), s.MaxWidth(140))
		})
}

// iconPicker is the device's icon, which opens a choice of icons: the
// one its OS gives (Automatic), the logos, and plain computer, laptop and
// phone.
func iconPicker(d *model.Device) {
	open := ui.NewSignal(false)
	btn := ui.Button("").Label("Icon of "+d.Host).Tooltip("Change icon").Style(theme.GhostIcon, s.Width(32), s.Height(32)).
		OnClick(func() { open.Set(!open.Peek()) }).
		Children(func() {
			ui.Icon(func() *ui.SVG { return icons.ForDevice(d.ShownIcon()) }).Style(s.Width(20), s.Height(20))
		})
	ui.Popover(btn, open, func(panel ui.Element) {
		panel.Label("Choose an icon").Style(s.Padding(10), s.Gap(8))
		ui.Text("Icon").Style(section, s.MarginTop(0))
		ui.Row().Style(s.Gap(4)).Children(func() {
			choice := func(ic model.Icon, svg *ui.SVG, label string) {
				ui.Button("").Label(label).Tooltip(label).
					Style(s.Dynamic(func() s.Attr {
						if d.Icon.Get() == ic {
							return iconChosen
						}
						return iconChoice
					})).
					OnClick(func() { d.Icon.Set(ic); open.Set(false) }).
					Children(func() { ui.Icon(svg).Style(s.Width(20), s.Height(20)) })
			}
			choice(model.IconAuto, icons.ForDevice(d.AutoIcon()), "Automatic")
			ui.Box().Style(s.Width(1), s.Height(24), s.Background(s.Palette.Border), s.MarginX(4))
			for _, ic := range model.Icons {
				choice(ic, icons.ForDevice(ic), ic.String())
			}
		})
	})
}

// addDevice is the link that opens a field for another device's
// Tailscale name or address.
func addDevice(st *app.State) {
	adding := ui.NewSignal(false)
	typed := ui.NewSignal("")
	problem := ui.NewSignal("")
	add := func() {
		if msg := st.AddDevice(typed.Peek()); msg != "" {
			problem.Set(msg)
			return
		}
		problem.Set("")
		typed.Set("")
		adding.Set(false)
	}
	ui.Show(adding, func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			in := ui.TextInput(typed).Placeholder("Tailscale name or 100.x.y.z").OnSubmit(add).
				Label("Tailscale name or address").Style(s.Grow(1), s.Height(32))
			in.Focus()
			ui.PrimaryButton("Add").Style(theme.AccentButton, s.Height(32)).OnClick(add)
		})
		ui.Show(func() bool { return problem.Get() != "" }, func() {
			ui.Text(problem).Style(theme.ErrorText)
		})
	}, func() {
		ui.Button("").Label("Add a computer").Style(linkButton).
			OnClick(func() { adding.Set(true) }).
			Children(func() {
				ui.Icon(icons.Plus).Style(theme.SmallIcon)
				ui.Text("Add a computer")
			})
	})
}

// sendingPage is what goes on the other computer's clipboard.
func sendingPage(st *app.State) {
	c := st.Clipboard
	ui.Text("Copy to their clipboard").Style(section)
	ui.Column().Style(s.Gap(2)).Children(func() {
		clipSwitch(icons.Photo, "Images", c.Images, c.ImagesOnly)
		clipSwitch(icons.Text, "Text and links", c.Text, c.TextOnly)
		clipSwitch(icons.File, "Files and archives", c.Files, c.FilesOnly)
		clipSwitch(icons.Folder, "Folders", c.Folders, c.FoldersOnly)
	})
}

// clipSwitch turns copying things of a kind on and off, with under it,
// while on, a choice to send them to the clipboard alone by default.
func clipSwitch(svg *ui.SVG, label string, on, only *ui.Signal[bool]) {
	toggleLine(svg, label, "Copy "+label+" to their clipboard", on)
	if only == nil {
		return
	}
	ui.Show(on, func() {
		subToggle("Clipboard only by default", label+": clipboard only by default", only)
	})
}

// toggleLine is a setting that turns on and off, with its icon and name:
// the whole line is its switch. label names it for assistive technology
// and tests.
func toggleLine(svg *ui.SVG, text, label string, on *ui.Signal[bool]) {
	ui.Row().Style(toggleRow).
		Role(ui.RoleSwitch).Label(label).Checked(on.Get).Focusable().
		OnClick(func() { on.Set(!on.Peek()) }).
		Children(func() {
			ui.Icon(svg).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
			ui.Text(text).Style(s.Grow(1), s.FontSize(14))
			ui.Switch(on, "").IgnoreInput(true)
		})
}

// subToggle is a setting under another, indented, which turns on and off
// as toggleLine's does.
func subToggle(text, label string, on *ui.Signal[bool]) {
	ui.Row().Style(subOption).
		Role(ui.RoleSwitch).Label(label).Checked(on.Get).Focusable().
		OnClick(func() { on.Set(!on.Peek()) }).
		Children(func() {
			ui.Text(text).Style(s.Grow(1), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Switch(on, "").IgnoreInput(true)
		})
}

// systemPage is starting with the computer, Quick Paste, and the version.
func systemPage(st *app.State) {
	sys := st.Sys
	ui.Text("Startup").Style(section)
	ui.Column().Style(s.Gap(2)).Children(func() {
		toggleLine(icons.Power, "Start at login", "Start at login", sys.StartAtLogin)
		ui.Show(sys.StartAtLogin, func() {
			subToggle("Open the window", "Open the window", sys.OpenWindow)
		})
	})

	quickPasteSettings(st)

	ui.Text("Version").Style(section, s.MarginTop(10))
	ui.Row().Style(settingLine).Children(func() {
		ui.Text("VoidDrop " + st.Version()).Style(s.FontSize(14))
		ui.Text(func() string {
			if v := sys.NewVersion.Get(); v != "" {
				return v + " is out"
			}
			return ""
		}).Style(theme.Muted, s.Grow(1), s.SingleLine(true), s.MarginLeft(8))
		ui.Show(func() bool { return sys.NewVersion.Get() != "" }, func() {
			ui.PrimaryButton(func() string { return "Update to " + sys.NewVersion.Get() }).
				Style(theme.AccentButton).OnClick(st.CheckForUpdates)
		}, func() {
			ui.Button("Check for updates").OnClick(st.CheckForUpdates)
		})
	})
}

// quickPasteSettings turn Quick Paste on and off, and set its shortcut.
func quickPasteSettings(st *app.State) {
	q := &st.Quick
	ui.Text("Quick Paste").Style(section, s.MarginTop(10))
	ui.Column().Style(s.Gap(2)).Children(func() {
		toggleLine(icons.Copy, "Open Quick Paste with a shortcut", "Quick Paste", q.Enabled)
		ui.Show(q.Enabled, func() {
			ui.Row().Style(subOption).Children(func() {
				ui.Text("Shortcut").Style(s.Grow(1), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.ShortcutRecorder(q.Keys).Label("Quick Paste shortcut").Style(s.Width(170))
			})
			ui.Show(func() bool { return q.KeysError.Get() != "" }, func() {
				ui.Text(q.KeysError).Style(theme.ErrorText, s.PaddingLeft(28), s.MarginTop(-2))
			})
		})
	})
}
