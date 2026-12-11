package views

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/theme"
)

// The viewer shows a picture of the stack big, as a click on its card
// asks. A click anywhere, Escape or ✕ closes it.

const (
	viewMaxW = 560
	viewMaxH = 440
	// viewSide is the most pixels the big picture keeps on a side: sharp
	// at 2x.
	viewSide = 1600
)

var (
	viewerPanel = s.Of(s.Padding(0), s.Radius(14), s.Overflow(s.Clip), s.Gap(0), s.Background(s.RGB(18, 18, 20)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Opacity: true}),
		s.Enter(s.Opacity(0), s.Scale(0.9)), s.Exit(s.Opacity(0), s.Scale(0.95)))
	viewerClose = s.Of(s.Position(s.Absolute), s.Top(10), s.Right(10), s.Width(30), s.Height(30),
		s.Padding(0), s.Radius(15), s.BorderWidth(0), s.ZIndex(10),
		s.Background(s.RGBA(0, 0, 0, 0.55)), s.TextColor(s.RGB(255, 255, 255)),
		s.Hover(s.Background(s.RGBA(0, 0, 0, 0.75))))
	viewerCaption = s.Of(s.Width(s.Fill), s.PaddingX(14), s.PaddingY(10), s.Gap(8), s.Align(s.Center),
		s.Background(s.RGB(28, 28, 31)))
)

// Viewer is the dialog, open while st.ViewerOpen is.
func Viewer(st *app.State) {
	ui.Dialog(st.ViewerOpen, func(panel ui.Element) {
		it, ok := st.Viewed()
		if !ok || it.Preview == nil {
			ui.Current().Post(func() { st.ViewerOpen.Set(false) })
			return
		}
		pic := bigPicture(it)
		w, h := fitIn(pic, viewMaxW, viewMaxH)
		// As wide as the picture: a dialog's own width would leave a band.
		panel.Label(it.Name).Style(viewerPanel, s.Width(w), s.MinWidth(0), s.MaxWidth(w)).
			OnClick(func() { st.ViewerOpen.Set(false) })
		ui.Image(pic).Fit(ui.Contain).Style(s.Width(w), s.Height(h))
		ui.Row().Style(viewerCaption).Children(func() {
			ui.Text(it.Name).Style(s.FontSize(13), s.TextColor(s.RGB(240, 240, 240)), s.SingleLine(true), s.Grow(1), s.Basis(0))
			ui.Text(it.Detail).Style(theme.Muted, s.TextColor(s.RGB(160, 160, 165)))
		})
		ui.Button("").Label("Close").Style(viewerClose).
			OnClick(func() { st.ViewerOpen.Set(false) }).
			Children(func() { ui.Icon(icons.X).Style(theme.SmallIcon) })
	})
}

// bigPicture decodes the image again at a size for the viewer: the card's
// preview is small. It falls back on the preview.
func bigPicture(it model.Item) *ui.Bitmap {
	if data, err := it.ImageBytes(); err == nil {
		if b, err := ui.DecodeBitmapScaled(data, viewSide); err == nil {
			return b
		}
	}
	return it.Preview
}

// fitIn is the size, in DIPs, that shows b whole within maxW×maxH, no
// larger than it is.
func fitIn(b *ui.Bitmap, maxW, maxH float32) (float32, float32) {
	pw, ph := b.Size()
	w, h := float32(pw), float32(ph)
	if w == 0 || h == 0 {
		return maxW, maxH
	}
	k := min(maxW/w, maxH/h, 1)
	// Tiny pictures still show at a size worth looking at.
	if w*k < 320 && h*k < 320 {
		k = min(320/w, 320/h, maxW/w, maxH/h)
	}
	return w * k, h * k
}
