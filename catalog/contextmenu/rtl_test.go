package contextmenu

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLSubMenus(t *testing.T) {
	t.Cleanup(func() { rtlOpen, rtlNavigation, rtlTools = false, false, false })
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(20).Children(func() { RTL(c) })
	}, 638, 420)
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
		tt.Move(r.X+r.W/2, r.Y+r.H/2)
		tt.Frame()
		tt.Advance(150 * time.Millisecond)
	}

	tt.RightClickAt(300, 160)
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
		t.Fatal("RTL submenu and shortcuts should be on the left")
	}
	if err := tt.Click("تقدم"); err != nil {
		t.Fatal(err)
	}
	if !rtlOpen || !rtlNavigation {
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
	if rtlOpen || rtlTools || rtlNavigation {
		t.Fatal("selecting a tool should close both menus")
	}
}
