package hovercard

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestExamples(t *testing.T) {
	for _, tc := range []struct {
		name, trigger, content string
	}{
		{"hover-card/demo", "Hover Here", "@nextjs"},
		{"hover-card/sides", "Top", "Hover Card"},
		{"hover-card/rtl", "أعلى", "سماعات لاسلكية"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, ok := registry.Get(tc.name)
			if !ok {
				t.Fatal("example not registered")
			}
			tt := ui.NewTester(func() {
				theme.Apply()
				if tc.name == "hover-card/rtl" {
					view()
				} else {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { view() })
				}
			}, float32(638), float32(352))
			trigger, ok := tt.Find(tc.trigger)
			if !ok {
				t.Fatalf("trigger %q not found", tc.trigger)
			}
			tt.MoveTo(ui.Point{X: trigger.X + trigger.W/2, Y: trigger.Y + trigger.H/2})
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText(tc.content) {
				t.Fatalf("hover content %q not found; got %q", tc.content, tt.Texts())
			}
		})
	}
}

func TestRTLLanguages(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, float32(638), float32(320))
	for _, label := range []string{"Arabic (العربية)", "English"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !tt.HasText("Inline Start") {
		t.Fatalf("English copy not shown: %q", tt.Texts())
	}
	for _, label := range []string{"English", "Hebrew (עברית)"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !tt.HasText("תחילת השורה") {
		t.Fatalf("Hebrew copy not shown: %q", tt.Texts())
	}
}
