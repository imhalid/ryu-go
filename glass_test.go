package ryugo

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// With Options.Glass the controls still work as they do raised: a button
// clicks, Segmented chooses and its glass flows there, a Switch turns, and
// a glass button swells under the pointer and settles back exactly.
func TestGlassScope(t *testing.T) {
	clicks, seg, on := 0, 0, false
	tt := ui.NewTester(func(c *ui.Context) {
		Root(c, Options{Mode: Light, Glass: true})
		ui.Column(c).Padding(24).Gap(16).Children(func() {
			if Button(c.Key("b"), "Apply", ButtonOptions{}).Clicked() {
				clicks++
			}
			Segmented(c.Key("s"), &seg, []string{"List", "Grid", "Board"}, SegmentedOptions{Label: "View"})
			Switch(c.Key("w"), &on, SwitchOptions{Label: "Sync"})
		})
	}, 400, 240)
	tt.Advance(300 * time.Millisecond)

	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Board"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Sync"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	if clicks != 1 || seg != 2 || !on {
		t.Fatalf("clicks %d, segment %d, switch %v", clicks, seg, on)
	}
	// the glass flows to Board, and once there is still
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Error("the glass still asks for frames at rest")
	}

	b, _ := tt.Find("Apply")
	tt.Move(390, 230)
	tt.Advance(time.Second)
	rest := image.NewRGBA(tt.Image().Bounds())
	copy(rest.Pix, tt.Image().Pix)
	box := image.Rect(int(b.X)-4, int(b.Y)-4, int(b.X+b.W)+4, int(b.Y+b.H)+4)
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(400 * time.Millisecond)
	if changed(rest, tt.Image(), box) == 0 {
		t.Error("the glass button did not swell under the pointer")
	}
	tt.Move(390, 230)
	tt.Advance(time.Second)
	if n := changed(rest, tt.Image(), box); n != 0 {
		t.Errorf("%d pixels still differ after the pointer left", n)
	}
}

// ButtonOptions.Glass makes one button glass in a raised scope: it looks
// unlike its raised twin, and clicks as it does.
func TestButtonGlass(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		Root(c, Options{Mode: Light})
		ui.Row(c).Padding(24).Gap(16).Children(func() {
			Button(c.Key("r"), "Raised", ButtonOptions{})
			if Button(c.Key("g"), "Glassy", ButtonOptions{Glass: true}).Clicked() {
				clicks++
			}
		})
	}, 400, 100)
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("Glassy"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	if clicks != 1 {
		t.Fatalf("clicks %d", clicks)
	}
	r, _ := tt.Find("Raised")
	g, _ := tt.Find("Glassy")
	img := tt.Image()
	// a point near the top left of each face, clear of the labels
	at := func(b ui.Rect) [4]uint8 {
		c := img.RGBAAt(int(b.X+b.H/2), int(b.Y+b.H-4))
		return [4]uint8{c.R, c.G, c.B, c.A}
	}
	if at(r) == at(g) {
		t.Error("the glass button is painted as the raised one")
	}
}
