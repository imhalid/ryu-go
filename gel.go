package ryugo

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// Gel: a raised surface as a soft drop of colored gel, lit from above and
// from inside. A glossy light fills its top half and fades out softly by
// its middle, where the gel is at its deepest; the light that went in comes
// back up from the bottom as a glow along its lower edges, brightest at the
// bottom and reaching a little way up its sides; a fine outline, thicker
// and darker along the bottom, holds it; and under it the gel throws a soft
// glow of its own color (a neutral one, a soft shadow), mostly downward.
// Nothing in it is a hard band: every light is a smooth fall-off, so it
// reads as slightly blurred. Its label is large in it, and a colored gel's
// label sits a little into it, on a faint dark shadow.
//
// Every measure was taken from reference renders and is a share of the
// gel's height (its unit, at most gelUnit), so it looks the same at every
// size. It is drawn by one shader under the element's children, reading no
// backdrop: it costs about what a gradient does.

// Arrow points a gel button's end: a tag pointing back (left) or forward
// (right), for the steps of a flow. The point is about two fifths of the
// button's height deep, its tip and its joins rounded.
//
//	ryugo.Button(c.Key("next"), "Next", ryugo.ButtonOptions{Color: t.Colors.Accent, Variant: ryugo.Solid, Gel: true, Arrow: ryugo.ArrowForward})
type Arrow uint8

const (
	// ArrowNone keeps both ends rounded.
	ArrowNone Arrow = iota
	// ArrowBack points the start (left) end.
	ArrowBack
	// ArrowForward points the end (right) end.
	ArrowForward
)

// gelMargin is how far the shader draws around the element: the glow under
// it and the focus ring.
const gelMargin = 14

// gelUnit caps the unit the gel's measures are shares of: a tall surface (a
// tooltip, a card) keeps a button's lights along its edges rather than
// spreading them across.
const gelUnit = 48

// gelDraws is false in tests, as glassDraws: the tester draws shaders on
// the CPU, slowly. plain draws the face flat instead.
var gelDraws = !testing.Testing()

// gelPalette is a gel's colors, and how its lights and its glow fall.
type gelPalette struct {
	base ui.Color // the gel at its deepest, its middle
	top  ui.Color // the gloss at the top edge
	// gloss is how much of top there is a tenth, two tenths... five tenths
	// of the unit down (1 at the top edge, none from six tenths): a dark gel's
	// fades sooner, a neutral one's stays longer
	gloss [5]float32
	rim   float32 // white along the very top edge
	spot  float32 // how bright the light gathered under the label
	// the light thrown back up along the lower edges: a saturated glow of
	// the gel's own color reaching far in, falling straight, and over it a
	// pale light reaching less far, falling as (1 − d/reach)^1.5; the glow's
	// alpha is how much of it there is at the edge
	glow, bottom     ui.Color
	glowReach, reach float32 // shares of the unit
	// how far up from the bottom the lower lights reach along the sides: a
	// colored gel's stay low, a neutral one's climb to its middle
	side          float32
	line, lineB   ui.Color // the outline, its alpha how much, and along the bottom
	lineW, lineWB float32  // their widths, shares of the unit
	outer         ui.Color // the glow (or shadow) under it, its alpha the most it takes
	// the glow under it is the gel's shape moved down by outerY, drawn in by
	// outerIn from its sides, and fading over outerFall, shares of the unit
	outerY, outerIn, outerFall float32
	text, textShadow           ui.Color // the label, and its shadow (none when zero)
	weight                     int      // the label's weight
}

