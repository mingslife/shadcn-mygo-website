package contextmenu

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLSubMenus(t *testing.T) {
	t.Cleanup(func() { rtlOpen.Set(false); rtlNavigation.Set(false); rtlTools.Set(false) })
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { RTL() })
	}, float32(638), float32(420))
	find := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		return r
	}
	hover := func(label string) {
		t.Helper()
		r := find(label)
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Frame()
		tt.Advance(150 * time.Millisecond)
	}

	// Right to left the menu opens left of the pointer, so click where the
	// submenu has room on the left.
	tt.RightClickAt(ui.Point{X: 450, Y: 160})
	tt.Frame()
	for _, label := range []string{"التنقل", "المزيد من الأدوات", "إظهار الإشارات المرجعية", "إظهار عناوين URL الكاملة", "الأشخاص", "Pedro Duarte", "Colm Tuite"} {
		find(label)
	}
	if _, ok := tt.Find("رجوع"); ok {
		t.Fatal("navigation items should not be in the root menu")
	}
	hover("التنقل")
	for _, label := range []string{"رجوع", "تقدم", "إعادة تحميل", "⌘[", "⌘]", "R⌘"} {
		find(label)
	}
	if find("رجوع").X >= find("التنقل").X || find("R⌘").X >= find("إعادة تحميل").X {
		t.Fatalf("RTL submenu and shortcuts should be on the left: sub %+v root %+v shortcut %+v label %+v", find("رجوع"), find("التنقل"), find("R⌘"), find("إعادة تحميل"))
	}
	if err := tt.Click("تقدم"); err != nil {
		t.Fatal(err)
	}
	if !rtlOpen.Get() || !rtlNavigation.Get() {
		t.Fatal("disabled Forward closed the menu")
	}
	hover("المزيد من الأدوات")
	if _, ok := tt.Find("رجوع"); ok {
		t.Fatal("navigation stayed open when switching to tools")
	}
	for _, label := range []string{"حفظ الصفحة...", "إنشاء اختصار...", "تسمية النافذة...", "أدوات المطور", "حذف"} {
		find(label)
	}
	if err := tt.Click("أدوات المطور"); err != nil {
		t.Fatal(err)
	}
	if rtlOpen.Get() || rtlTools.Get() || rtlNavigation.Get() {
		t.Fatal("selecting a tool should close both menus")
	}
}
