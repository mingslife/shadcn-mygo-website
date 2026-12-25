package inputgroup

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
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
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { view() })
			}, float32(700), float32(800))
			tt.Frame()
		})
	}
}

func TestCustomExampleAcceptsInput(t *testing.T) {
	customText.Set("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { Custom() })
	}, float32(700), float32(400))
	tt.Key(0, ui.KeyTab)
	tt.Type("hello")
	tt.Frame()
	if customText.Get() != "hello" || !tt.HasText("Submit") {
		t.Fatalf("value=%q texts=%q", customText, tt.Texts())
	}
}

func TestButtonCopyFieldIsReadOnly(t *testing.T) {
	btnQueryURL.Set("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { Button() })
	}, float32(700), float32(400))
	tt.Key(0, ui.KeyTab)
	tt.Type("changed")
	tt.Frame()
	if got := btnQueryURL.Get(); got != "" {
		t.Fatalf("read-only copy field changed: %q", got)
	}
}

func TestFieldLabelFocusesGroupControl(t *testing.T) {
	startQuery.Set("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { InlineStart() })
	}, float32(700), float32(400))
	if err := tt.Click("Input"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hello")
	tt.Frame()
	if startQuery.Get() != "hello" {
		t.Fatalf("clicking the label did not focus the field: %q", startQuery)
	}
}

func TestInlineExamplesCentered(t *testing.T) {
	for _, tc := range []struct {
		name        string
		view        func()
		description string
	}{
		{"inline-start", InlineStart, "Icon positioned at the start."},
		{"inline-end", InlineEnd, "Icon positioned at the end."},
	} {
		for _, width := range []int{320, 638, 960} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				tt := ui.NewTester(func() {
					theme.Apply()
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { tc.view() })
				}, float32(width), float32(200))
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
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, float32(638), float32(480))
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