// gelColors is a gel of tint, clear (neutral) with none; solid, the tint's
// own deep color with a light label; wine, the dark red of a destructive
// action. The numbers were fitted to reference renders, within a few
// levels of 255.
func gelColors(t *Tokens, tint ui.Color, solid, wine bool) gelPalette {
	white, black := oklch(1, 0, 0, 1), oklch(0, 0, 0, 1)
	switch {
	case tint != (ui.Color{}) && (solid || wine):
		l, ch, h := toOklch(tint)
		// gel is deep and saturated: the tint at most this light, a quarter
		// more chroma (as much as sRGB holds), turned 6° on (Ryugo's blue to
		// the reference's violet blue); a destructive one is a dark wine,
		// turned toward crimson
		l, ch, h = min(l, 0.54), min(ch*1.25, 0.25), h+6
		if wine {
			l, ch, h = 0.34, min(ch, 0.1), h-19
		}
		base := fromOklch(l, ch, h, 1)
		// a dark gel's gloss fades sooner: between the wine's (0) and the blue's (1)
		k := float32(min(max((l-0.34)/0.2, 0), 1))
		var gloss [5]float32
		for i, v := range [5]float32{0.9, 0.63, 0.36, 0.13, 0.01} {
			gloss[i] = v + ([5]float32{0.885, 0.74, 0.55, 0.27, 0.09}[i]-v)*k
		}
		return gelPalette{
			base:  base,
			top:   mixSRGB(base, white, 0.4),
			gloss: gloss, spot: 0.25,
			glow: fromOklch(l+0.14, min(ch*1.6, 0.25), h+5, 0.85), glowReach: 0.4, side: 0.4,
			// the pale light is less saturated, its hue turned a little
			// away (toward cyan for a blue)
			bottom: fromOklch(min(l+0.28, 0.95), min(ch, 0.097), h-104*ch, 1), reach: 0.24,
			line: fromOklch(l-0.03, ch, h, 0.9), lineW: 0.022,
			lineB: base.Alpha(0.45), lineWB: 0.022,
			outer: fromOklch(l+0.1, min(ch+0.056, 0.25), h+5, 0.55),
			// the glow reaches to the sides too, a little less
			outerY: 0.043, outerIn: 0.02, outerFall: 0.083,
			text:       fromOklch(0.935, min(ch, 0.032), h, 1),
			textShadow: fromOklch(l-0.14, ch, h, 0.55),
			weight:     600,
		}
	case t.Dark:
		p := gelPalette{
			base: oklch(0.3, 0.005, 286, 1), top: oklch(0.47, 0.005, 286, 1), gloss: gelGlossNeutral, rim: 0.12, spot: 0.1,
			bottom: oklch(0.42, 0.005, 286, 1), reach: 0.28, side: 0.7,
			line: oklch(0, 0, 0, 0.6), lineW: 0.022, lineB: oklch(0, 0, 0, 0.8), lineWB: 0.04,
			outer: black.Alpha(0.45), outerY: 0.08, outerIn: 0.05, outerFall: 0.07,
			text: oklch(0.96, 0.003, 286, 1), weight: 400,
		}
		if tint != (ui.Color{}) {
			p.tinted(tint, 0.22)
			p.text = MixOklch(white, tint, 0.45)
		}
		return p
	default:
		p := gelPalette{
			base: oklch(0.856, 0.003, 286, 1), top: oklch(0.968, 0.003, 286, 1), gloss: gelGlossNeutral, rim: 0.5, spot: 0.25,
			bottom: oklch(0.907, 0.003, 286, 1), reach: 0.28, side: 0.7,
			line: oklch(0.72, 0.003, 286, 0.9), lineW: 0.022, lineB: oklch(0.735, 0.003, 286, 1), lineWB: 0.032,
			// a neutral gel's shadow falls almost straight down
			outer: black.Alpha(0.17), outerY: 0.09, outerIn: 0.05, outerFall: 0.06,
			text: oklch(0.29, 0.006, 271, 1), weight: 400,
		}
		if tint != (ui.Color{}) {
			p.tinted(tint, 0.14)
			// half the color, half the text: it reads on the tinted gel
			p.text = Mix(t.Colors.Text, tint, 0.5)
		}
		return p
	}
}

// gelGlossNeutral is a neutral gel's gloss: it stays bright longer.
var gelGlossNeutral = [5]float32{0.98, 0.88, 0.7, 0.43, 0.13}

// tinted takes a neutral gel toward tint by k (Soft).
func (p *gelPalette) tinted(tint ui.Color, k float32) {
	for _, c := range []*ui.Color{&p.base, &p.top, &p.bottom} {
		*c = MixOklch(*c, tint, k)
	}
	p.line = MixOklch(p.line, tint.Alpha(float32(p.line.A)/255), k*2)
}

