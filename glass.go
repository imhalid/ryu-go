package ryugo

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// Liquid glass: shapes drawn as distance fields and joined by a smooth
// minimum, so two that near each other reach out and melt into one, with a
// neck between them that thins as they part. Rounded boxes of glass melt
// together with the scene's k; small grey dots melt into the glass each with
// its own k, the color blending from grey to glass across the neck. It is
// drawn in two passes: under the element's children the tint, top to
// bottom, a fine outline and a soft shadow; over them what is under the
// glass bends near its edge (read from the backdrop), and a rim of light
// from the top left, a fainter one across from it and a fresnel glow along
// the inside of the edge catch its curve. LiquidPicker and SplitButton's
// Glass use it.

// glassMax is how many glass shapes a scene holds, liquidMax how many dots:
// the shaders' arrays are this long.
const glassMax = 4

// glassMargin is how far the shaders draw around the element: an edge
// overshooting, reaching for a dot, its shadow and its ring aren't cut off.
const glassMargin = 16

// glassScene is what drawGlass draws, in DIPs from the element's corner.
type glassScene struct {
	shapes [glassMax]glassShape
	n      int
	melt   float32 // the k the glass shapes melt together with
	dots   [liquidMax]glassDot
	nd     int
	pal    glassPalette
	ring   ui.Color // the focus ring's color; each shape's ring is how much
	clear  float32  // how see-through the glass is, 0 to 1: a knob held
	fade   float32  // how far the whole scene has faded out, 0 to 1
}

// glassShape is a rounded box of glass, and how much of the focus ring goes
// round it, 0 to 1.
type glassShape struct {
	r      ui.Rect
	radius float32
	ring   float32
}

// glassDot is a grey dot: its center, its radius, and the k it melts into
// the glass with.
type glassDot struct{ x, y, r, k float32 }

// add adds a glass shape; past glassMax it is left out.
func (s *glassScene) add(r ui.Rect, radius, ring float32) {
	if s.n < glassMax {
		s.shapes[s.n] = glassShape{r, radius, ring}
		s.n++
	}
}

// dot adds a dot; past liquidMax it is left out.
func (s *glassScene) dot(x, y, r, k float32) {
	if s.nd < liquidMax {
		s.dots[s.nd] = glassDot{x, y, r, k}
		s.nd++
	}
}

// uniforms are the scene's, moved by glassMargin into the shaders' box.
func (s *glassScene) uniforms() map[string]any {
	const m = glassMargin
	var glass [4 * glassMax]float32
	var radius, rings [glassMax]float32
	top, bottom := float32(1e9), float32(-1e9)
	for i, sh := range s.shapes[:s.n] {
		glass[4*i], glass[4*i+1], glass[4*i+2], glass[4*i+3] = sh.r.X+m, sh.r.Y+m, sh.r.W, sh.r.H
		radius[i], rings[i] = sh.radius, sh.ring
		top, bottom = min(top, sh.r.Y+m), max(bottom, sh.r.Y+m+sh.r.H)
	}
	var dots [4 * liquidMax]float32
	for i, d := range s.dots[:s.nd] {
		dots[4*i], dots[4*i+1], dots[4*i+2], dots[4*i+3] = d.x+m, d.y+m, d.r, d.k
	}
	return map[string]any{
		"Glass":  glass[:],
		"Radius": radius[:],
		"Rings":  rings[:],
		"Melt":   s.melt,
		"Dots":   dots[:],
		"Span":   []float32{top, max(bottom-top, 1)},
		"Top":    s.pal.top,
		"Bottom": s.pal.bottom,
		"Edge":   s.pal.edge,
		"Dot":    s.pal.dot,
		"Shade":  s.pal.shade,
		"Ring":   s.ring,
		"Light":  s.pal.light,
		"Bend":   2.2 + 2.8*s.clear,
		"Clear":  s.clear,
		"Fade":   s.fade,
	}
}

// drawGlass draws the scene scene gives, from the element's size, under
// e's children and over them. A nil scene draws nothing.
func drawGlass(e ui.Element, scene func(w, h float32) *glassScene) {
	grow := func(r ui.Rect) ui.Rect {
		const m = glassMargin
		return ui.Rect{X: r.X - m, Y: r.Y - m, W: r.W + 2*m, H: r.H + 2*m}
	}
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		sc := scene(r.W, r.H)
		if sc == nil {
			return
		}
		if !glassDraws {
			sc.plain(p, r)
			return
		}
		glassBody.Draw(p, grow(r), shader.Options{Uniforms: sc.uniforms()})
	})
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !glassDraws {
			return
		}
		if sc := scene(r.W, r.H); sc != nil {
			glassLens.Draw(p, grow(r), shader.Options{Uniforms: sc.uniforms()})
		}
	})
}

