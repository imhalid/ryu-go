package ryugo

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// LiquidPicker is a row of choices where only the chosen one shows its
// icon and label, in a capsule of glass; the others are small dots. The
// glass is a liquid: a dot the pointer comes onto is drawn toward it and a
// neck of glass reaches out to meet it (a smooth-min of the shapes' distance
// fields), and a new choice makes the glass flow there, its leading edge
// running ahead and its trailing edge following, stretched thin in between,
// melting over the dots it passes. The label going blurs away as its slot
// closes, the new one comes in out of focus and sharpens; near the glass's
// edge, what is under it bends (refraction, read from the backdrop), and a
// rim of light from the top left runs round it. Resting on a dot, a
// tooltip names it.
//
// It is a radio group (ui.SegmentedBase): the arrows move the choice, and
// every dot keeps its label for accessibility.
//
//	ryugo.LiquidPicker(c.Key("device"), &app.device, []ryugo.LiquidItem{
//		{Icon: watch, Label: "Watch"}, {Icon: phone, Label: "Mobile"},
//		{Icon: tablet, Label: "Tablet"}, {Icon: desktop, Label: "Desktop"},
//	}, ryugo.LiquidPickerOptions{Label: "Device"})
func LiquidPicker(c *ui.Context, selected *int, items []LiquidItem, o LiquidPickerOptions) ui.Element {
	t := sizedFrom(c, o.Size)
	cl := t.Colors
	n := min(len(items), liquidMax)
	items = items[:n]
	// the capsule's height, a dot's and the gap between them, all from the
	// control's height: the dot about half the capsule, as in a pager
	H := t.Metrics.ControlH - 4
	D := float32(int(H*0.46 + 0.5))
	G := float32(int(H*0.26 + 0.5))
	const P = 6 // room around the shapes for the shadow, the neck and the ring

	parts := ui.SegmentedBase(c, selected, n)
	tr := parts.Track.Padding(P).Gap(G).AlignItems(ui.Center).AlignSelf(ui.Start)
	if o.Label != "" {
		tr.Label(o.Label)
	}
	st := ui.Local(tr, "liquid", func() liquidState { return liquidState{} })
	pal := glassColors(t, cl.Accent, false)
	sel := *selected
	// the chosen content's width is measured from the last frame: until it
	// is, nothing moves, and the next frame is asked for
	ready := sel >= 0 && sel < n && st.full[sel] > 0
	if !ready {
		c.AnimationFrame()
	}

	// The slots: the chosen one opens to its content's width, the others
	// close to a dot, on the same spring, so a slot pushed along by one
	// closing before it moves one way only.
	var x [liquidMax]float32 // each slot's left, in the track
	var w, s, hv, pr [liquidMax]float32
	focus := false
	segs := make([]ui.Element, n)
	at := float32(P)
	tr.Children(func() {
		for i, it := range items {
			want := float32(0)
			if i == sel {
				want = 1
			}
			full := max(st.full[i], D)
			if !st.placed {
				// not measured yet: the slot shows as it will be
				s[i] = tr.Jump(liquidKey("s", i), want)
			} else {
				s[i] = tr.AnimateTo(liquidKey("s", i), want, springPill)
			}
			w[i] = D + (full-D)*max(s[i], 0)
			x[i] = at
			at += w[i] + G

			seg := parts.Segment(i).Label(it.Label).Width(w[i]).Height(H).Shrink(0).
				Clip().Center().Cursor(ui.CursorPointer).FocusRing(false)
			segs[i] = seg
			if seg.FocusVisible() {
				focus = true
			}
			if i != sel {
				// a dot hides its label: the tooltip names it (the segment's
				// Label reads it out already)
				Tooltip(c.Key(liquidKey("tip", i)), seg, it.Label)
			}
			hover := seg.Hovered() && i != sel
			hv[i] = tr.AnimateTo(liquidKey("hv", i), b2f(hover), *springPop)
			pr[i] = tr.AnimateTo(liquidKey("pr", i), b2f(seg.Pressed()), springSqueeze)

			// the label shows only once its slot is mostly open, and comes in
			// out of focus: blurred while it fades, sharp once it is there
			op := max(0, min((s[i]-0.55)/0.45, 1))
			seg.Children(func() {
				row := ui.Row(c).Gap(6).Padding(0, H*0.4).AlignItems(ui.Center).Shrink(0).
					TextColor(pal.text).Opacity(op)
				if op > 0 && op < 1 {
					row.Blur((1 - op) * 3)
				}
				row.Children(func() {
					if it.Icon != nil {
						ui.Icon(c, it.Icon)
					}
					ui.Text(c, it.Label).FontSize(t.Metrics.SegFs).FontWeight(600).NoWrap()
				})
				if b := row.LayoutBounds(); b.W > 0 && b.W != st.full[i] {
					// measured (or the label changed): build again with it
					st.full[i] = b.W
					c.AnimationFrame()
				}
			})
		}
	})
	if sel < 0 || sel >= n {
		return tr
	}

	// The glass is two shapes melted into one. The chosen slot is glass as
	// it opens, so its leading edge goes with the label and never leaves it
	// bare; and the glass that was there flows after it, both edges on the
	// slower springTrail, stretched thin between where it was and where it
	// goes, and gathers into the slot as it lands. At rest the two are one.
	sh := D + (H-D)*max(s[sel], 0)
	slot := [4]float32{x[sel], P + (H-sh)/2, w[sel], sh}
	tw := max(st.full[sel], D)
	L, R := x[sel], x[sel]+w[sel]
	if !ready || !st.placed {
		L, R = tr.Jump("L", L), tr.Jump("R", R)
		st.placed = ready
	} else {
		L, R = tr.AnimateTo("L", L, springTrail), tr.AnimateTo("R", R, springTrail)
	}
	stretch := max(0, min((max(R, slot[0]+slot[2])-min(L, slot[0]))/tw-1, 1))
	// a dot the pointer is on draws the glass toward it: the near edge
	// reaches out, the dot leans in and grows, and the neck between them
	// opens (its k grows)
	mid := slot[0] + slot[2]/2
	var dots [4 * liquidMax]float32
	for i := range n {
		cx := x[i] + w[i]/2
		toward := float32(1)
		reach := 5 * hv[i]
		if cx > mid {
			toward = -1
			R += reach
			slot[2] += reach
		} else {
			L -= reach
			slot[0] -= reach
			slot[2] += reach
		}
		r := D / 2 * (1 + 0.14*hv[i] - 0.16*pr[i])
		dots[4*i] = cx + toward*3*hv[i]
		dots[4*i+1] = P + H/2
		dots[4*i+2] = r
		dots[4*i+3] = 5 + 13*hv[i]
	}
	// held, the glass gives in by 2px a side and springs back
	sq := tr.AnimateTo("squeeze", b2f(segs[sel].Pressed()), springSqueeze)
	bh := H * (1 - 0.22*stretch)
	body := [4]float32{L + 2*sq, P + (H-bh)/2 + sq, R - L - 4*sq, bh - 2*sq}
	slot = [4]float32{slot[0] + 2*sq, slot[1] + sq, slot[2] - 4*sq, slot[3] - 2*sq}
	ring := tr.AnimateTo("focus", b2f(focus), *springPop)

	sc := &glassScene{melt: 12, pal: pal, ring: cl.ColorAccent500.Alpha(0.55)}
	sc.add(ui.Rect{X: body[0], Y: body[1], W: body[2], H: body[3]}, body[3]/2, ring)
	sc.add(ui.Rect{X: slot[0], Y: slot[1], W: slot[2], H: slot[3]}, slot[3]/2, ring)
	for i := range n {
		sc.dot(dots[4*i], dots[4*i+1], dots[4*i+2], dots[4*i+3])
	}
	drawGlass(tr, func(w, h float32) *glassScene { return sc })
	return tr
}

// LiquidItem is one choice of a LiquidPicker: its icon (nil for none) and
// its label, shown when it is chosen and read out always.
type LiquidItem struct {
	Icon  *ui.SVG
	Label string
}

// LiquidPickerOptions are a LiquidPicker's options.
type LiquidPickerOptions struct {
	// Label names the group for accessibility.
	Label string
	// Size is the control's size; zero takes the scope's.
	Size Size
}

// liquidMax is how many choices a LiquidPicker holds; the shader's arrays
// are this long.
const liquidMax = 8

// liquidState is a picker's own: each choice's content width, measured
// from the last frame, and whether the glass has been placed.
type liquidState struct {
	full   [liquidMax]float32
	placed bool
}

// springTrail is the trailing edge of something that flows: it follows
// the leading edge (springPill) a little behind, so the shape stretches as
// it goes and gathers as it lands.
var springTrail = ui.Animation{Spring: ui.SpringOptions{Duration: 460 * time.Millisecond, Bounce: 0.06}}

func liquidKey(k string, i int) string { return k + string(rune('0'+i)) }
