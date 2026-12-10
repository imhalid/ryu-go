package ryugo

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// With Options.Gel the controls still work as they do raised: buttons of
// every kind and both arrows click, a Select opens and chooses, and once
// settled nothing asks for frames.
func TestGelScope(t *testing.T) {
	var clicks []string
	v := "Label"
	tt := ui.NewTester(func(c *ui.Context) {
		Root(c, Options{Mode: Light, Gel: true})
		cl := From(c).Colors
		ui.Column(c).Padding(24).Gap(16).Children(func() {
			ui.Row(c).Gap(12).Children(func() {
				for _, b := range []struct {
					label string
					o     ButtonOptions
				}{
					{"Back", ButtonOptions{Arrow: ArrowBack}},
					{"Next", ButtonOptions{Color: cl.Accent, Variant: Solid, Arrow: ArrowForward}},
					{"Save", ButtonOptions{Color: cl.Accent, Variant: Solid}},
					{"Tint", ButtonOptions{Color: cl.Accent}},
					{"Delete", ButtonOptions{Danger: true}},
				} {
					if Button(c.Key(b.label), b.label, b.o).Clicked() {
						clicks = append(clicks, b.label)
					}
				}
			})
			Select(c.Key("kind"), &v, []Option[string]{{Value: "Label", Label: "Label"}, {Value: "Badge", Label: "Badge"}}, SelectOptions{Label: "Kind"})
		})
	}, 700, 300)
	tt.Advance(300 * time.Millisecond)
	for _, l := range []string{"Back", "Next", "Save", "Tint", "Delete"} {
		if err := tt.Click(l); err != nil {
			t.Fatal(err)
		}
		tt.Advance(50 * time.Millisecond)
	}
	if len(clicks) != 5 {
		t.Fatalf("clicked %v", clicks)
	}
	if err := tt.Click("Kind"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Badge"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if v != "Badge" {
		t.Fatalf("chose %q", v)
	}
	if tt.FramePending() {
		t.Error("the gel still asks for frames at rest")
	}
}

// A gel button's label is large in it, and its corners about a third of
// its height; a button pointing an end takes a little more room there.
func TestGelButtonShape(t *testing.T) {
	width := func(o ButtonOptions) float32 {
		tt := ui.NewTester(func(c *ui.Context) {
			Root(c, Options{Mode: Light})
			ui.Row(c).Padding(24).Children(func() { Button(c.Key("b"), "Same", o) })
		}, 400, 100)
		tt.Advance(300 * time.Millisecond)
		b, _ := tt.Find("Same")
		return b.W
	}
	tk := tokensOf(scopeKey{size: Md, corners: CornersMd, gel: true})
	if fs := gelFontSize(tk.Metrics.BtnH); fs < 0.5*tk.Metrics.BtnH {
		t.Errorf("the label is %v in a %v face", fs, tk.Metrics.BtnH)
	}
	if r := tk.gelRadius(tk.Metrics.BtnH); r < 0.3*tk.Metrics.BtnH || r > 0.4*tk.Metrics.BtnH {
		t.Errorf("the corners are %v in a %v face", r, tk.Metrics.BtnH)
	}
	plain, back, raised := width(ButtonOptions{Gel: true}), width(ButtonOptions{Gel: true, Arrow: ArrowBack}), width(ButtonOptions{})
	if d := back - plain; d < 0.17*tk.Metrics.BtnH || d > 0.19*tk.Metrics.BtnH {
		t.Errorf("the pointed button is %v wide, the plain one %v", back, plain)
	}
	if plain <= raised {
		t.Errorf("the gel button (%v) is no wider than the raised one (%v): its label isn't large", plain, raised)
	}
}

// A gel button under the pointer takes in a little more light, held it
// gives, and let go and left it settles back to exactly how it was. The
// shader is drawn here (on the CPU, a few frames).
func TestGelHoverPress(t *testing.T) {
	gelDraws = true
	defer func() { gelDraws = false }()
	tt := ui.NewTester(func(c *ui.Context) {
		Root(c, Options{Mode: Light, Gel: true})
		ui.Row(c).Padding(24).Children(func() {
			Button(c.Key("b"), "Apply", ButtonOptions{Color: From(c).Colors.Accent, Variant: Solid})
		})
	}, 240, 100)
	tt.Advance(300 * time.Millisecond)
	b, _ := tt.Find("Apply")
	box := image.Rect(int(b.X)-8, int(b.Y)-8, int(b.X+b.W)+8, int(b.Y+b.H)+12)
	tt.Move(230, 95)
	tt.Advance(time.Second)
	rest := image.NewRGBA(tt.Image().Bounds())
	copy(rest.Pix, tt.Image().Pix)

	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(400 * time.Millisecond)
	if changed(rest, tt.Image(), box) == 0 {
		t.Error("the gel did not light up under the pointer")
	}
	hover := image.NewRGBA(tt.Image().Bounds())
	copy(hover.Pix, tt.Image().Pix)
	tt.Press(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(120 * time.Millisecond)
	if changed(hover, tt.Image(), box) == 0 {
		t.Error("the gel did not give when held")
	}
	tt.Release(b.X+b.W/2, b.Y+b.H/2)
	tt.Move(230, 95)
	tt.Advance(time.Second)
	if n := changed(rest, tt.Image(), box); n != 0 {
		t.Errorf("%d pixels still differ after the pointer left", n)
	}
	if tt.FramePending() {
		t.Error("the gel still asks for frames at rest")
	}
}

// Gel takes Glass's place where both are set: the raised scope's surface
// is gel, not glass.
func TestGelOverGlass(t *testing.T) {
	tk := tokensOf(scopeKey{size: Md, corners: CornersMd, glass: true, gel: true})
	if !tk.gel || !tk.glass {
		t.Fatal("the scope lost one of its materials")
	}
	tt := ui.NewTester(func(c *ui.Context) {
		Root(c, Options{Mode: Light, Glass: true, Gel: true})
		ui.Row(c).Padding(24).Children(func() { Button(c.Key("b"), "Both", ButtonOptions{}) })
	}, 240, 100)
	tt.Advance(300 * time.Millisecond)
	b, _ := tt.Find("Both")
	// the plain face tests draw is the gel's base, not the glass's tint
	c := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y+3))
	want := gelColors(tk, ui.Color{}, false, false).base
	if d := int(c.R) - int(want.R); d < -3 || d > 3 {
		t.Errorf("the face is %v, gel's base %v", c, want)
	}
}
