package views

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/theme"
)

var (
	// The zone's dashed edge is drawn by drawDashes, so that it bends
	// around the corners.
	zone        = s.Of(s.Grow(1), s.Gap(12), s.Padding(20, 20, 16, 20), s.Radius(zoneRadius))
	zoneHot     = s.Of(zone, s.Background(theme.Accent.Alpha(0.08)))
	arrowMotion = ui.Animate(&ui.Transition{Animation: ui.Bouncy, Pose: true, Colors: true})
	promptBox   = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
		// It goes at once as a card comes, which falls where it was.
		ui.Animate(&ui.Transition{Animation: ui.Smooth, Opacity: true, Pose: true, ExitDuration: 60 * time.Millisecond}),
		s.Enter(s.Opacity(0), s.Scale(0.96)), s.Exit(s.Opacity(0)))
	middle = s.Of(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8))
)

// DropZone is the dashed card that takes dropped files: what to do while it
// is empty, the album once it holds something, and the send bar under them.
func DropZone(st *app.State) {
	over := ui.NewSignal(false)
	el := ui.Column().
		Style(s.Dynamic(func() s.Attr {
			if over.Get() {
				return zoneHot
			}
			return zone
		})).
		Label("Drop zone").
		OnFileDragOver(over.Set).
		OnFileDrop(st.AddPaths).
		Draw(func(p *ui.Painter, r ui.Rect) {
			c := s.Palette.BorderStrong
			if over.Peek() {
				c = theme.Accent
			}
			drawDashes(p, r, c)
		}).
		Children(func() {
			// The album is always there, even empty, so that the first
			// card drops in as the others do.
			ui.Column().Style(middle).Children(func() { album(st, over, 1) })
			SendBar(st)
		})
	ui.Watch(over.Get, func(bool, bool) { el.Repaint() })
}

const (
	zoneRadius = 16
	zoneBorder = 2
	dashLength = 6
	gapLength  = 5
)

// drawDashes strokes the zone's edge in dashes that follow its rounded
// corners, spaced so that a whole number of them fits around it.
func drawDashes(p *ui.Painter, r ui.Rect, c s.Color) {
	h := float32(zoneBorder) / 2
	x0, y0, x1, y1 := r.X+h, r.Y+h, r.X+r.W-h, r.Y+r.H-h
	rad := min(float32(zoneRadius)-h, (x1-x0)/2, (y1-y0)/2)
	if rad <= 0 {
		return
	}
	k := rad * 0.5523 // a quarter circle as a cubic curve
	path := new(ui.Path).
		MoveTo(x0+rad, y0).LineTo(x1-rad, y0).
		CubeTo(x1-rad+k, y0, x1, y0+rad-k, x1, y0+rad).LineTo(x1, y1-rad).
		CubeTo(x1, y1-rad+k, x1-rad+k, y1, x1-rad, y1).LineTo(x0+rad, y1).
		CubeTo(x0+rad-k, y1, x0, y1-rad+k, x0, y1-rad).LineTo(x0, y0+rad).
		CubeTo(x0, y0+rad-k, x0+rad-k, y0, x0+rad, y0).Close()
	perimeter := 2*(x1-x0+y1-y0) - (8-2*math.Pi)*rad
	n := max(1, float32(math.Round(float64(perimeter/(dashLength+gapLength)))))
	scale := perimeter / (n * (dashLength + gapLength))
	path.Cap(ui.ButtCap).Dash(0, dashLength*scale, gapLength*scale)
	t := p.Theme()
	p.StrokePath(path, zoneBorder, t.Resolve(c))
}

// emptyPrompt says what to do while the album is empty, over it.
func emptyPrompt(st *app.State, over *ui.Signal[bool]) {
	ui.Column().Style(promptBox).Children(func() { prompt(st, over) })
}

func prompt(st *app.State, over *ui.Signal[bool]) {
	// The arrow lifts toward a file held over the zone.
	ui.Icon(icons.Upload).Style(s.Width(30), s.Height(30), arrowMotion, s.Dynamic(func() s.Attr {
		if over.Get() {
			return s.Of(s.Y(-8), s.Scale(1.2), s.TextColor(theme.Accent))
		}
		return s.Of(s.Y(0), s.Scale(1), s.TextColor(s.Palette.TextMuted))
	}))
	ui.Text(func() string {
		if st.Quick.Open.Get() {
			return "Nothing pasted yet"
		}
		if n := st.Target.Get().Name(); n != "" {
			return "Drop files for " + n
		}
		return "Drop files to send"
	}).Style(s.FontSize(15))
	ui.Text("or press " + ui.ShortcutText(ui.Cmd, ui.KeyV) + " to paste").Style(theme.Muted)
	ui.Show(func() bool { return st.Status.Get() != "" }, func() {
		ui.Text(st.Status).Style(s.FontSize(13), s.MarginTop(8))
	})
}
