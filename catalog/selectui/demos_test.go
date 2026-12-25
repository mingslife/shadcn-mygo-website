package selectui

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestAlignItemPreview(t *testing.T) {
	alignItem.Set(false)
	alignFruit.Set("banana")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { AlignItem() })
	}, float32(638), float32(380))
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Fruit")
	if !ok {
		t.Fatal("trigger not found")
	}
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Banana"); !ok {
		t.Fatal("selected option not found")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	_ = tt.Click("Align Item")
	if alignItem.Get() {
		t.Fatal("unsupported alignment switch must remain disabled")
	}
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	list, ok := tt.AccessByRole(ui.RoleList, "")
	if !ok {
		t.Fatal("option list not found")
	}
	if list.Bounds.Y < trigger.Bounds.Y+trigger.Bounds.H && list.Bounds.Y+list.Bounds.H > trigger.Bounds.Y {
		t.Fatalf("edge-aligned popup overlaps trigger: list=%+v trigger=%+v", list.Bounds, trigger.Bounds)
	}
	if err := tt.Click("Blueberry"); err != nil {
		t.Fatal(err)
	}
	if alignFruit.Get() != "blueberry" {
		t.Fatalf("selection failed: %q", alignFruit)
	}
}

func TestRTLLanguageSwitchPreservesSelection(t *testing.T) {
	rtlLanguage.Set(rtlLanguages[1])
	rtlFruit.Set("")
	t.Cleanup(func() {
		rtlLanguage.Set(rtlLanguages[1])
		rtlFruit.Set("")
	})
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(RTL)
	}, float32(638), float32(380))
	if _, ok := tt.Find("اختر فاكهة"); !ok {
		t.Fatal("Arabic placeholder not found")
	}
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if err := tt.Click("تفاح"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		language, selected, group, vegetable string
	}{
		{"English", "Apple", "Vegetables", "Carrot"},
		{"Hebrew (עברית)", "תפוח", "ירקות", "גזר"},
		{"Arabic (العربية)", "تفاح", "الخضروات", "جزر"},
	} {
		if err := tt.Click("Language"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		if err := tt.Click(tc.language); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		if rtlFruit.Get() != "apple" {
			t.Fatalf("%s: selected value changed to %q", tc.language, rtlFruit.Get())
		}
		if _, ok := tt.Find(tc.selected); !ok {
			t.Fatalf("%s: translated selection %q not found", tc.language, tc.selected)
		}
		if err := tt.Click("Fruit"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		for _, label := range []string{tc.group, tc.vegetable} {
			if _, ok := tt.Find(label); !ok {
				t.Fatalf("%s: popup label %q not found", tc.language, label)
			}
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(100 * time.Millisecond)
	}
}

func TestInvalidPreviewTextColors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tokens theme.Tokens
	}{{"light", theme.Light()}, {"dark", theme.Dark()}} {
		t.Run(tc.name, func(t *testing.T) {
			invalidFruit.Set("apple")
			t.Cleanup(func() { invalidFruit.Set("") })
			tt := ui.NewTester(func() {
				theme.Apply()
				theme.WithTokens(tc.tokens, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(tc.tokens.Background)).Children(func() { Invalid() })
				})
			}, float32(638), float32(380))
			img := tt.Image()
			for _, text := range []string{"Fruit", "Please select a fruit."} {
				b, ok := tt.Find(text)
				if !ok {
					t.Fatalf("%q not found", text)
				}
				if !containsColor(img, b, tc.tokens.Destructive) {
					t.Fatalf("%q does not use destructive text color: %+v", text, b)
				}
			}
			selected, ok := tt.Find("Apple")
			if !ok || !containsColor(img, selected, tc.tokens.Foreground) {
				t.Fatal("invalid selected value does not use foreground text color")
			}

			invalidFruit.Set("")
			tt = ui.NewTester(func() {
				theme.Apply()
				theme.WithTokens(tc.tokens, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(tc.tokens.Background)).Children(func() { Invalid() })
				})
			}, float32(638), float32(380))
			b, ok := tt.Find("Select a fruit")
			if !ok || !containsColor(tt.Image(), b, tc.tokens.MutedForeground) {
				t.Fatal("invalid placeholder does not use muted text color")
			}

			demoFruit.Set("apple")
			t.Cleanup(func() { demoFruit.Set("") })
			tt = ui.NewTester(func() {
				theme.Apply()
				theme.WithTokens(tc.tokens, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(tc.tokens.Background)).Children(func() { Demo() })
				})
			}, float32(638), float32(380))
			b, ok = tt.Find("Apple")
			if !ok || !containsColor(tt.Image(), b, tc.tokens.Foreground) {
				t.Fatal("normal selected value does not use foreground text color")
			}
		})
	}
}

func containsColor(img *image.RGBA, b ui.Rect, want s.Color) bool {
	diff := func(a, b uint8) int {
		d := int(a) - int(b)
		if d < 0 {
			return -d
		}
		return d
	}
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			p := img.RGBAAt(x, y)
			if diff(p.R, want.R) <= 15 && diff(p.G, want.G) <= 15 && diff(p.B, want.B) <= 15 {
				return true
			}
		}
	}
	return false
}