// mixSRGB mixes a toward b by k in sRGB's encoded values, as a translucent
// layer over another does: the gel's gloss is a white layer, and keeps its
// color's hue as that does.
func mixSRGB(a, b ui.Color, k float32) ui.Color {
	m := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*k + 0.5) }
	return ui.Color{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: m(a.A, b.A)}
}

// gelRadius is the corner of a gel face h high: about a third of its
// height, at the scope's corners.
func (t *Tokens) gelRadius(h float32) float32 {
	return min(t.R(RadiusControl)*h/35, h/2)
}

// gelFontSize is the label of a gel face h high: gel holds a large label,
// over half its height.
func gelFontSize(h float32) float32 {
	return float32(math.Round(float64(0.56 * h)))
}

// gelFace paints e as a drop of gel in place of the raised material
// (Options.Gel): hovered, a little more light comes into it; held, it gives
// (it shrinks to 97% and springs back); its focus ring, or s.ring (an open
// or invalid field's), goes round its shape. Its corners are s.radius, a
// pill when zero, but those s.square names; s.arrow points an end.
func (t *Tokens) gelFace(e ui.Element, pal gelPalette, s raisedState) {
	on := !s.disabled
	hv := e.AnimateTo("gel-hover", b2f(s.hovered && on), *springPop)
	pr := e.AnimateTo("gel-press", b2f(s.pressed && on), springSqueeze)
	ring := t.Colors.ColorAccent500.Alpha(0.55)
	if s.ring != (ui.Color{}) {
		ring = s.ring
	}
	fo := e.AnimateTo("gel-focus", b2f(s.focus && on || s.ring != (ui.Color{})), *springPop)
	// MyGo's own face goes: the gel is the face (a clear background of
	// another color keeps the button's hover and press fills away)
	e.Background(glassBack).Border(0, ui.Color{}).FocusRing(false)
	if pr > 0.001 {
		k := 1 - 0.03*pr
		e.Scale(k, k)
	}
	if s.lifted {
		t.Shadows.ShadowPop.Apply(e)
	}
	if s.disabled {
		e.Opacity(0.4)
	}
	spots := gelSpots(e)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		radius := s.radius
		if radius <= 0 {
			radius = r.H / 2
		}
		if !gelDraws {
			p.Fill(r, pal.base, min(radius, r.H/2))
			return
		}
		const m = gelMargin
		var radii [4]float32
		for i := range radii {
			if s.square&(1<<i) == 0 {
				radii[i] = radius
			}
		}
		point := float32(0)
		switch s.arrow {
		case ArrowBack:
			point = -1
		case ArrowForward:
			point = 1
		}
		gelShader.Draw(p, ui.Rect{X: r.X - m, Y: r.Y - m, W: r.W + 2*m, H: r.H + 2*m}, shader.Options{Uniforms: map[string]any{
			"Box":       []float32{m, m, r.W, r.H},
			"Radii":     radii[:],
			"Point":     point,
			"Unit":      min(r.H, gelUnit),
			"Base":      pal.base,
			"Top":       pal.top,
			"Gloss":     pal.gloss[:],
			"Rim":       pal.rim,
			"Glow":      pal.glow,
			"Bottom":    pal.bottom,
			"Reach":     []float32{pal.glowReach, pal.reach, pal.side},
			"Line":      pal.line,
			"LineB":     pal.lineB,
			"LineW":     []float32{pal.lineW, pal.lineWB},
			"Outer":     pal.outer,
			"OuterAt":   []float32{pal.outerY, pal.outerIn, pal.outerFall},
			"Hover":     hv,
			"Ring":      ring,
			"Focus":     fo,
			"Disabled":  b2f(s.disabled),
			"PointSize": []float32{0.425, 0.07, 0.1},
			"Spots":     []float32{m + spots[0], m + spots[1], m + spots[2], m + spots[3]},
			"Spot":      pal.spot,
		}})
	})
}