// glassDraws is false in tests, as rippleDraws: the tester draws shaders on
// the CPU, slowly. plain draws the shapes instead.
var glassDraws = !testing.Testing()

// plain draws the scene's shapes flat, without the shaders, for tests.
func (s *glassScene) plain(p *ui.Painter, r ui.Rect) {
	if s.fade >= 1 {
		return
	}
	for _, d := range s.dots[:s.nd] {
		p.Fill(ui.Rect{X: r.X + d.x - d.r, Y: r.Y + d.y - d.r, W: 2 * d.r, H: 2 * d.r}, s.pal.dot, d.r)
	}
	for _, sh := range s.shapes[:s.n] {
		p.Fill(ui.Rect{X: r.X + sh.r.X, Y: r.Y + sh.r.Y, W: sh.r.W, H: sh.r.H}, s.pal.top, min(sh.radius, sh.r.W/2, sh.r.H/2))
	}
}

// glassBack is the background a glass element is given in place of its
// own: clear, but not the zero color, so MyGo's button hover and press
// fills stay away (they come only over the background built with).
var glassBack = oklch(1, 0, 0, 0)

// glassy paints e as a drop of liquid glass in place of the raised
// material (Options.Glass): it swells 1.2px a side under the pointer,
// gives 2px a side when held and springs back (in place of going down
// 1px), and its focus ring, or s.ring (an open or invalid field's), goes
// round it. Its corners are s.radius, a pill when zero; lifted, it takes
// the pop shadow too.
func (t *Tokens) glassy(e ui.Element, pal glassPalette, s raisedState) {
	on := !s.disabled
	hv := e.AnimateTo("glass-hover", b2f(s.hovered && on), *springPop)
	pr := e.AnimateTo("glass-press", b2f(s.pressed && on), springSqueeze)
	ring := t.Colors.ColorAccent500.Alpha(0.55)
	if s.ring != (ui.Color{}) {
		ring = s.ring
	}
	fo := e.AnimateTo("glass-focus", b2f(s.focus && on || s.ring != (ui.Color{})), *springPop)
	e.Background(glassBack).Border(0, ui.Color{}).FocusRing(false)
	if s.lifted {
		t.Shadows.ShadowPop.Apply(e)
	}
	if s.disabled {
		e.Opacity(0.4)
	}
	radius := s.radius
	sc := &glassScene{melt: 1, pal: pal, ring: ring}
	drawGlass(e, func(w, h float32) *glassScene {
		r := radius
		if r <= 0 {
			r = h / 2
		}
		in := min(2*pr-1.2*hv, min(w, h)/4)
		sc.n = 0
		sc.add(ui.Rect{X: in, Y: in, W: w - 2*in, H: h - 2*in}, max(r-in, 0), fo)
		return sc
	})
}

// glassPill draws a pill of glass that moves (Segmented's, Pagination's,
// a Dock stack's) on e, under its children, at r in e: the pill goes on
// the caller's spring, its leading edge with it, and the glass that was
// there flows after it on springTrail, stretched thin between where it
// was and where it goes, as LiquidPicker's; at rest the two are one. jump
// puts the trailing glass where the pill is (the first frame, the keys).
// It gives the glass's span, left to right, in e.
func (t *Tokens) glassPill(e ui.Element, r ui.Rect, radius float32, jump bool) (left, right float32) {
	L, R := r.X, r.X+r.W
	if jump {
		L, R = e.Jump("trail-l", L), e.Jump("trail-r", R)
	} else {
		L, R = e.AnimateTo("trail-l", L, springTrail), e.AnimateTo("trail-r", R, springTrail)
	}
	// the flowing glass spans from the trailing edge to the pill's leading
	// one, so the two stay one shape, thinner the longer it is
	L, R = min(L, r.X), max(R, r.X+r.W)
	stretch := clamp01((R-L)/max(r.W, 1) - 1)
	bh := r.H * (1 - 0.22*stretch)
	sc := &glassScene{melt: 10, pal: glassColors(t, ui.Color{}, false)}
	sc.add(ui.Rect{X: L, Y: r.Y + (r.H-bh)/2, W: R - L, H: bh}, min(radius, bh/2), 0)
	sc.add(r, radius, 0)
	drawGlass(e, func(w, h float32) *glassScene { return sc })
	return L, R
}

