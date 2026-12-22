package inputgroup

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestExamplesRegisteredAndRender(t *testing.T) {
	for _, name := range []string{
		"demo", "inline-start", "inline-end", "block-start", "block-end",
		"icon", "text", "button", "kbd", "dropdown", "spinner", "textarea",
		"custom", "rtl",
	} {
		t.Run(name, func(t *testing.T) {
			view, ok := registry.Get("input-group/" + name)
			if !ok {
				t.Fatal("example not registered")
			}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Children(func() { view(c) })
			}, 700, 800)
			tt.Frame()
		})
	}
}

func TestCustomExampleAcceptsInput(t *testing.T) {
	customText = ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() { Custom(c) })
	}, 700, 400)
	tt.Key(0, ui.KeyTab)
	tt.Type("hello")
	tt.Frame()
	if customText != "hello" || !tt.HasText("Submit") {
		t.Fatalf("value=%q texts=%q", customText, tt.Texts())
	}
}

func TestFieldLabelFocusesGroupControl(t *testing.T) {
	startQuery = ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() { InlineStart(c) })
	}, 700, 400)
	if err := tt.Click("Input"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hello")
	tt.Frame()
	if startQuery != "hello" {
		t.Fatalf("clicking the label did not focus the field: %q", startQuery)
	}
}

func TestInlineExamplesCentered(t *testing.T) {
	for _, tc := range []struct {
		name        string
		view        func(*ui.Context)
		description string
	}{
		{"inline-start", InlineStart, "Icon positioned at the start."},
		{"inline-end", InlineEnd, "Icon positioned at the end."},
	} {
		for _, width := range []int{320, 638, 960} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Apply(c)
					ui.Column(c).Fill().Center().Padding(20).Children(func() { tc.view(c) })
				}, width, 200)
				want := (float32(width) - min(384, float32(width)-40)) / 2
				for _, text := range []string{"Input", tc.description} {
					bounds, ok := tt.Find(text)
					if !ok || math.Abs(float64(bounds.X-want)) > 1 {
						t.Fatalf("%q x=%v, want %v", text, bounds.X, want)
					}
				}
			})
		}
	}
}

func TestRTLLanguages(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		RTL(c)
	}, 638, 480)
	for _, step := range []struct {
		from, to, label string
	}{
		{"Arabic (العربية)", "English", "Textarea"},
		{"English", "Hebrew (עברית)", "אזור טקסט"},
		{"Hebrew (עברית)", "Arabic (العربية)", "منطقة النص"},
	} {
		for _, label := range []string{step.from, step.to} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		if !tt.HasText(step.label) {
			t.Fatalf("missing %q: %q", step.label, tt.Texts())
		}
	}
}