// gelSpots is where the light under a gel face's label falls: from and to
// across e, for two of what it holds (a label, an icon), none where from
// and to are one. The face draws it; gelSpot sets it.
func gelSpots(e ui.Element) *[4]float32 {
	return ui.Local(e, "gel-spots", func() [4]float32 { return [4]float32{} })
}

// gelSpot puts spot i (0 or 1) of the gel face e under what it holds: the
// light that went into the gel gathers under its label (and its icons) as a
// soft bright patch along the bottom, as wide as they are. It reads the
// last frame's layout, as what holds still.
func gelSpot(e ui.Element, i int, under ui.Element) {
	eb, ub := e.LayoutBounds(), under.LayoutBounds()
	sp := gelSpots(e)
	sp[2*i], sp[2*i+1] = ub.X-eb.X, ub.X+ub.W-eb.X
}

// gelLabel sets e's label in a gel face h high: large, in the palette's
// weight and color; a colored gel's label sits a little into it, on a faint
// dark shadow just under it.
func gelLabel(e ui.Element, pal gelPalette, h float32) {
	fs := gelFontSize(h)
	e.TextColor(pal.text).FontSize(fs).FontWeight(pal.weight).LetterSpacing(-0.01 * fs)
	if pal.textShadow != (ui.Color{}) {
		u := min(h, gelUnit)
		e.TextShadow(0, max(0.5, 0.014*u), max(0.6, 0.028*u), pal.textShadow)
	}
}

