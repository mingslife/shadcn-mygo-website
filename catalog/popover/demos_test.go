package popover

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("popover/" + name)
	if !ok {
		t.Fatalf("example %q not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		if name == "rtl" {
			view()
		} else {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { view() })
		}
	}, float32(1000), float32(800))
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		name, trigger, content string
	}{
		{"demo", "Open popover", "Dimensions"},
		{"basic", "Open Popover", "Dimensions"},
		{"form", "Open Popover", "Dimensions"},
		{"alignments", "Start", "Aligned to start"},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt := preview(t, test.name)
			click(t, tt, test.trigger)
			if !tt.HasText(test.content) {
				t.Fatalf("missing %q: %q", test.content, tt.Texts())
			}
		})
	}
}

func TestDemoFitsPreview(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20)).Children(func() { Demo() })
	}, float32(638), float32(560))
	click(t, tt, "Open popover")
	tt.Advance(150 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("missing popup")
	}
	for _, name := range []string{"Width", "Max. width", "Height", "Max. height"} {
		field, ok := tt.AccessByRole(ui.RoleTextField, name)
		if !ok {
			t.Fatalf("missing field %q", name)
		}
		r, p := field.Bounds, panel.Bounds
		if r.H < 32 || r.X < p.X || r.Y < p.Y || r.X+r.W > p.X+p.W || r.Y+r.H > p.Y+p.H {
			t.Errorf("%s overflows popup: field %+v, popup %+v", name, r, p)
		}
	}
}

func TestDemoScrollsInSmallPreview(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20)).Children(func() { Demo() })
	}, float32(638), float32(400))
	click(t, tt, "Open popover")
	tt.Advance(150 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("missing popup")
	}
	r := panel.Bounds
	tt.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 400)
	tt.Advance(150 * time.Millisecond)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Max. height")
	if !ok || field.Bounds.H < 32 {
		t.Fatalf("last field not visible after scrolling: %+v", field)
	}
	click(t, tt, "Max. height")
}

func TestDemoFocusRingIsNotClipped(t *testing.T) {
	for _, height := range []int{400, 560} {
		t.Run(fmt.Sprint(height), func(t *testing.T) { testDemoFocusRing(t, height) })
	}
}

func testDemoFocusRing(t *testing.T, height int) {
	t.Helper()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20)).Children(func() { Demo() })
	}, float32(638), float32(height))
	click(t, tt, "Open popover")
	tt.Advance(200 * time.Millisecond)
	panel, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("missing popup")
	}
	p := panel.Bounds
	tt.Scroll(ui.Point{X: p.X + p.W/2, Y: p.Y + p.H/2}, 0, 400)
	tt.Advance(200 * time.Millisecond)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Max. height")
	if !ok {
		t.Fatal("missing last input")
	}
	r := field.Bounds
	points := [][2]int{
		{int(r.X + r.W/2), int(r.Y - 2)},
		{int(r.X + r.W/2), int(r.Y + r.H + 1)},
		{int(r.X - 2), int(r.Y + r.H/2)},
		{int(r.X + r.W + 1), int(r.Y + r.H/2)},
	}
	before := tt.Image()
	colors := make([][4]uint8, len(points))
	for i, p := range points {
		c := before.RGBAAt(p[0], p[1])
		colors[i] = [4]uint8{c.R, c.G, c.B, c.A}
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(200 * time.Millisecond)
	after := tt.Image()
	for i, p := range points {
		c := after.RGBAAt(p[0], p[1])
		if [4]uint8{c.R, c.G, c.B, c.A} == colors[i] {
			t.Errorf("focus ring clipped at %v", p)
		}
	}
}

func TestFormDefaultsAndEditing(t *testing.T) {
	for _, test := range []struct {
		name, trigger string
		values        map[string]string
	}{
		{"demo", "Open popover", map[string]string{"Width": "100%", "Max. width": "300px", "Height": "25px", "Max. height": "none"}},
		{"form", "Open Popover", map[string]string{"Width": "100%", "Height": "25px"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt := preview(t, test.name)
			click(t, tt, test.trigger)
			for label, want := range test.values {
				field, ok := tt.AccessByRole(ui.RoleTextField, label)
				if !ok || field.Value != want {
					t.Errorf("field %s = %+v (found %v); want %q", label, field, ok, want)
				}
			}
			click(t, tt, "Width")
			tt.Key(0, ui.KeyEnd)
			tt.Type("x")
			tt.Key(0, ui.KeyEscape)
			click(t, tt, test.trigger)
			field, ok := tt.AccessByRole(ui.RoleTextField, "Width")
			if !ok || field.Value != "100%x" {
				t.Fatalf("edited value lost after reopen: %+v", field)
			}
		})
	}
}

func TestAlignmentExamples(t *testing.T) {
	tt := preview(t, "alignments")
	for _, test := range []struct {
		trigger, content string
		align            s.Alignment
	}{{"Start", "Aligned to start", s.Start}, {"Center", "Aligned to center", s.Center}, {"End", "Aligned to end", s.End}} {
		click(t, tt, test.trigger)
		if !tt.HasText(test.content) {
			t.Fatalf("missing %q", test.content)
		}
		tt.Advance(150 * time.Millisecond)
		button, ok := tt.AccessByRole(ui.RoleButton, test.trigger)
		if !ok {
			t.Fatal("missing trigger")
		}
		trigger := button.Bounds
		panel, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatal("missing popup")
		}
		x := panel.Bounds.X
		switch test.align {
		case s.Center:
			x += panel.Bounds.W/2 - trigger.W/2
		case s.End:
			x += panel.Bounds.W - trigger.W
		}
		if x < trigger.X-1 || x > trigger.X+1 {
			t.Errorf("%s alignment: trigger %+v popup %+v", test.trigger, trigger, panel.Bounds)
		}
		tt.Key(0, ui.KeyEscape)
	}
}

func TestRTLLanguagesAndLogicalSides(t *testing.T) {
	tt := preview(t, "rtl")
	for _, test := range []struct {
		language, start, end, title string
		startLeft                   bool
	}{
		{"Arabic (العربية)", "بداية السطر", "نهاية السطر", "الأبعاد", false},
		{"English", "Inline Start", "Inline End", "Dimensions", true},
		{"Hebrew (עברית)", "תחילת השורה", "סוף השורה", "מימדים", false},
	} {
		current := languages[1]
		if test.language == "Hebrew (עברית)" {
			current = "English"
		}
		if test.language != current {
			click(t, tt, current)
			click(t, tt, test.language)
		}
		for _, placement := range []struct {
			label string
			left  bool
		}{{test.start, test.startLeft}, {test.end, !test.startLeft}} {
			click(t, tt, placement.label)
			if !tt.HasText(test.title) {
				t.Fatalf("%s: missing title %q", test.language, test.title)
			}
			trigger, _ := tt.Find(placement.label)
			panel, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok {
				t.Fatal("missing popup")
			}
			if placement.left && panel.Bounds.X+panel.Bounds.W > trigger.X ||
				!placement.left && panel.Bounds.X < trigger.X+trigger.W {
				t.Errorf("%s %s: wrong logical placement: trigger %+v panel %+v", test.language, placement.label, trigger, panel.Bounds)
			}
			tt.Key(0, ui.KeyEscape)
		}
	}
}
