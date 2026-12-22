package drawer

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("drawer/" + name)
	if !ok {
		t.Fatalf("missing drawer/%s", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(width), float32(height))
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatalf("%v (visible texts: %q)", err, tt.Texts())
	}
	tt.Advance(600 * time.Millisecond)
}

func TestDelivery(t *testing.T) {
	for _, w := range []int{340, 638} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			tt := preview(t, "demo", w, 580)
			click(t, tt, "Open Drawer")
			panel, ok := tt.AccessByRole(ui.RoleDialog, "Pick a delivery time")
			if !ok || (w == 340 && panel.Bounds.X > 10) || (w == 638 && panel.Bounds.X < 200) {
				t.Fatalf("wrong delivery drawer: %v", panel.Bounds)
			}
			click(t, tt, deliveryTimes[1].label)
			if radio, ok := tt.AccessByRole(ui.RoleRadio, deliveryTimes[1].label); !ok || !radio.Checked {
				t.Fatal("delivery option was not selected")
			}
			click(t, tt, "Confirm Delivery Time")
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Pick a delivery time"); ok ||
				!tt.HasText("Delivery time confirmed") || !tt.HasText(deliveryTimes[1].label) {
				t.Fatalf("delivery was not confirmed: %q", tt.Texts())
			}
		})
	}
}

func TestDeliveryScroll(t *testing.T) {
	tt := preview(t, "demo", 340, 420)
	click(t, tt, "Open Drawer")
	title, _ := tt.Find("Pick a delivery time")
	confirm, _ := tt.Find("Confirm Delivery Time")
	if title.H == 0 || confirm.H == 0 {
		t.Fatal("expected the header and footer to fit in the compact drawer")
	}
	last := deliveryTimes[len(deliveryTimes)-1]
	before, _ := tt.AccessByRole(ui.RoleRadio, last.label)
	tt.Scroll(ui.Point{X: 160, Y: (title.Y + confirm.Y) / 2}, 0, 320)
	tt.Advance(600 * time.Millisecond)
	after, ok := tt.AccessByRole(ui.RoleRadio, last.label)
	if !ok || after.Offscreen || before.Bounds == after.Bounds {
		t.Fatalf("the last delivery slot did not scroll into view: %v -> %v", before.Bounds, after.Bounds)
	}
	if afterTitle, _ := tt.Find("Pick a delivery time"); afterTitle != title {
		t.Fatal("header scrolled with the delivery slots")
	}
	if afterConfirm, _ := tt.Find("Confirm Delivery Time"); afterConfirm != confirm {
		t.Fatal("footer scrolled with the delivery slots")
	}
}

func TestNested(t *testing.T) {
	tt := preview(t, "nested", 638, 520)
	click(t, tt, "Open Drawer")
	for _, title := range nestedTitles[1:] {
		click(t, tt, "Open "+title)
		if _, ok := tt.AccessByRole(ui.RoleDialog, title); !ok {
			t.Fatalf("missing %q", title)
		}
	}
	for i := len(nestedTitles) - 1; i > 0; i-- {
		tt.Key(0, ui.KeyEscape)
		tt.Advance(600 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleDialog, nestedTitles[i]); ok {
			t.Fatalf("Escape did not dismiss %q", nestedTitles[i])
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, nestedTitles[i-1]); !ok {
			t.Fatalf("Escape also dismissed %q", nestedTitles[i-1])
		}
	}
}

func TestResponsiveProfile(t *testing.T) {
	for _, width := range []int{340, 638} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := preview(t, "dialog", width, 460)
			click(t, tt, "Edit Profile")
			dialog, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile")
			if !ok || (dialog.Bounds.Y+dialog.Bounds.H > 450) != (width == 340) {
				t.Fatalf("expected bottom drawer only on narrow preview, got %v", dialog.Bounds)
			}
			email, ok := tt.AccessByRole(ui.RoleTextField, "Email")
			if !ok || email.Value != "shadcn@example.com" {
				t.Fatalf("expected initial email, got %q", email.Value)
			}
			click(t, tt, "Save changes")
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); ok {
				t.Fatal("saving did not close the profile editor")
			}
		})
	}
}

func TestRegisteredExamples(t *testing.T) {
	for _, tc := range []struct {
		name, trigger, title string
		height               int
	}{
		{"sides", "Open Left Drawer", "Move Goal", 420},
		{"swipe-handle", "Open Drawer", "Drawer", 560},
		{"non-modal", "Non Modal", "Non Modal Drawer", 420},
		{"snap-points", "Open Snap Drawer", "Snap points", 660},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := preview(t, tc.name, 638, tc.height)
			click(t, tt, tc.trigger)
			if _, ok := tt.AccessByRole(ui.RoleDialog, tc.title); !ok {
				t.Fatalf("%q did not open", tc.title)
			}
			click(t, tt, "Close")
			if _, ok := tt.AccessByRole(ui.RoleDialog, tc.title); ok {
				t.Fatalf("%q did not close", tc.title)
			}
		})
	}
}
