package progress

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestResponsiveAndControlled(t *testing.T) {
	for _, width := range []float32{320, 638} {
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(Controlled)
		}, width, 288)
		bar, ok := tt.AccessByRole(ui.RoleProgress, "")
		if !ok || bar.Bounds.W > 384 || bar.Bounds.X < 0 || bar.Bounds.X+bar.Bounds.W > width {
			t.Fatalf("width %v: progress bounds %+v", width, bar.Bounds)
		}
		slider, ok := tt.AccessByRole(ui.RoleSlider, "Progress")
		if !ok {
			t.Fatal("slider not found")
		}
		tt.ClickAt(ui.Point{X: slider.Bounds.X + slider.Bounds.W*0.8, Y: slider.Bounds.Y + slider.Bounds.H/2})
		bar, ok = tt.AccessByRole(ui.RoleProgress, "")
		if !ok || bar.Now <= 50 {
			t.Fatalf("progress=%v after slider click", bar.Now)
		}
	}
}

func TestAnimatedProgress(t *testing.T) {
	value := ui.NewSignal(10.0)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.TokensOf().Background)).Children(func() {
			animatedProgress(value, s.Px(200))
		})
	}, 320, 100)
	filledWidth := func() int {
		bar, ok := tt.AccessByRole(ui.RoleProgress, "")
		if !ok {
			t.Fatal("progress not found")
		}
		img := tt.Image()
		scale := float32(img.Bounds().Dx()) / 320
		y := int((bar.Bounds.Y + bar.Bounds.H/2) * scale)
		primary := theme.Light().Primary
		count := 0
		for x := int(bar.Bounds.X * scale); x < int((bar.Bounds.X+bar.Bounds.W)*scale); x++ {
			c := img.RGBAAt(x, y)
			if c.R == primary.R && c.G == primary.G && c.B == primary.B {
				count++
			}
		}
		return count
	}
	start := filledWidth()
	value.Set(90)
	tt.Advance(50 * time.Millisecond)
	middle := filledWidth()
	bar, _ := tt.AccessByRole(ui.RoleProgress, "")
	if bar.Now != 90 {
		t.Fatalf("accessible value = %v, want target 90", bar.Now)
	}
	tt.Advance(time.Second)
	end := filledWidth()
	if !(start < middle && middle < end) {
		t.Fatalf("fill widths should increase smoothly: %d, %d, %d", start, middle, end)
	}
	value.Set(20)
	tt.Advance(50 * time.Millisecond)
	down := filledWidth()
	value.Set(80)
	tt.Advance(time.Second)
	up := filledWidth()
	if down >= end || up <= down {
		t.Fatalf("fill did not reverse toward new target: %d, %d, %d", end, down, up)
	}
}

func TestDemoRemountResetsAndCancelsTimer(t *testing.T) {
	show := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(show, Demo)
		})
	}, 320, 160)
	assertValue := func(want float64) {
		t.Helper()
		bar, ok := tt.AccessByRole(ui.RoleProgress, "")
		if !ok || bar.Now != want {
			t.Fatalf("progress = %v (found %v), want %v", bar.Now, ok, want)
		}
	}
	assertValue(13)
	tt.Advance(200 * time.Millisecond)
	show.Set(false)
	tt.Advance(100 * time.Millisecond)
	show.Set(true)
	tt.Advance(220 * time.Millisecond)
	assertValue(13)
	tt.Advance(300 * time.Millisecond)
	assertValue(66)
	show.Set(false)
	tt.Advance(time.Millisecond)
	show.Set(true)
	tt.Advance(time.Millisecond)
	assertValue(13)
}

func TestRTLLanguageSwitch(t *testing.T) {
	for _, width := range []float32{320, 638} {
		rtlLanguage.Set("Arabic (العربية)")
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(RTL)
		}, width, 288)
		current := "Arabic (العربية)"
		for _, tc := range []struct {
			language, label, value string
			rtl                    bool
		}{
			{"Arabic (العربية)", "تقدم الرفع", "٥٦%", true},
			{"English", "Upload progress", "56%", false},
			{"Hebrew (עברית)", "התקדמות העלאה", "56%", true},
		} {
			if current != tc.language {
				if err := tt.Click(current); err != nil {
					t.Fatal(err)
				}
				if err := tt.Click(tc.language); err != nil {
					t.Fatal(err)
				}
			}
			current = tc.language
			value, valueOK := tt.Find(tc.value)
			bar, barOK := tt.AccessByRole(ui.RoleProgress, tc.label)
			if !valueOK || !barOK || (value.X < bar.Bounds.X+bar.Bounds.W/2) != tc.rtl || bar.Bounds.X < 0 || bar.Bounds.X+bar.Bounds.W > width || bar.Bounds.W > 384 {
				t.Fatalf("width %v language %s: value=%+v bar=%+v", width, tc.language, value, bar.Bounds)
			}
		}
	}
}
