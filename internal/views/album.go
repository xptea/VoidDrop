package views

import (
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/xptea/voiddrop/internal/app"
	"github.com/xptea/voiddrop/internal/icons"
	"github.com/xptea/voiddrop/internal/model"
	"github.com/xptea/voiddrop/internal/theme"
)

// The album is the stack of things to send in the middle of the drop zone:
// the last few added, the newest on top, each showing its picture, text or
// kind. New cards drop onto it from above. Hovering it fans the cards out
// in an arc, and the card under the pointer lifts forward with a button
// that takes it off. With more than fit, the wheel turns the fan: cards
// slide in at one end as others leave at the other.
//
// Sending fills each card with its own color, rising as a wavy liquid
// with the percent on top (fx/fill.kage); once sent the cards fly off and
// a check bursts in their place (fx/burst.kage).

const (
	cardSide  = 168
	maxCards  = 5
	stackW    = 520
	fanStep   = 92
	fanScale  = 0.8
	liftScale = 0.9
)

var (
	cardShadow = s.Shadow(
		s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(0, 0, 0, 0.18)},
		s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.22)},
	)
	// The card moves and casts the shadow; its face, inside, is clipped
	// to its corners, so the remove button can hang over the corner.
	cardBox = s.Of(s.Position(s.Absolute), s.Left((stackW-cardSide)/2), s.Top(20),
		s.Width(cardSide), s.Height(cardSide), s.Radius(16), cardShadow)
	cardInner = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Radius(16), s.Overflow(s.Clip),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	cardSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.18}}
	cardMotion = ui.Animate(&ui.Transition{Animation: cardSpring, Pose: true, Opacity: true})
	// A card comes in dropped from above, turned, and settles on the stack.
	cardEnter = s.Enter(s.Opacity(0), s.Y(-90), s.Scale(1.18), s.Rotate(-10))
	// Taken off, it shrinks away; sent, it flies up, out of the window.
	cardRemoved = s.Exit(s.Opacity(0), s.Scale(0.7))
	cardSent    = s.Exit(s.Opacity(0), s.Y(-260), s.Scale(0.55), s.Rotate(6))

	percent = s.Of(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Align(s.Center), s.Justify(s.Center))
	percentText = s.Of(s.FontSize(30), s.FontWeight(s.Bold), s.TextColor(s.RGB(255, 255, 255)),
		s.PaddingX(12), s.PaddingY(2), s.Radius(12), s.Background(s.RGBA(0, 0, 0, 0.35)))
	fillLayer = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill))

	sentBox = s.Of(s.Position(s.Absolute), s.Left((stackW-200)/2), s.Top(0), s.Width(200), s.Height(cardSide+40),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(10))
	sentCheck = s.Of(s.Width(64), s.Height(64), s.Radius(32), s.Align(s.Center), s.Justify(s.Center),
		s.Background(theme.Accent), s.TextColor(theme.AccentText),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 24, Color: theme.Accent.Alpha(0.45)}),
		ui.Animate(&ui.Transition{Animation: ui.Bouncy, Pose: true, Opacity: true}),
		s.Enter(s.Opacity(0), s.Scale(0.3), s.Rotate(-25)))
	sentText = s.Of(s.FontSize(14), s.TextAlign(s.Center), s.MaxWidth(320),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Spring: ui.Smooth.Spring, Delay: 120 * time.Millisecond}, Pose: true, Opacity: true}),
		s.Enter(s.Opacity(0), s.Y(8)))

	// Centered on the card's top right corner, half over it.
	removeButton = s.Of(s.Position(s.Absolute), s.Top(-12), s.Right(-12), s.Width(28), s.Height(28),
		s.Padding(0), s.Radius(14), s.BorderWidth(0),
		s.Background(s.RGB(30, 30, 33)), s.TextColor(s.RGB(255, 255, 255)),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(0, 0, 0, 0.35)}),
		s.Hover(s.Background(s.Palette.Danger), s.Scale(1.08)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Pose: true, Colors: true}),
		s.Opacity(0), s.GroupHover(s.Opacity(1)), s.FocusVisible(s.Opacity(1)))
	badge = s.Of(s.Position(s.Absolute), s.Left((stackW+cardSide)/2-12), s.Top(6), s.ZIndex(200),
		s.MinWidth(26), s.Height(26), s.PaddingX(7), s.Radius(13), s.Align(s.Center), s.Justify(s.Center),
		s.Background(theme.Accent), s.TextColor(theme.AccentText), s.FontSize(13), s.FontWeight(s.Bold))

	// How the cards under the top one sit while stacked: turned and offset.
	stackRot = [maxCards]float32{0, 8, -9, 13, -14}
	stackX   = [maxCards]float32{0, 14, -14, 22, -22}
)

