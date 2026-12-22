package selectui

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestAlignItemPreview(t *testing.T) {
	alignItem, alignFruit = true, "banana"
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(20).Children(func() { AlignItem(c) })
	}, 638, 380)
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Fruit")
	if !ok {
		t.Fatal("trigger not found")
	}
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	option, ok := tt.AccessByRole(ui.RoleOption, "Banana")
	if !ok {
		t.Fatal("selected option not found")
	}
	delta := option.Bounds.Y + option.Bounds.H/2 - trigger.Bounds.Y - trigger.Bounds.H/2
	if delta < -1 || delta > 1 {
		t.Fatalf("selected item not aligned: option=%+v trigger=%+v delta=%v", option.Bounds, trigger.Bounds, delta)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(100 * time.Millisecond)
	if err := tt.Click("Align Item"); err != nil {
		t.Fatal(err)
	}
	if alignItem {
		t.Fatal("alignment switch did not turn off")
	}
	if err := tt.Click("Fruit"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	list, ok := tt.AccessByRole(ui.RoleListBox, "")
	if !ok {
		t.Fatal("option list not found")
	}
	if list.Bounds.Y < trigger.Bounds.Y+trigger.Bounds.H && list.Bounds.Y+list.Bounds.H > trigger.Bounds.Y {
		t.Fatalf("edge-aligned popup overlaps trigger: list=%+v trigger=%+v", list.Bounds, trigger.Bounds)
	}
	if err := tt.Click("Blueberry"); err != nil {
		t.Fatal(err)
	}
	if alignFruit != "blueberry" {
		t.Fatalf("selection failed: %q", alignFruit)
	}
}

func TestInvalidPreviewTextColors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tokens theme.Tokens
	}{{"light", theme.Light()}, {"dark", theme.Dark()}} {
		t.Run(tc.name, func(t *testing.T) {
			invalidFruit = "apple"
			t.Cleanup(func() { invalidFruit = "" })
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				theme.WithTokens(c, tc.tokens, func() {
					ui.Column(c).Fill().Center().Background(tc.tokens.Background).Children(func() { Invalid(c) })
				})
			}, 638, 380)
			img := tt.Image()
			for _, text := range []string{"Fruit", "Apple", "Please select a fruit."} {
				b, ok := tt.Find(text)
				if !ok {
					t.Fatalf("%q not found", text)
				}
				if !containsColor(img, b, tc.tokens.Destructive) {
					t.Fatalf("%q does not use destructive text color: %+v", text, b)
				}
			}

			invalidFruit = ""
			tt = ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				theme.WithTokens(c, tc.tokens, func() {
					ui.Column(c).Fill().Center().Background(tc.tokens.Background).Children(func() { Invalid(c) })
				})
			}, 638, 380)
			b, ok := tt.Find("Select a fruit")
			if !ok || !containsColor(tt.Image(), b, tc.tokens.MutedForeground) {
				t.Fatal("invalid placeholder does not use muted text color")
			}

			demoFruit = "apple"
			t.Cleanup(func() { demoFruit = "" })
			tt = ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				theme.WithTokens(c, tc.tokens, func() {
					ui.Column(c).Fill().Center().Background(tc.tokens.Background).Children(func() { Demo(c) })
				})
			}, 638, 380)
			b, ok = tt.Find("Apple")
			if !ok || !containsColor(tt.Image(), b, tc.tokens.Foreground) {
				t.Fatal("normal selected value does not use foreground text color")
			}
		})
	}
}

func containsColor(img *image.RGBA, b ui.Rect, want ui.Color) bool {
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