var gelShader = shader.MustCompile(`package main

var Box vec4      // the face: x, y, w, h
var Radii vec4    // its corners: top left, top right, bottom right, bottom left
var Point float   // its arrow: -1 back (left), 1 forward (right), 0 none
var PointSize vec3 // the point's depth, its tip's radius and its joins', shares of the height
var Unit float    // the share its measures are of
var Base vec4
var Top vec4
var Gloss [5]float
var Rim float
var Glow vec4
var Bottom vec4
var Reach vec3 // how far the glow and the pale light reach in, and how far up the sides
var Line vec4
var LineB vec4
var LineW vec2
var Outer vec4
var OuterAt vec3 // the glow: down, in from the sides, its fall
var Hover float
var Ring vec4
var Focus float
var Disabled float
var Spots vec4 // the light under the label: from, to, and from, to under another
var Spot float  // how bright it is

// rbox is a box at b (x, y, w, h) with each corner's radius
func rbox(p vec2, b vec4, r vec4) float {
	q0 := p - (b.xy + b.zw*0.5)
	rr := r.x
	if q0.x > 0 {
		rr = r.y
		if q0.y > 0 {
			rr = r.z
		}
	} else if q0.y > 0 {
		rr = r.w
	}
	rr = min(rr, min(b.z, b.w)*0.5)
	q := abs(q0) - (b.zw*0.5 - vec2(rr))
	return length(max(q, vec2(0))) + min(max(q.x, q.y), 0) - rr
}

// smax joins a and b, rounding the corner where they meet by k
func smax(a, b, k float) float {
	h := clamp(0.5-0.5*(b-a)/k, 0, 1)
	return mix(b, a, h) + k*h*(1-h)
}

// shape is the face: a box, or a box drawn out to a point at one end
func shape(p vec2) float {
	if Point == 0 {
		return rbox(p, Box, Radii)
	}
	q := p
	r := Radii
	if Point < 0 {
		// point back: drawn as forward, mirrored
		q.x = 2*Box.x + Box.z - q.x
		r = vec4(r.y, r.x, r.w, r.z)
	}
	h := Box.w
	// the body reaches past the point, so its own far corners are cut away
	body := rbox(q, vec4(Box.x, Box.y, Box.z+h, h), r)
	// the point: a wedge from the far end, its tip rounded by tip (its apex
	// moved in so the rounded tip still reaches the end)
	depth := PointSize.x * h
	tip := PointSize.y * h
	e := normalize(vec2(depth, h*0.5))
	n := vec2(-e.y, e.x)
	ax := Box.x + Box.z - tip/e.y
	v := vec2(ax-q.x, abs(q.y-(Box.y+h*0.5)))
	t := max(dot(v, e), 0)
	wd := length(v-e*t) * sign(dot(v, n)) - tip
	return smax(body, wd, PointSize.z*h)
}

// gloss is how much of the top's light there is t down (in units): the
// palette's, a tenth apart, between 1 at the top and none from six tenths
func gloss(t float) float {
	if t < 0.1 {
		return mix(1.0, Gloss[0], t/0.1)
	}
	if t < 0.2 {
		return mix(Gloss[0], Gloss[1], (t-0.1)/0.1)
	}
	if t < 0.3 {
		return mix(Gloss[1], Gloss[2], (t-0.2)/0.1)
	}
	if t < 0.4 {
		return mix(Gloss[2], Gloss[3], (t-0.3)/0.1)
	}
	if t < 0.5 {
		return mix(Gloss[3], Gloss[4], (t-0.4)/0.1)
	}
	if t < 0.6 {
		return mix(Gloss[4], 0.0, (t-0.5)/0.1)
	}
	return 0
}

func Fragment(dst vec4, pos vec2) vec4 {
	px := pixelScale()
	d := shape(pos)
	a := clamp(0.5-d*px, 0, 1)
	dep := max(-d, 0)
	u := Unit
	yt := (pos.y - Box.y) / u
	yb := (Box.y + Box.w - pos.y) / u

	// the gloss from the top, a little more of it under the pointer, and a
	// fine rim of white along the very top
	gl := gloss(yt)
	c := mix(Base.rgb, Top.rgb, gl)
	c = mix(c, Top.rgb, 0.1*Hover*(1-gl))
	c = mix(c, vec3(1), Rim*exp(-dep/(0.03*u))*(1-smoothstep(0.1, 0.4, yt)))
	// the light thrown back up along the edges of the lower part: strong
	// at the bottom, reaching less far up the sides
	low := 1 - smoothstep(0.2*Reach.z/0.7, Reach.z, yb)
	reach := mix(0.6, 1.0, low) * (1 + 0.15*Hover)
	c = mix(c, Glow.rgb, Glow.a*max(1-dep/(Reach.x*u*reach), 0)*low)
	c = mix(c, Bottom.rgb, pow(max(1-dep/(Reach.y*u*reach), 0), 1.5)*low)
	// the light gathered under the label and the icons, a soft patch
	// along the bottom as wide as they are
	sp := 0.1 * u
	win := smoothstep(Spots.x-sp, Spots.x+sp, pos.x) * (1 - smoothstep(Spots.y-sp, Spots.y+sp, pos.x))
	win = max(win, smoothstep(Spots.z-sp, Spots.z+sp, pos.x)*(1-smoothstep(Spots.w-sp, Spots.w+sp, pos.x)))
	c = mix(c, vec3(1), Spot*win*max(1-dep/(0.3*u), 0)*low)
	// the outline, solid across its width and smoothed over a pixel:
	// thicker and darker along the bottom on a neutral gel
	tb := 1 - smoothstep(0.0, 0.5, yb)
	lw := mix(LineW.x, LineW.y, tb) * u
	lc := mix(Line, LineB, tb)
	ln := clamp((lw-dep)*px+0.5, 0, 1) * lc.a
	c = mix(c, lc.rgb, ln)
	out := vec4(c*a, a)

	// the glow under it: the shape moved down and drawn in, fading out
	so := shape(pos-vec2(0, OuterAt.x*u)) + OuterAt.y*u
	g := Outer.a * exp(-max(so, 0)/(OuterAt.z*u)) * (1 - 0.6*Disabled)
	// it falls downward: hardly any shows above the top edge
	g *= smoothstep(Box.y-0.05*u, Box.y+0.45*Box.w, pos.y) * (1 + 0.12*Hover)
	out += vec4(Outer.rgb*g, g) * (1 - a)

	// the focus ring, 3 DIPs out from its edge
	ring := (1 - smoothstep(0.75, 1.75, abs(d-3.0))) * Ring.a * Focus
	return vec4(Ring.rgb*ring, ring) + out*(1-ring)
}
`)
