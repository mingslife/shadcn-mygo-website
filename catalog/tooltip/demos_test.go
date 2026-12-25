package tooltip

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("tooltip/" + name)
	if !ok {
		t.Fatalf("tooltip/%s not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		if name == "rtl" {
			view()
		} else {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
		}
	}, float32(width), float32(360))
}

func hover(t *testing.T, tt *ui.Tester, name, content string) (ui.Rect, ui.Rect) {
	t.Helper()
	anchor, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("button %q not found", name)
	}
	tt.MoveTo(ui.Point{X: anchor.Bounds.X + anchor.Bounds.W/2, Y: anchor.Bounds.Y + anchor.Bounds.H/2})
	tt.Advance(time.Second)
	tip, ok := tt.Find(content)
	if !ok {
		t.Fatalf("tooltip %q missing for %q: %q", content, name, tt.Texts())
	}
	return anchor.Bounds, tip
}

func TestExamplesFit(t *testing.T) {
	for _, name := range []string{"demo", "sides", "keyboard", "disabled", "rtl"} {
		for _, width := range []int{240, 320, 638} {
			t.Run(fmt.Sprintf("%s/%d", name, width), func(t *testing.T) {
				tt := preview(t, name, width)
				for _, info := range tt.AccessAll() {
					if info.Role == ui.RoleButton && (info.Bounds.W <= 0 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width)+1) {
						t.Errorf("button outside preview: %+v", info)
					}
				}
			})
		}
	}
}

func TestDemoHoverAndFocus(t *testing.T) {
	tt := preview(t, "demo", 638)
	hover(t, tt, "Hover", "Add to library")
	tt = preview(t, "demo", 638)
	tt.Key(0, ui.KeyTab)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Add to library") {
		t.Fatal("keyboard focus did not show tooltip")
	}
}

func TestSides(t *testing.T) {
	tt := preview(t, "sides", 638)
	for _, label := range []string{"Left", "Top", "Bottom", "Right"} {
		anchor, tip := hover(t, tt, label, "Add to library")
		switch label {
		case "Left":
			if tip.X+tip.W > anchor.X {
				t.Fatalf("left tooltip is misplaced: anchor=%+v tip=%+v", anchor, tip)
			}
		case "Top":
			if tip.Y+tip.H > anchor.Y {
				t.Fatalf("top tooltip is misplaced: anchor=%+v tip=%+v", anchor, tip)
			}
		case "Bottom":
			if tip.Y < anchor.Y+anchor.H {
				t.Fatalf("bottom tooltip is misplaced: anchor=%+v tip=%+v", anchor, tip)
			}
		case "Right":
			if tip.X < anchor.X+anchor.W {
				t.Fatalf("right tooltip is misplaced: anchor=%+v tip=%+v", anchor, tip)
			}
		}
	}
}

func TestShortcutAndDisabledTooltip(t *testing.T) {
	tt := preview(t, "keyboard", 638)
	hover(t, tt, "Save Changes", "Save Changes")
	if !tt.HasText("S") {
		t.Fatal("shortcut key is missing")
	}
	tt = preview(t, "disabled", 638)
	button, ok := tt.AccessByRole(ui.RoleButton, "Disabled")
	if !ok || !button.Disabled {
		t.Fatalf("disabled button missing: %+v", button)
	}
	tt.MoveTo(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
	tt.Advance(time.Second)
	if !tt.HasText("This feature is currently unavailable") {
		t.Fatalf("disabled button tooltip missing: %q", tt.Texts())
	}
	tt = preview(t, "disabled", 638)
	tt.Key(0, ui.KeyTab)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("This feature is currently unavailable") {
		t.Fatal("keyboard focus did not reveal disabled button tooltip")
	}
}

func TestRTLLanguagesAndLogicalSides(t *testing.T) {
	tt := preview(t, "rtl", 638)
	anchor, tip := hover(t, tt, "بداية السطر", "إضافة إلى المكتبة")
	if tip.X < anchor.X+anchor.W {
		t.Fatalf("RTL inline-start should be right: %+v %+v", anchor, tip)
	}
	if err := tt.Click("Arabic (العربية)"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	anchor, tip = hover(t, tt, "Inline Start", "Add to library")
	if tip.X+tip.W > anchor.X {
		t.Fatalf("LTR inline-start should be left: %+v %+v", anchor, tip)
	}
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Hebrew (עברית)"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	hover(t, tt, "תחילת השורה", "הוסף לספרייה")
}
