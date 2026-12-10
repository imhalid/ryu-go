package ryugo

import (
	"github.com/egoist/mygo/ui"
)

// SplitButtonOptions are the options of SplitButton: its face is a Button's, of the same color, variant and size.
type SplitButtonOptions struct {
	// Color, if set, tints both segments with that color; Variant, with Color: Soft (the default) or Solid.
	Color   ui.Color
	Variant Variant
	// Icon is the icon in front of the label.
	Icon *ui.SVG
	// Size, if not set, comes from the enclosing scope.
	Size Size
	// Disabled disables the whole control; ActionDisabled the action alone, the menu still opening.
	Disabled, ActionDisabled bool
	// MenuLabel names the arrow for assistive technology: MyGo's "More options" when empty.
	MenuLabel string
	// Glass makes the face liquid glass instead of a raised one (as a scope
	// with Options.Glass does): the action and the arrow are two drops melted into
	// one, a waist between them where the raised face has a line. The one the pointer is on swells, and its waist
	// fills out; one held shrinks away from the other, the neck between them thinning, and springs back; a press
	// sends the wave through both. Tinted with Color (Solid, the color's own), clear without.
	Glass bool
}

// SplitButton is an action joined to an arrow that opens a menu of its variants, as New page beside the pages of
// the other templates: MyGo's SplitButton, one stop of Tab whose segments Left and Right move between, Enter and
// Space clicking the action and opening the menu, Up and Down and Alt+Down opening it too, a group of a button and a
// menu button to assistive technology; with a Button's face, its press wave and its sound. Each segment lights up
// apart; the outer corners are the pill's, the inner ones square, and a line parts them. Button.Clicked reports the
// action; Arrow is given the menu, with Menu or PopoverMenuButton, or opens one of the app's on Arrow.Clicked.
//
//	sb := ryugo.SplitButton(c.Key("new"), "New page", ryugo.SplitButtonOptions{Icon: icons.Plus, Color: t.Colors.Accent})
//	// or of liquid glass: ryugo.SplitButtonOptions{Color: t.Colors.Accent, Glass: true}
//	sb.Arrow.PopoverMenuButton(func(m *ui.Menu) { … })
//	if sb.Button.Clicked() { … }
func SplitButton(c *ui.Context, label string, o SplitButtonOptions) ui.SplitButtonParts {
	t := sizedFrom(c, o.Size)
	m := t.Metrics
	p := ui.SplitButton(c, "") // its label is the Button's content, below
	g, act, arrow := p.Group, p.Button, p.Arrow
	r := t.Pill(m.BtnH)
	if t.gel {
		r = t.gelRadius(m.BtnH)
	}
	// the face is the segments', each its own: the group, MyGo's, draws none
	g.Background(ui.Color{}).Border(0, ui.Color{}).Radius(r).Height(m.BtnH).Disabled(o.Disabled)
	act.Label(label).Disabled(o.Disabled || o.ActionDisabled)
	if o.MenuLabel != "" {
		arrow.Label(o.MenuLabel)
	}
	if (o.Glass || t.glass) && !t.gel {
		glassSplit(c, t, p, label, o)
		return p
	}
	// square is the corners a segment of gel leaves square, where it meets the other
	segment := func(e ui.Element, off bool, square uint8, radius ...float32) (text ui.Color) {
		s := raisedState{hovered: e.Hovered() && !off, pressed: e.Pressed() && !off, focus: e.FocusVisible(), disabled: off, radius: r, square: square}
		text, solid := t.buttonFace(e, o.Color, o.Variant, false, s)
		e.Radius(radius...).Height(m.BtnH).Cursor(ui.CursorPointer)
		if x, w, ok := ripple(c, e, s.pressed, e.Clicked() && !off); ok && t.sounds {
			k := tonePlain
			if solid {
				k = toneSolid
			}
			pressSound(k, x, w)
		}
		return text
	}
	text := segment(act, o.Disabled || o.ActionDisabled, 0b0110, r, 0, 0, r)
	act.Center().Gap(m.BtnGap)
	if t.gel {
		act.Padding(0, 0.6*m.BtnH)
		gelLabel(act, t.buttonGel(o.Color, o.Variant, false), m.BtnH)
	} else {
		act.Padding(0, m.BtnPx).TextColor(text).FontSize(m.BtnFs).FontWeight(600).LetterSpacing(-0.01 * m.BtnFs)
	}
	act.Children(func() {
		if o.Icon != nil {
			ui.Icon(c, o.Icon)
		}
		ui.Text(c, label).NoWrap()
	})
	segment(arrow, o.Disabled, 0b1001, 0, r, r, 0)
	arrow.Center().Width(m.BtnH * 0.9).TextColor(text)
	return p
}