// album scales the stack independently of its status and time estimate.
func album(st *app.State, over *ui.Signal[bool], scale float32) {
	count := func() int { return len(st.Items.Get()) }
	// back is how many cards the wheel has turned back from the newest,
	// and turn the way it last turned: -1 back, 1 forward, 0 not.
	back, turn := ui.NewSignal(0), ui.NewSignal(0)
	shown := func() []model.Item { return cardsAt(st.Items.Get(), back.Get()) }
	ui.Watch(func() int { return len(st.Items.Get()) }, func(n, prev int) {
		turn.Set(0)
		if n > prev {
			back.Set(0) // to see what was just added
		} else {
			back.Set(min(back.Peek(), max(n-maxCards, 0)))
		}
	})
	var wheel float32 // a touchpad's scrolling, not yet a whole card
	step := func(d int) {
		b := back.Peek() - d
		if b < 0 || b > len(st.Items.Peek())-maxCards {
			return
		}
		turn.Set(d)
		back.Set(b)
	}
	hovered := ui.NewSignal(false)
	idle := func() bool { return st.Phase.Get() == app.Idle }
	// The cards fan out while hovered, but not while they send.
	fanned := func() bool { return hovered.Get() && idle() }
	lifted := ui.NewSignal(0) // the ID of the card under the pointer

	ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
		// Scale paints around the center. Give the unused space back to layout.
		const stackH = cardSide + 40
		ui.Box().Style(s.Width(stackW), s.Height(stackH), s.Scale(scale),
			s.MarginX(stackW*(scale-1)/2), s.MarginY(stackH*(scale-1)/2)).
			OnHover(func(in bool) {
				hovered.Set(in)
				if !in {
					lifted.Set(0)
				}
			}).
			OnScroll(func(ev ui.ScrollEvent) bool {
				if len(st.Items.Peek()) <= maxCards || st.Phase.Peek() != app.Idle {
					return false
				}
				d := ev.DY
				if abs(ev.DX) > abs(ev.DY) {
					d = ev.DX
				}
				if !ev.Precise {
					// A wheel's notch turns it a card.
					if d != 0 {
						step(sign(d))
					}
					return true
				}
				const perCard = 40
				wheel += d
				for ; wheel >= perCard; wheel -= perCard {
					step(1)
				}
				for ; wheel <= -perCard; wheel += perCard {
					step(-1)
				}
				return true
			}).
			Children(func() {
				// Under the cards, so the first one falls over it.
				ui.Show(func() bool { return count() == 0 && st.Phase.Get() == app.Idle }, func() { emptyPrompt(st, over) })
				ui.For(shown, func(it model.Item) int { return it.ID }, func(it model.Item) {
					albumCard(st, it, func() (s.Attr, bool) {
						l := lifted.Get()
						if !idle() {
							l = 0
						}
						return cardPose(shown(), it.ID, fanned(), l)
					}, lifted, turn)
				})
				ui.Show(func() bool { return count() >= 2 && idle() }, func() {
					ui.Row().Style(badge, cardMotion, s.Exit(s.Opacity(0), s.Scale(0.6)), s.Dynamic(func() s.Attr {
						if fanned() {
							return s.Of(s.Opacity(0), s.Scale(0.6))
						}
						return s.Opacity(1)
					})).Children(func() {
						ui.Text(func() string { return strconv.Itoa(count()) })
					})
				})
				ui.Show(func() bool { return st.Phase.Get() == app.Sent }, func() { sentMark(st) })
			})
		ui.Text(func() string {
			switch st.Phase.Get() {
			case app.Sending:
				return "Sending to " + st.Target.Get().Name() + "…"
			case app.Sent:
				return ""
			}
			if count() == 0 {
				return ""
			}
			if msg := st.Status.Get(); msg != "" {
				return msg // why the last send didn't go
			}
			if count() > maxCards {
				return fmt.Sprintf("Scroll to see all %d", count())
			}
			return "Drop or paste to add more"
		}).Style(theme.Muted, s.MarginTop(4), s.Height(16), s.Dynamic(func() s.Attr {
			if st.Status.Get() != "" && count() > 0 && st.Phase.Get() == app.Idle {
				return s.TextColor(s.Palette.Danger)
			}
			return s.Attr{}
		}))
		// While sending, about how long it has to go.
		ui.Box().Style(s.Width(320), s.Height(18), s.MarginTop(2)).Children(func() {
			ui.Show(st.Sending, func() { sendTimeLeft(st) })
		})
	})
}

// sentMark is the check that bursts in where the cards were, and what was
// sent.
func sentMark(st *app.State) {
	burst := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	ui.Column().Style(sentBox).Children(func() {
		sparks := ui.Box().Style(s.Position(s.Absolute), s.Left(-20), s.Top(-26), s.Width(240), s.Height(240)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				drawBurst(p, r, burst.Peek())
			})
		ui.Watch(burst.Get, func(_, _ float32) { sparks.Repaint() })
		ui.Box().Style(sentCheck).Label("Sent").Children(func() {
			ui.Icon(icons.Check).Style(s.Width(30), s.Height(30))
		})
		ui.Text("Sent").Style(sentText)
	})
}

