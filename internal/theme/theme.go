// Package theme holds the colors and styles VoidDrop's views share. Colors
// follow the desktop's theme and accent.
package theme

import s "github.com/egoist/mygo/style"

// The desktop's accent color.
var (
	Accent        = s.Palette.Accent
	AccentHover   = s.Palette.AccentHover
	AccentPressed = s.Palette.AccentPressed
	AccentText    = s.Palette.AccentText
)

// Text.
var (
	Muted     = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
	Heading   = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	ErrorText = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
)

// Buttons.
var (
	// AccentButton fills a button with the accent color: the one action of a
	// view.
	AccentButton = s.Of(s.Background(Accent), s.TextColor(AccentText), s.BorderWidth(0),
		s.Hover(s.Background(AccentHover)), s.Pressed(s.Background(AccentPressed)),
		s.Disabled(s.Opacity(0.4)))
	// IconButton is a square button showing only an icon.
	IconButton = s.Of(s.Width(32), s.Height(32), s.Padding(0), s.Radius(8))
	// GhostIcon is an icon button with no face until hovered.
	GhostIcon = s.Of(s.Width(28), s.Height(28), s.Padding(0), s.Radius(8), s.BorderWidth(0),
		s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)))
	// SmallIcon is the icon of a GhostIcon.
	SmallIcon = s.Of(s.Width(16), s.Height(16))
)

// Status dots: online and offline.
var (
	DotOn  = s.Of(s.Width(7), s.Height(7), s.Radius(4), s.Background(s.Palette.Success))
	DotOff = s.Of(DotOn, s.Background(s.Palette.TextMuted))
)

// Dot is the status dot of a device.
func Dot(online bool) s.Attr {
	if online {
		return DotOn
	}
	return DotOff
}