// glassSplit gives a SplitButton a face of liquid glass (glass.go): the group draws both drops, melted, under and over
// the segments, which draw none.
func glassSplit(c *ui.Context, t *Tokens, p ui.SplitButtonParts, label string, o SplitButtonOptions) {
	m := t.Metrics
	g, act, arrow := p.Group, p.Button, p.Arrow
	pal := glassColors(t, o.Color, o.Variant == Solid)
	arrowW := m.BtnH * 0.9
	actOff, arrowOff := o.Disabled || o.ActionDisabled, o.Disabled
	// the segments are as tall as the button, centered: MyGo's line between them, as tall as the group lets it
	// stretch, then has no height, and the waist parts them instead
	g.AlignItems(ui.Center)
	if o.Disabled {
		g.Opacity(0.4)
	}
	// each drop's own: the pointer on it (it swells), held (it gives), the keyboard's focus (its ring)
	type drop struct{ hover, held, focus float32 }
	state := func(e ui.Element, key string, off bool) drop {
		return drop{
			hover: g.AnimateTo(key+"-hover", b2f(e.Hovered() && !off), *springPop),
			held:  g.AnimateTo(key+"-held", b2f(e.Pressed() && !off), springSqueeze),
			focus: g.AnimateTo(key+"-focus", b2f(e.FocusVisible()), *springPop),
		}
	}
	for _, e := range []ui.Element{act, arrow} {
		// MyGo's own face goes: the glass is the face. Its fill on hover and press comes only over the background it
		// was built with (none), so a clear one of another color keeps it away.
		e.Height(m.BtnH).Cursor(ui.CursorPointer).FocusRing(false).Background(oklch(1, 0, 0, 0)).Border(0, ui.Color{})
	}
	a, b := state(act, "act", actOff), state(arrow, "arrow", arrowOff)
	// the wave runs through the group, both drops and both labels as one
	pressed := act.Pressed() && !actOff || arrow.Pressed() && !arrowOff
	clicked := act.Clicked() && !actOff || arrow.Clicked() && !arrowOff
	if x, w, ok := ripple(c, g, pressed, clicked); ok && t.sounds {
		k := tonePlain
		if o.Variant == Solid && o.Color != (ui.Color{}) {
			k = toneSolid
		}
		pressSound(k, x, w)
	}
	act.Center().Gap(m.BtnGap).Padding(0, m.BtnPx).TextColor(pal.text).FontSize(m.BtnFs).FontWeight(600).LetterSpacing(-0.01 * m.BtnFs)
	if o.ActionDisabled && !o.Disabled {
		act.Opacity(0.4)
	}
	act.Children(func() {
		if o.Icon != nil {
			ui.Icon(c, o.Icon)
		}
		ui.Text(c, label).NoWrap()
	})
	arrow.Center().Width(arrowW).TextColor(pal.text)

	// the drops go where the last frame laid the segments out, in the group: it may be wider than they are, as a
	// column stretches it. Until it has, the next frame is asked for.
	gb, ab, rb := g.LayoutBounds(), act.LayoutBounds(), arrow.LayoutBounds()
	x0, aw, x1 := ab.X-gb.X, ab.W, rb.X-gb.X
	if aw == 0 {
		c.AnimationFrame()
	}
	ring := t.Colors.ColorAccent500.Alpha(0.55)
	drawGlass(g, func(_, h float32) *glassScene {
		if aw == 0 {
			return nil
		}
		// a drop swells by 1.2px a side under the pointer and gives by 2px a side held
		shape := func(x, w float32, d drop) ui.Rect {
			in := 2*d.held - 1.2*d.hover
			return ui.Rect{X: x + in, Y: in, W: w - 2*in, H: h - 2*in}
		}
		// the two drops a pixel in from the line between the segments, 3px apart: melted with k 10 they are one, a
		// waist where they meet; a hovered one fills it out.
		sc := &glassScene{melt: 10 + 4*max(a.hover, b.hover), pal: pal, ring: ring}
		ra := shape(x0, aw-1, a)
		rb := shape(x1+1, arrowW-1, b)
		sc.add(ra, ra.H/2, a.focus)
		sc.add(rb, rb.H/2, b.focus)
		return sc
	})
}
