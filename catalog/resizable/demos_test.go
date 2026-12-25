package resizable

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func tester(view func(), w, h int) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center), style.Padding(20)).Children(func() { view() })
	}, float32(w), float32(h))
}

func rtlTester(w, h int) *ui.Tester {
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { RTL() })
	}, float32(w), float32(h))
}

func splitters(tt *ui.Tester) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSplitter {
			out = append(out, a)
		}
	}
	return out
}

func TestExamples(t *testing.T) {
	for _, tc := range []struct {
		name   string
		labels []string
		count  int
		height int
	}{
		{"resizable/demo", []string{"One", "Two", "Three"}, 2, 320},
		{"resizable/vertical", []string{"Header", "Content"}, 1, 288},
		{"resizable/handle", []string{"Sidebar", "Content"}, 1, 288},
		{"resizable/rtl", []string{"واحد", "اثنان", "ثلاثة"}, 2, 360},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, ok := registry.Get(tc.name)
			if !ok {
				t.Fatal("demo is not registered")
			}
			tt := tester(view, 638, tc.height)
			if tc.name == "resizable/rtl" {
				tt = rtlTester(638, tc.height)
			}
			for _, label := range tc.labels {
				b, ok := tt.Find(label)
				if !ok {
					t.Fatalf("missing %q: %v", label, tt.Texts())
				}
				if b.X < 0 || b.Y < 0 || b.X+b.W > 638 || b.Y+b.H > float32(tc.height) {
					t.Fatalf("%q outside viewport: %v", label, b)
				}
			}
			if got := splitters(tt); len(got) != tc.count {
				t.Fatalf("got %d splitters, want %d", len(got), tc.count)
			}
			if tc.name == "resizable/vertical" {
				s := splitters(tt)[0].Bounds
				// The 200-DIP frame is centered at y=44 in this window.
				at := s.Y + s.H/2
				if at < 92 || at > 97 {
					t.Fatalf("vertical initial share is not 25%%: %v", s)
				}
			}
		})
	}
}

func TestHandleResizeAndSmallWindow(t *testing.T) {
	tt := tester(Handle, 638, 320)
	s := splitters(tt)[0].Bounds
	x, y := s.X+s.W/2, s.Y+s.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 40, Y: y})
	tt.Release(ui.Point{X: x + 40, Y: y})
	after := splitters(tt)[0].Bounds
	if after.X <= s.X+20 {
		t.Fatalf("drag did not move divider: %v -> %v", s, after)
	}
	tt.Key(0, ui.KeyRight)
	if splitters(tt)[0].Bounds.X <= after.X {
		t.Fatal("arrow key did not move the divider")
	}
	for _, width := range []int{240, 160, 720} {
		tt.Resize(float32(width), 320)
		one, ok1 := tt.Find("Sidebar")
		two, ok2 := tt.Find("Content")
		if !ok1 || !ok2 || one.X < 0 || two.X+two.W > float32(width) {
			t.Fatalf("window width %d content outside viewport: %v %v", width, one, two)
		}
	}
}

func TestNestedDividerResize(t *testing.T) {
	tt := tester(Demo, 638, 320)
	before := splitters(tt)
	if len(before) != 2 {
		t.Fatalf("got %d splitters, want 2", len(before))
	}
	s := before[1].Bounds
	x, y := s.X+s.W/2, s.Y+s.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y + 30})
	tt.Release(ui.Point{X: x, Y: y + 30})
	after := splitters(tt)
	if after[1].Bounds.Y <= s.Y+15 {
		t.Fatalf("nested divider did not move: %v -> %v", s, after[1].Bounds)
	}
	if after[0].Bounds.X != before[0].Bounds.X {
		t.Fatalf("nested drag moved outer divider: %v -> %v", before[0].Bounds, after[0].Bounds)
	}
}

func TestRTLLanguageAndDrag(t *testing.T) {
	tt := rtlTester(638, 360)
	one, _ := tt.Find("واحد")
	two, _ := tt.Find("اثنان")
	if one.X <= two.X {
		t.Fatalf("Arabic first pane should be on the right: %v %v", one, two)
	}
	s := splitters(tt)[0].Bounds
	x, y := s.X+s.W/2, s.Y+s.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x - 30, Y: y})
	tt.Release(ui.Point{X: x - 30, Y: y})
	if next := splitters(tt)[0].Bounds; next.X >= s.X-15 {
		t.Fatalf("RTL drag did not move left: %v -> %v", s, next)
	}
	resized := splitters(tt)[0].Now
	for _, label := range []string{"Arabic (العربية)", "English"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	englishOne, ok1 := tt.Find("One")
	englishTwo, ok2 := tt.Find("Two")
	if !ok1 || !ok2 || englishOne.X >= englishTwo.X {
		t.Fatalf("English did not switch to LTR: %v %v", englishOne, englishTwo)
	}
	if now := splitters(tt)[0].Now; now < resized-1 || now > resized+1 {
		t.Fatalf("language switch lost the pane size: %v -> %v", resized, now)
	}
	for _, label := range []string{"English", "Hebrew (עברית)"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	hebrewOne, ok1 := tt.Find("אחד")
	hebrewTwo, ok2 := tt.Find("שניים")
	if !ok1 || !ok2 || hebrewOne.X <= hebrewTwo.X {
		t.Fatalf("Hebrew did not switch to RTL: %v %v", hebrewOne, hebrewTwo)
	}
}
