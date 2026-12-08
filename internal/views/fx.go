package views

import (
	_ "embed"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// The shaders of the send animation, in fx/: each draws in a box an
// element's Draw gives it.

var (
	//go:embed fx/fill.kage
	fillSource string
	//go:embed fx/ring.kage
	ringSource string
	//go:embed fx/burst.kage
	burstSource string

	fillFx  = shader.MustCompile("package main\n" + fillSource)
	ringFx  = shader.MustCompile("package main\n" + ringSource)
	burstFx = shader.MustCompile("package main\n" + burstSource)
)

// started is when the shaders' clock started: their waves move with it.
var started = time.Now()

// seconds is the shaders' clock at the frame p paints.
func seconds(p *ui.Painter) float32 {
	return float32(p.Now().Sub(started).Seconds())
}

// accent is the desktop's accent color as p's theme resolves it, for a
// shader's uniform.
func accent(p *ui.Painter) s.Color {
	t := p.Theme()
	return t.Resolve(t.Accent)
}

// drawFill fills a card as far as progress, with the picture it shows
// (nil for none) and its color.
func drawFill(p *ui.Painter, r ui.Rect, progress float32, pic *ui.Bitmap, tint s.Color) {
	has := float32(0)
	if pic != nil {
		has = 1
	}
	fillFx.Draw(p, r, shader.Options{
		Uniforms: map[string]any{"Progress": progress, "Time": seconds(p), "Tint": tint, "HasImage": has},
		Images:   [4]*ui.Bitmap{pic},
		Radius:   16,
	})
}

// drawRing runs a line around a tile as far as progress.
func drawRing(p *ui.Painter, r ui.Rect, progress, fade float32) {
	ringFx.Draw(p, r, shader.Options{
		Uniforms: map[string]any{"Progress": progress, "Fade": fade, "Color": accent(p), "Radius": float32(12)},
	})
}

// drawBurst draws the burst of a send done, t from 0 to 1.
func drawBurst(p *ui.Painter, r ui.Rect, t float32) {
	burstFx.Draw(p, r, shader.Options{Uniforms: map[string]any{"T": t, "Color": accent(p)}})
}