// glassKnob makes k a knob of glass (Switch's, Slider's): white as the
// knob it stands for, turning clear as it is held (clear 0 to 1), so what
// is under it shows through, bent at its edge; ring is its focus ring.
func (t *Tokens) glassKnob(k ui.Element, clear, ring float32) {
	pal := glassColors(t, ui.Color{}, false)
	pal.top, pal.bottom = t.Colors.Thumb, Mix(t.Colors.Thumb, oklch(0, 0, 0, 1), 0.06)
	k.Background(glassBack)
	sc := &glassScene{melt: 1, pal: pal, ring: t.Colors.ColorAccent500.Alpha(0.55), clear: clear}
	drawGlass(k, func(w, h float32) *glassScene {
		sc.n = 0
		sc.add(ui.Rect{W: w, H: h}, h/2, ring)
		return sc
	})
}

// glassPalette is the glass's colors, and how bright its light.
type glassPalette struct {
	top, bottom, edge, dot, shade ui.Color
	light                         float32
	text                          ui.Color // what reads on it
}

// glassColors is glass tinted with tint, or clear with none; solid, the
// tint's own color, with OnAccent text on it.
func glassColors(t *Tokens, tint ui.Color, solid bool) glassPalette {
	white, black := oklch(1, 0, 0, 1), oklch(0, 0, 0, 1)
	cl := t.Colors
	p := glassPalette{dot: oklch(0.885, 0.003, 286, 1), light: 0.9}
	if t.Dark {
		p.dot, p.light = oklch(0.32, 0.004, 286, 1), 0.7
	}
	switch {
	case tint == (ui.Color{}):
		p.text = cl.Text
		if t.Dark {
			p.top, p.bottom = oklch(0.37, 0.005, 286, 1), oklch(0.3, 0.005, 286, 1)
			p.edge, p.shade = oklch(1, 0, 0, 0.22), oklch(0, 0, 0, 0.5)
		} else {
			p.top, p.bottom = oklch(0.995, 0, 0, 1), oklch(0.955, 0.003, 286, 1)
			p.edge, p.shade = oklch(0.78, 0.005, 286, 0.75), oklch(0, 0, 0, 0.13)
		}
	case solid:
		p.text = cl.OnAccent
		p.top = capLightness(MixOklch(tint, white, 0.12), 0.6)
		p.bottom = capLightness(tint, 0.5)
		p.edge = MixOklch(tint, black, 0.25).Alpha(0.7)
		p.shade = MixOklch(black, tint, 0.5).Alpha(0.3)
		p.light = 0.75
	case t.Dark:
		p.text = MixOklch(white, tint, 0.3)
		p.top, p.bottom = MixOklch(black, tint, 0.5), MixOklch(black, tint, 0.38)
		p.edge, p.shade = MixOklch(white, tint, 0.55).Alpha(0.55), oklch(0, 0, 0, 0.5)
	default:
		p.text = MixOklch(tint, black, 0.22)
		p.top, p.bottom = MixOklch(white, tint, 0.17), MixOklch(white, tint, 0.27)
		p.edge, p.shade = MixOklch(white, tint, 0.5).Alpha(0.75), MixOklch(black, tint, 0.5).Alpha(0.16)
	}
	return p
}

// The field both passes share: the glass shapes melted with Melt, and the
// dots melted into them each with its own k, and how much of a point is
// glass (1) or dot (0), blended across a neck.
const glassField = `
var Glass [4]vec4  // rounded boxes of glass: x, y, w, h; w 0 for none
var Radius [4]float // each box's corner radius
var Melt float      // the k the boxes melt together with
var Dots [8]vec4    // x, y of a dot's center, its radius, its k; radius 0 for none

func rbox(p vec2, b vec4, r float) float {
	rr := min(r, min(b.z, b.w)*0.5)
	q := abs(p-(b.xy+b.zw*0.5)) - (b.zw*0.5 - vec2(rr))
	return length(max(q, vec2(0))) + min(max(q.x, q.y), 0) - rr
}

// smin joins a and b (distance, glassness) with a polynomial smooth
// minimum: a bridge of width k where they near each other
func smin(a, b vec2, k float) vec2 {
	kk := max(k, 0.0001)
	h := clamp(0.5+0.5*(b.x-a.x)/kk, 0, 1)
	return vec2(mix(b.x, a.x, h)-kk*h*(1-h), mix(b.y, a.y, h))
}

// glassAt is the glass shapes, melted
func glassAt(p vec2) float {
	d := 100000.0
	for i := 0; i < 4; i++ {
		if Glass[i].z > 0 {
			d = smin(vec2(d, 1), vec2(rbox(p, Glass[i], Radius[i]), 1), Melt).x
		}
	}
	return d
}

func field(p vec2) vec2 {
	f := vec2(glassAt(p), 1)
	for i := 0; i < 8; i++ {
		d := Dots[i]
		if d.z > 0 {
			f = smin(f, vec2(length(p-d.xy)-d.z, 0), d.w)
		}
	}
	return f
}
`

