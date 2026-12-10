package ryugo

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Variant is the fill of a colored button.
type Variant uint8

const (
	// Soft is a raised surface tinted with the color; the label is between the color and the text.
	Soft Variant = iota + 1
	// Solid is a colored gradient with a white label.
	Solid
)

// ButtonOptions are the options of Button; the zero value is a raised neutral button.
type ButtonOptions struct {
	// Color, if set, tints the button with that color (Colors.C1…C8, Accent, Up, Down).
	Color ui.Color
	// Variant, with Color: Soft (the default) or Solid.
	Variant Variant
	// Danger marks a destructive action: in the Up color, Solid by default. Ignored if Color is set.
	Danger bool
	// Icon is the icon in front of the label; with IconOnly, a square icon
	// button (control-h on a side), and the label is only the accessibility name.
	Icon     *ui.SVG
	IconOnly bool
	// Size, if not set, comes from the enclosing scope.
	Size Size
	// Loading shows a spinner and disables clicks; the button does not fade.
	Loading  bool
	Disabled bool
	// Block stretches the button across the row.
	Block bool
	// Glass makes this button a drop of liquid glass, as a scope with
	// Options.Glass makes all of them: clear, tinted with Color, or the
	// color's own when Solid. It swells under the pointer and gives when
	// held, and what is under its edge bends.
	//
	//	ryugo.Button(c.Key("share"), "Share", ryugo.ButtonOptions{Color: t.Colors.Accent, Glass: true})
	Glass bool
	// Gel makes this button a drop of gel, as a scope with Options.Gel
	// makes all of them: neutral, tinted with Color (Solid: deep in the
	// color, a light label), or a dark wine for Danger. Its corners are
	// about a quarter of its height, its label large in it.
	//
	//	ryugo.Button(c.Key("install"), "Install", ryugo.ButtonOptions{Color: t.Colors.Accent, Variant: ryugo.Solid, Gel: true})
	Gel bool
	// Arrow points one end of a gel button (Gel, or a scope's Options.Gel):
	// back, as a tag pointing left, or forward, pointing right. Other faces
	// stay pills.
	Arrow Arrow
}

