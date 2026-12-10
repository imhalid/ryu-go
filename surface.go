package ryugo

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// The surface has two languages: raised (button, Select trigger) takes the
// light from above; inset (Input, Checkbox, Segmented track) is an opaque
// well. Components are painted with these two functions and don't write
// their own gradients. With Options.Glass the raised material is liquid
// glass instead (glass.go): raised draws it, and a component whose glass
// moves or melts draws it itself (glassPill, glassKnob, SplitButton). With
// Options.Gel it is gel (gel.go), which raised draws too.

// raisedState is the interaction state of a raised surface.
type raisedState struct {
	hovered, pressed, focus, disabled bool
	// In liquid glass (Options.Glass) only: the corners (a pill when zero),
	// a ring standing for the border's color (an open or invalid field),
	// and lifted, the pop shadow (raised takes the shadow it is given).
	radius float32
	ring   ui.Color
	lifted bool
	// In gel (Options.Gel) only: the corners left square, a bit each from
	// the top left, clockwise (a segment joined to the next), and an arrow
	// pointing an end.
	square uint8
	arrow  Arrow
}

// controlGradient is the background of a raised control (CSS --control):
// the darkest band is at 72% and the bottom edge lightens a little again
// (reflected light).
func (t *Tokens) controlGradient(top, bottom ui.Color) ui.LinearGradient {
	return InOklch(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: top, At: 0},
		{Color: bottom, At: 0.72},
		{Color: Mix(bottom, top, 0.45), At: 1},
	}})
}

// over puts a translucent a over an opaque b.
func over(a, b ui.Color) ui.Color {
	return Mix(b, ui.Color{R: a.R, G: a.G, B: a.B, A: 255}, float32(a.A)/255)
}

// brighten applies filter: brightness to every stop of a gradient.
func brighten(g ui.LinearGradient, f float32) ui.LinearGradient {
	if f == 1 {
		return g
	}
	stops := make([]ui.GradientStop, len(g.Stops))
	for i, s := range g.Stops {
		stops[i] = ui.GradientStop{Color: Brightness(s.Color, f), At: s.At}
	}
	g.Stops = stops
	return g
}

// raised paints e as a raised control: gradient background, 1px border, an
// inner highlight at the top and a contact shadow. Hover darkens it slightly
// in light and lightens it in dark (ControlHover), pressing moves it down 1px and darkens it; keyboard
// focus puts the ring in place of the shadow.
func (t *Tokens) raised(e ui.Element, g ui.LinearGradient, border ui.Color, shadow Shadow, s raisedState) {
	if t.gel {
		// gel in place of the raised material: neutral, as the control is
		t.gelFace(e, gelColors(t, ui.Color{}, false, false), s)
		return
	}
	if t.glass {
		// liquid glass in place of the raised material: clear, as the
		// neutral control is; a tinted control asks for its own (buttonFace)
		t.glassy(e, glassColors(t, ui.Color{}, false), s)
		return
	}
	f := float32(1)
	switch {
	case s.disabled:
	case s.pressed:
		f = 0.94
		e.Translate(0, 1)
	case s.hovered:
		f = t.ControlHover
	}
	e.LinearGradient(brighten(g, f)).Border(1, Brightness(border, f))
	if s.focus && !s.disabled {
		shadow = t.Shadows.FocusRing
	}
	shadow.Apply(e)
	if s.disabled {
		e.Opacity(0.4)
	}
	e.FocusRing(false).Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Colors: true, Ease: ui.EaseOut})
}

// well paints e as an inset field: opaque background, thin border; on focus
// it lightens to the surface color, the border takes the accent color and
// the outside a soft ring.
func (t *Tokens) well(e ui.Element, focus, invalid bool) {
	c := t.Colors
	bg, border := c.Well, c.WellBorder
	var shadow Shadow
	if focus {
		bg, border, shadow = c.Surface, c.ColorAccent500, t.Shadows.Ring
	}
	if invalid {
		border = c.Up
		shadow = Shadow{{Spread: 4, Color: Mix(c.Up, ui.Color{}, 0.82)}}
	}
	e.Background(bg).Border(1, border)
	shadow.Apply(e)
	e.Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Colors: true})
}