func albumCard(st *app.State, it model.Item, pose func() (s.Attr, bool), lifted, turn *ui.Signal[int]) {
	sending := func() bool { return st.Phase.Get() == app.Sending }
	var last s.Attr // the pose it had last, which it keeps as it leaves
	card := ui.Box().Group()
	if it.Preview != nil {
		// A picture opens big on a click.
		card.Label("View " + it.Name).
			OnClick(func() {
				if st.Phase.Peek() == app.Idle {
					st.View(it.ID)
				}
			})
	}
	card.
		Style(cardBox, cardMotion, s.Cursor(func() s.CursorShape {
			if it.Preview != nil && st.Phase.Get() == app.Idle {
				return s.CursorPointer
			}
			return 0
		}), s.Dynamic(func() s.Attr {
			// Turned in by the wheel, a card slides in at one end of the fan
			// and the one it replaces out at the other; else it drops in.
			enter, exit := cardEnter, cardRemoved
			if t := float32(turn.Get()); t != 0 {
				enter = s.Enter(s.Opacity(0), s.X(t*3*fanStep), s.Y(36), s.Scale(fanScale*0.8), s.Rotate(t*24))
				exit = s.Exit(s.Opacity(0), s.X(-t*3*fanStep), s.Y(36), s.Scale(fanScale*0.8), s.Rotate(-t*24))
			}
			if st.Phase.Get() != app.Idle {
				exit = cardSent
			}
			if p, ok := pose(); ok {
				last = p
			}
			return s.Of(last, enter, exit)
		})).
		OnHover(func(in bool) {
			if in {
				lifted.Set(it.ID)
			} else if lifted.Peek() == it.ID {
				lifted.Set(0)
			}
		}).
		Children(func() {
			ui.Box().Style(cardInner).Children(func() {
				cardFace(it)
				ui.Show(sending, func() { cardFill(st, it) })
			})
			ui.Show(func() bool { return !sending() }, func() {
				ui.Button("").Label("Remove " + it.Name).Style(removeButton).
					OnClick(func() { st.Remove(it.ID) }).
					Children(func() { ui.Icon(icons.X).Style(s.Width(14), s.Height(14)) })
			})
		})
}

// cardFill is the liquid filling a card as it sends, and the percent.
func cardFill(st *app.State, it model.Item) {
	ui.Box().Style(fillLayer, ui.Animate(&ui.Transition{Animation: ui.Smooth, Opacity: true}), s.Enter(s.Opacity(0))).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.AnimationFrame() // the liquid waves on its own
			tint := it.Tint
			if !it.HasTint {
				tint = accent(p)
			}
			drawFill(p, r, st.Progress.Peek(), it.Preview, tint)
		})
	ui.Column().Style(percent).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%d%%", int(st.Progress.Get()*100+0.5)) }).Style(percentText)
	})
}

// cardsAt are the items the stack draws, back cards from the newest, the
// last added last (on top).
func cardsAt(its []model.Item, back int) []model.Item {
	if len(its) <= maxCards {
		return its
	}
	end := len(its) - min(max(back, 0), len(its)-maxCards)
	return its[end-maxCards : end]
}

func abs(v float32) float32 { return max(v, -v) }

func sign(v float32) int {
	if v < 0 {
		return -1
	}
	return 1
}

// cardPose places one card: stacked under the top one, or fanned out in an
// arc, lifted forward while the pointer is on it. A card no longer among
// cards, as it leaves, gets none (false): it keeps the pose it had.
func cardPose(cards []model.Item, id int, fanned bool, lifted int) (s.Attr, bool) {
	n, i := len(cards), -1
	for k, c := range cards {
		if c.ID == id {
			i = k
		}
	}
	if i < 0 {
		return s.Attr{}, false
	}
	if !fanned || n == 1 {
		d := n - 1 - i // 0 for the top card
		op := float32(1)
		if d > 0 {
			op = 0.9 - float32(d)*0.1
		}
		return s.Of(s.ZIndex(i), s.Rotate(stackRot[d]), s.X(stackX[d]), s.Y(float32(d)*2),
			s.Scale(1), s.Opacity(op)), true
	}
	c := float32(i) - float32(n-1)/2 // from the middle, negative to the left
	if id == lifted {
		return s.Of(s.ZIndex(100), s.Rotate(c*2), s.X(c*fanStep), s.Y(-16), s.Scale(liftScale), s.Opacity(1)), true
	}
	return s.Of(s.ZIndex(i), s.Rotate(c*7), s.X(c*fanStep), s.Y(c*c*5), s.Scale(fanScale), s.Opacity(1)), true
}

// cardFace fills a card: the picture of an image, the start of a text, or
// the kind of anything else.
func cardFace(it model.Item) {
	switch {
	case it.Preview != nil:
		ui.Image(it.Preview).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
	case it.Kind == model.TextItem:
		ui.Column().Style(s.Padding(14), s.Gap(6)).Children(func() {
			ui.Icon(icons.Text).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			ui.Text(it.Text).Style(s.FontSize(13), s.MaxLines(6))
		})
	default:
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(icons.ForItem(it.Kind)).Style(s.Width(52), s.Height(52), s.TextColor(s.Palette.TextMuted))
			ui.Text(it.Label()).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		})
	}
}
