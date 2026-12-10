package ryugo

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A Dialog or a Sheet lands: as its spring settles it is pressed a little
// flat and a light runs along its edge, without Options.Waves; then it
// holds still and asks for no more frames. With less motion it just shows.
func TestPanelLanding(t *testing.T) {
	for _, k := range []struct {
		name  string
		after time.Duration
		build func(c *ui.Context, open *bool)
	}{
		{"dialog", 200 * time.Millisecond, func(c *ui.Context, open *bool) {
			Dialog(c.Key("d"), open, DialogOptions{Title: "Rename"}, func() { ui.Text(c, "Body") })
		}},
		{"sheet", 400 * time.Millisecond, func(c *ui.Context, open *bool) {
			Sheet(c.Key("s"), open, DialogOptions{Title: "Details"}, func() { ui.Text(c, "Body") })
		}},
	} {
		for _, reduce := range []bool{false, true} {
			name := k.name
			if reduce {
				name += "/reduce"
			}
			t.Run(name, func(t *testing.T) {
				open := false
				tt := ui.NewTester(func(c *ui.Context) {
					Root(c, Options{Mode: Light})
					k.build(c, &open)
				}, 640, 480)
				tt.SetPreferences(ui.Preferences{ReduceMotion: reduce})
				tt.Advance(100 * time.Millisecond)
				open = true
				tt.Frame()
				tt.Advance(k.after + 150*time.Millisecond)
				mid := image.NewRGBA(tt.Image().Bounds())
				copy(mid.Pix, tt.Image().Pix)
				tt.Advance(2 * time.Second)
				if tt.FramePending() {
					t.Error("still asking for frames after it landed")
				}
				n := changed(mid, tt.Image(), mid.Bounds())
				switch {
				case !reduce && n == 0:
					t.Error("nothing moved or lit as it landed")
				case reduce && n != 0:
					t.Errorf("%d pixels changed after it showed, with less motion", n)
				}
			})
		}
	}
}
