package hovercard

import (
	"testing"
	"time"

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
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				if tc.name == "hover-card/rtl" {
					view(c)
				} else {
					ui.Column(c).Fill().Center().Children(func() { view(c) })
				}
			}, 638, 352)
			trigger, ok := tt.Find(tc.trigger)
			if !ok {
				t.Fatalf("trigger %q not found", tc.trigger)
			}
			tt.Move(trigger.X+trigger.W/2, trigger.Y+trigger.H/2)
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText(tc.content) {
				t.Fatalf("hover content %q not found; got %q", tc.content, tt.Texts())
			}
		})
	}
}

func TestRTLLanguages(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		RTL(c)
	}, 638, 320)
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