// Button is a raised pill button: a single kind, as tall as the fields of
// the same size step (control-h), a drop of liquid glass (Glass, or a
// scope's Options.Glass), or a drop of gel (Gel, or a scope's Options.Gel),
// which can point an end (Arrow). Clicked reports that it was pressed.
//
//	if ryugo.Button(c.Key("export"), "Export", ryugo.ButtonOptions{Color: t.Colors.Accent, Variant: ryugo.Solid}).Clicked() {
//		...
//	}
func Button(c *ui.Context, label string, o ButtonOptions) ui.Element {
	t := sizedFrom(c, o.Size)
	switch {
	case o.Gel && !t.gel:
		t = scoped(c, Options{Size: o.Size, Gel: true})
	case o.Glass && !t.glass:
		t = scoped(c, Options{Size: o.Size, Glass: true})
	}
	m := t.Metrics

	e := ui.ButtonBase(c).Label(label).Center().Height(m.BtnH).Gap(m.BtnGap).Radius(t.Pill(m.BtnH)).Cursor(ui.CursorPointer)
	switch {
	case o.IconOnly:
		e.Width(m.BtnH)
	case t.gel:
		// gel holds its large label with room on either side; a point
		// takes a little more on its end, the label partly in it
		h := m.BtnH
		start, end := 0.75*h, 0.75*h
		switch o.Arrow {
		case ArrowBack:
			start += 0.18 * h
		case ArrowForward:
			end += 0.18 * h
		}
		e.Padding(0, end, 0, start)
	default:
		e.Padding(0, m.BtnPx)
	}
	if t.gel {
		e.Radius(t.gelRadius(m.BtnH))
	}
	if o.Block {
		e.FillWidth()
	}
	off := o.Disabled || o.Loading
	e.Disabled(o.Disabled)
	s := raisedState{hovered: e.Hovered() && !off, pressed: e.Pressed() && !off, focus: e.FocusVisible(), disabled: o.Disabled}
	if t.gel {
		s.radius, s.arrow = t.gelRadius(m.BtnH), o.Arrow
	}

	text, solid := t.buttonFace(e, o.Color, o.Variant, o.Danger, s)
	if o.Loading {
		e.Cursor(ui.CursorDefault)
	}
	// a Danger button closing a Dialog burns it away from where it was pressed
	if burnArm != nil && o.Danger && o.Color == (ui.Color{}) && e.Clicked() && !off {
		b := e.LayoutBounds()
		x, y := b.X+b.W/2, b.Y+b.H/2
		if px, py, ok := e.PointerPosition(); ok && e.Hovered() {
			x, y = b.X+px, b.Y+py
		}
		burnArm.arm(c, x, y)
	}
	if x, w, ok := ripple(c, e, s.pressed, e.Clicked() && !off); ok && t.sounds {
		k := tonePlain
		switch {
		case o.Danger && o.Color == (ui.Color{}):
			k = toneDanger
		case solid:
			k = toneSolid
		}
		pressSound(k, x, w)
	}

	fs := m.BtnFs
	if t.gel {
		fs = gelFontSize(m.BtnH)
		gelLabel(e, t.buttonGel(o.Color, o.Variant, o.Danger), m.BtnH)
	} else {
		e.TextColor(text).FontSize(fs).FontWeight(600).LetterSpacing(-0.01 * fs)
	}
	e.Children(func() {
		switch {
		case o.Loading:
			sp := Spinner(c, SpinnerOptions{Size: fs, Color: text})
			if t.gel {
				gelSpot(e, 1, sp)
			}
		case o.Icon != nil:
			ic := ui.Icon(c, o.Icon)
			if t.gel {
				gelSpot(e, 1, ic)
			}
		}
		if !o.IconOnly {
			l := ui.Text(c, label).NoWrap()
			if t.gel {
				gelSpot(e, 0, l)
			}
		}
	})
	return e
}

// sizedFrom gives the scope's tokens at the component's own size step (the
// component's Size overrides the inherited one). It builds no wrapper
// element: c's key (c.Key) stays with the component's own element.
// buttonFace paints e as a button of color tint and variant (Danger, with no tint: in the Up color, Solid by
// default), in state s, and gives the color of its label and whether it is solid.
func (t *Tokens) buttonFace(e ui.Element, tint ui.Color, variant Variant, danger bool, s raisedState) (text ui.Color, solid bool) {
	cl := t.Colors
	if t.gel {
		pal := t.buttonGel(tint, variant, danger)
		t.gelFace(e, pal, s)
		return pal.text, variant == Solid || tint == (ui.Color{}) && danger && variant != Soft
	}
	solid = variant == Solid
	if tint == (ui.Color{}) && danger {
		tint = cl.Up
		solid = variant != Soft
	}
	text = cl.Text
	if t.glass {
		pal := glassColors(t, tint, solid)
		t.glassy(e, pal, s)
		return pal.text, solid
	}
	switch {
	case tint == (ui.Color{}):
		t.raised(e, t.controlGradient(cl.ControlTop, cl.ControlBottom), cl.ControlBorder, t.Shadows.ControlShadow, s)
	case solid:
		// the fill's lightness is capped in OKLCH (top 0.52, bottom 0.46): hue
		// and chroma stay, and white text reads at ≥ 4.5:1
		top := capLightness(tint, 0.52)
		bottom := capLightness(lighten(tint, -0.06), 0.46)
		g := InOklch(ui.LinearGradient{Angle: 180, From: top, To: bottom})
		sh := t.Shadows.Sheen.With(ShadowLayer{Y: 1, Blur: 2, Color: Mix(tint, ui.Color{}, 0.55)})
		t.raised(e, g, Mix(bottom, oklch(0, 0, 0, 1), 0.2), sh, s)
		text = cl.OnAccent
	default:
		g := t.controlGradient(Mix(cl.ControlTop, tint, 0.1), Mix(cl.ControlBottom, tint, 0.2))
		t.raised(e, g, Mix(cl.ControlBorder, tint, 0.32), t.Shadows.ControlShadow, s)
		// half the color, half the text color: ≥ 4.5:1 in both themes
		text = Mix(cl.Text, tint, 0.5)
	}
	return text, solid
}

