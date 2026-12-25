package slider

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLTrackHasWidthInPreview(t *testing.T) {
	for _, width := range []float32{638, 240} {
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(RTL)
		}, width, 288)
		slider, ok := tt.AccessByRole(ui.RoleSlider, "Value")
		if !ok || slider.Bounds.W < 100 || slider.Bounds.W > width-40 {
			t.Fatalf("width %v: RTL slider missing or incorrectly sized: %+v", width, slider.Bounds)
		}
	}
}
