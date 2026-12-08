package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemeMode is light, dark, or as the computer is.
type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
)

// AccentPreset is one of the accent colors to choose from.
type AccentPreset struct {
	ID, Name string
	Color    s.Color
}

// Accents are the accent colors of the Appearance page, pink first: the
// one VoidDrop started with, GNOME's pink.
var Accents = []AccentPreset{
	{"pink", "Pink", s.RGB(213, 97, 153)},
	{"blue", "Blue", s.RGB(53, 132, 228)},
	{"purple", "Purple", s.RGB(145, 65, 172)},
	{"green", "Green", s.RGB(58, 148, 74)},
	{"orange", "Orange", s.RGB(237, 91, 0)},
}

// Look is how VoidDrop looks: its theme and accent color.
type Look struct {
	Mode   *ui.Signal[ThemeMode]
	Accent *ui.Signal[string] // an AccentPreset's ID
}

func newLook() Look {
	return Look{Mode: ui.NewSignal(ThemeSystem), Accent: ui.NewSignal(Accents[0].ID)}
}

// AccentColor is the accent chosen, following it.
func (l Look) AccentColor() s.Color {
	id := l.Accent.Get()
	for _, a := range Accents {
		if a.ID == id {
			return a.Color
		}
	}
	return Accents[0].Color
}

// UseLook puts back the look kept, where it is one VoidDrop knows.
func (st *State) UseLook(mode, accent string) {
	switch m := ThemeMode(mode); m {
	case ThemeLight, ThemeDark, ThemeSystem:
		st.Look.Mode.Set(m)
	}
	for _, a := range Accents {
		if a.ID == accent {
			st.Look.Accent.Set(accent)
		}
	}
}

// ApplyLook gives the window its theme in the accent chosen, following
// the desktop's settings, as light, dark or the computer's appearance
// says. It runs in the window's effects.
func (st *State) ApplyLook() {
	c := ui.Current()
	p := c.Preferences()
	acc := st.Look.AccentColor()
	light := ui.LightTheme().WithPreferences(p).WithAccent(acc)
	dark := ui.DarkTheme().WithPreferences(p).WithAccent(acc)
	mode := st.Look.Mode.Get()
	switch mode {
	case ThemeLight:
		c.SetTheme(light)
	case ThemeDark:
		c.SetTheme(dark)
	default:
		c.SetTheme(nil)
		c.SetThemes(light, dark)
	}
	if st.Platform != nil {
		ui.Untrack(func() bool { st.Platform.SetAppearance(mode); return true })
	}
}
