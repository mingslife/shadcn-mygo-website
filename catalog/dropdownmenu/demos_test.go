package dropdownmenu

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("dropdown-menu/" + name)
	if !ok {
		t.Fatalf("unregistered example %q", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		layout := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		if name != "rtl" {
			layout.Style(s.Align(s.Center), s.Justify(s.Center)).Style(s.Padding(20))
		}
		layout.Children(func() { view() })
	}, float32(width), float32(height))
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Advance(150 * time.Millisecond)
}

func find(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	b, ok := tt.Find(text)
	if !ok || b.H == 0 || b.W == 0 {
		t.Fatalf("missing %q: %q", text, tt.Texts())
	}
	return b
}

func hover(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	b := find(t, tt, text)
	tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(150 * time.Millisecond)
}

func TestExamples(t *testing.T) {
	for _, tc := range []struct{ name, trigger, first, last string }{
		{"demo", "Open", "My Account", "Log out"},
		{"basic", "Open", "My Account", "API"},
		{"submenu", "Open", "Team", "New Team"},
		{"shortcuts", "Open", "⇧⌘P", "⇧⌘Q"},
		{"icons", "Open", "Profile", "Log out"},
		{"checkboxes", "Open", "Appearance", "Panel"},
		{"checkboxes-icons", "Notifications", "Notification Preferences", "Push notifications"},
		{"radio-group", "Open", "Panel Position", "Right"},
		{"radio-icons", "Payment Method", "Select Payment Method", "Bank Transfer"},
		{"destructive", "Actions", "Edit", "Delete"},
		{"avatar", "Open account menu", "Account", "Sign Out"},
		{"complex", "Complex Menu", "File", "Sign Out"},
		{"rtl", "افتح القائمة", "الحساب", "تسجيل الخروج"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			height := 288
			switch tc.name {
			case "demo":
				height = 420
			case "submenu", "shortcuts":
				height = 340
			case "complex":
				height = 500
			case "rtl":
				height = 580
			}
			tt := preview(t, tc.name, 638, height)
			if tc.name == "avatar" {
				b, ok := tt.AccessByRole(ui.RoleButton, tc.trigger)
				if !ok {
					t.Fatal("missing accessible avatar trigger")
				}
				p := b.Bounds
				tt.ClickAt(ui.Point{X: p.X + p.W/2, Y: p.Y + p.H/2})
				tt.Advance(150 * time.Millisecond)
				if menu, ok := tt.AccessByRole(ui.RoleMenu, ""); !ok || menu.Bounds.X+menu.Bounds.W > p.X+p.W+1 {
					t.Fatalf("avatar menu isn't end-aligned: %v, trigger %v", menu.Bounds, p)
				}
			} else {
				click(t, tt, tc.trigger)
			}
			first := find(t, tt, tc.first)
			if b, ok := tt.Find(tc.last); !ok || b.H == 0 || b.Y+b.H > float32(height) {
				if tc.name == "shortcuts" {
					t.Fatal("the last shortcut should be visible without scrolling")
				}
				tt.Scroll(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}, 0, 600)
				tt.Advance(500 * time.Millisecond)
			}
			last := find(t, tt, tc.last)
			if last.Y+last.H > float32(height) {
				t.Fatalf("bottom of menu is clipped: %v in %dpx", last, height)
			}
		})
	}
}

func TestChoiceState(t *testing.T) {
	tt := preview(t, "checkboxes", 638, 288)
	click(t, tt, "Open")
	check := func(role ui.AccessRole, name string, checked, disabled bool) {
		t.Helper()
		e, ok := tt.AccessByRole(role, name)
		if !ok || e.Checked != checked || e.Disabled != disabled {
			t.Fatalf("%q: checked %v, disabled %v (found %v)", name, e.Checked, e.Disabled, ok)
		}
	}
	check(ui.RoleMenuItemCheckBox, "Status Bar", true, false)
	click(t, tt, "Activity Bar")
	check(ui.RoleMenuItemCheckBox, "Activity Bar", false, true)
	click(t, tt, "Panel")
	check(ui.RoleMenuItemCheckBox, "Panel", true, false)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(150 * time.Millisecond)
	click(t, tt, "Open")
	check(ui.RoleMenuItemCheckBox, "Panel", true, false)

	tt = preview(t, "radio-icons", 638, 288)
	click(t, tt, "Payment Method")
	check(ui.RoleMenuItemRadio, "Credit Card", true, false)
	click(t, tt, "Bank Transfer")
	check(ui.RoleMenuItemRadio, "Credit Card", false, false)
	check(ui.RoleMenuItemRadio, "Bank Transfer", true, false)
}

func TestNestedSubmenus(t *testing.T) {
	for _, test := range []struct{ name, trigger, parent, child, action string }{
		{"submenu", "Open", "Invite users", "More options", "Webhook"},
		{"complex", "Complex Menu", "Open Recent", "More Projects", "Project Gamma"},
		{"rtl", "افتح القائمة", "دعوة المستخدمين", "المزيد", "خطاف ويب"},
	} {
		t.Run(test.name, func(t *testing.T) {
			tt := preview(t, test.name, 638, 580)
			click(t, tt, test.trigger)
			hover(t, tt, test.parent)
			hover(t, tt, test.child)
			hover(t, tt, test.action)
			tt.Advance(400 * time.Millisecond)
			find(t, tt, test.action)
			click(t, tt, test.action)
			if tt.HasText(test.parent) || tt.HasText(test.action) {
				t.Fatal("choosing a nested item did not close the whole menu")
			}
		})
	}
}

func TestRTL(t *testing.T) {
	tt := preview(t, "rtl", 638, 580)
	click(t, tt, "افتح القائمة")
	// The docs keep the shortcut text as written (⌘+T); RTL lays it out on the
	// leading (left) side of the row.
	if find(t, tt, "⌘+T").X >= find(t, tt, "فريق جديد").X {
		t.Fatal("RTL shortcut is not on the leading visual side")
	}
	account := find(t, tt, "الحساب")
	hover(t, tt, "الحساب")
	if find(t, tt, "الملف الشخصي").X >= account.X {
		t.Fatal("RTL submenu did not open to the left")
	}
	tt.ClickAt(ui.Point{X: 630, Y: 570})
	tt.Advance(150 * time.Millisecond)
	click(t, tt, languageChoices[1])
	click(t, tt, languageChoices[2])
	click(t, tt, "פתח תפריט")
	find(t, tt, "חשבון")
}