// glassBody draws under the children: the dots, the glass's tint from top
// to bottom with a fine outline, and its soft shadow.
var glassBody = shader.MustCompile(`package main

var Span vec2 // the glass's top and height
var Top vec4
var Bottom vec4
var Edge vec4
var Dot vec4
var Shade vec4
var Clear float
var Fade float
` + glassField + `
func Fragment(dst vec4, pos vec2) vec4 {
	f := field(pos)
	a := clamp(0.5-f.x*pixelScale(), 0, 1)
	t := clamp((pos.y-Span.x)/Span.y, 0, 1)
	glass := mix(Top.rgb, Bottom.rgb, t)
	// a fine outline just inside the edge, the glass's thickness seen side on
	line := 1 - smoothstep(0.0, 1.3, -f.x)
	glass = mix(glass, Edge.rgb, line*Edge.a)
	c := mix(Dot.rgb, glass, f.y)
	// clear glass lets what is under it through, all but its outline
	op := max(1-Clear*0.85*f.y, line*Edge.a)
	out := vec4(c*a*op, a*op)
	// the glass's shadow, a little below it, under the shapes only
	sd := glassAt(pos - vec2(0, 2.5))
	sh := Shade.a * (1 - smoothstep(-3.0, 7.0, sd)) * (1 - 0.5*Clear)
	return (out + vec4(Shade.rgb*sh, sh)*(1-a)) * (1 - Fade)
}
`)

// glassLens draws over the children: near the glass's edge what is under it
// bends inward (the backdrop read a little in from where it shows), and the
// light catches the curve. The focus ring goes round the shapes it is
// given to.
var glassLens = shader.MustCompile(`package main

var Light float
var Bend float
var Ring vec4
var Rings [4]float
var Fade float
` + glassField + `
func Fragment(dst vec4, pos vec2) vec4 {
	f := field(pos)
	a := clamp(0.5-f.x*pixelScale(), 0, 1)
	e := 0.6
	n := vec2(field(pos+vec2(e, 0)).x-f.x, field(pos+vec2(0, e)).x-f.x)
	n = n / max(length(n), 0.0001)
	bevel := 1 - smoothstep(0.0, 9.0, -f.x)
	g := f.y * a
	// the lens: the content near the edge is drawn from further in
	w := g * bevel
	c := backdropSample(pos-n*Bend*bevel*bevel) * w
	// the light
	l := normalize(vec2(-0.55, -0.85))
	lit := max(dot(n, l), 0)
	back := max(dot(n, -l), 0)
	rim := 1 - smoothstep(0.3, 1.7, -f.x)
	fres := bevel * bevel * bevel
	light := (rim*(0.12+0.7*lit+0.22*back) + fres*0.2*(0.35+0.65*lit)) * g * Light
	c = vec4(1)*light + c*(1-light)
	// the focus ring, 3 DIPs out from the shapes it goes round
	ring := 0.0
	for i := 0; i < 4; i++ {
		if Glass[i].z > 0 && Rings[i] > 0 {
			rd := abs(rbox(pos, Glass[i], Radius[i]) - 3.0)
			ring = max(ring, (1-smoothstep(0.75, 1.75, rd))*Rings[i])
		}
	}
	ring *= Ring.a
	return (c + vec4(Ring.rgb*ring, ring)*(1-c.a)) * (1 - Fade)
}
`)

// glassHeld is how clear a knob of glass is: it clears on a spring as it
// is pressed, and fills back in quicker, on a curve, as it is let go.
func glassHeld(e ui.Element, held bool) float32 {
	if held {
		return e.AnimateTo("glass-clear", 1, *springPop)
	}
	return e.AnimateTo("glass-clear", 0, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
}