// buttonGel is the gel of a button of color tint and variant: Danger with
// no tint a dark wine, Solid unless Soft.
func (t *Tokens) buttonGel(tint ui.Color, variant Variant, danger bool) gelPalette {
	wine := false
	solid := variant == Solid
	if tint == (ui.Color{}) && danger {
		tint, wine, solid = t.Colors.Up, variant != Soft, variant != Soft
	}
	return gelColors(t, tint, solid, wine)
}

func sizedFrom(c *ui.Context, s Size) *Tokens {
	if s == SizeInherit {
		return From(c)
	}
	return scoped(c, Options{Size: s})
}

var iconCopy = Svg(16, 14, "M5.5 5.5v-2A1.5 1.5 0 0 1 7 2h5.5A1.5 1.5 0 0 1 14 3.5V9a1.5 1.5 0 0 1-1.5 1.5h-2M3.5 5.5H9A1.5 1.5 0 0 1 10.5 7v5.5A1.5 1.5 0 0 1 9 14H3.5A1.5 1.5 0 0 1 2 12.5V7a1.5 1.5 0 0 1 1.5-1.5z")

// CopyOptions are the options of CopyButton.
type CopyOptions struct {
	// Label is the button's accessible name: "Copy" by default.
	Label    string
	Size     Size
	Disabled bool
}

// copiedFor is how long CopyButton shows its check.
const copiedFor = 1500 * time.Millisecond

// CopyButton is a round raised button that copies text to the clipboard:
// its icon shrinks away as a check draws itself in its place, in the Down
// color, and 1.5 s later the check draws back and the icon returns.
//
//	ryugo.CopyButton(c.Key("copy"), app.link, ryugo.CopyOptions{Label: "Copy link"})
func CopyButton(c *ui.Context, text string, o CopyOptions) ui.Element {
	t := sizedFrom(c, o.Size)
	m := t.Metrics
	cl := t.Colors
	label := or(o.Label, "Copy")
	e := ui.ButtonBase(c).Center().Size(m.BtnH, m.BtnH).Radius(t.Pill(m.BtnH)).Cursor(ui.CursorPointer).Disabled(o.Disabled)
	t.raised(e, t.controlGradient(cl.ControlTop, cl.ControlBottom), cl.ControlBorder, t.Shadows.ControlShadow,
		raisedState{hovered: e.Hovered() && !o.Disabled, pressed: e.Pressed() && !o.Disabled, focus: e.FocusVisible(), disabled: o.Disabled})
	at := ui.Local(e, "copied", func() time.Time { return time.Time{} })
	if e.Clicked() && !o.Disabled {
		c.WriteClipboard(text)
		*at = c.Now()
		c.Announce("Copied")
	}
	copied := !at.IsZero() && c.Now().Sub(*at) < copiedFor
	if copied {
		label = "Copied"
		// a frame when it turns back (asked again each frame: an animation's
		// frame in between answers the last ask)
		c.After(copiedFor - c.Now().Sub(*at))
	}
	e.Label(label)
	icon := e.AnimateTo("icon", b2f(!copied), ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
	e.TextColor(cl.Text).Children(func() {
		ui.Box(c).Size(16, 16).Children(func() {
			if icon > 0.01 {
				ui.Box(c).Absolute().Left(0).Top(0).Size(16, 16).Center().Opacity(icon).Scale(0.6+0.4*icon, 0.6+0.4*icon).Children(func() {
					ui.Icon(c, iconCopy)
				})
			}
			ui.Box(c).Absolute().Left(0).Top(0).Children(func() {
				checkMark(c, 16, 2, copied, false, false, cl.Down)
			})
		})
	})
	return e
}
