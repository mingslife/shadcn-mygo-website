package tabs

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
	view, ok := registry.Get("tabs/" + name)
	if !ok {
		t.Fatalf("tabs/%s not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		if name == "rtl" {
			view()
		} else {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
		}
	}, float32(width), float32(384))
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
}

func TestExamplesFit(t *testing.T) {
	for _, name := range []string{"demo", "line", "vertical", "disabled", "icons", "rtl"} {
		for _, width := range []int{320, 638} {
			t.Run(fmt.Sprintf("%s/%d", name, width), func(t *testing.T) {
				tt := preview(t, name, width)
				list, ok := tt.AccessByRole(ui.RoleTabList, "")
				if !ok || list.Bounds.W <= 0 || list.Bounds.X < 0 || list.Bounds.X+list.Bounds.W > float32(width)+1 {
					t.Fatalf("tab list outside preview: %+v", list)
				}
			})
		}
	}
}

func TestDemoPanels(t *testing.T) {
	tt := preview(t, "demo", 638)
	for _, tc := range []struct{ tab, text string }{
		{"Overview", "You have 12 active projects and 3 pending tasks."},
		{"Analytics", "Page views are up 25% compared to last month."},
		{"Reports", "You have 5 reports ready and available to export."},
		{"Settings", "Configure notifications, security, and themes."},
	} {
		click(t, tt, tc.tab)
		tab, ok := tt.AccessByRole(ui.RoleTab, tc.tab)
		if !ok || !tab.Selected || !tt.HasText(tc.text) {
			t.Fatalf("%s not selected or missing content: %+v, %q", tc.tab, tab, tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleTabPanel, tc.tab); !ok {
			t.Fatalf("tabpanel %s not found", tc.tab)
		}
	}
}

func TestDisabledAndVertical(t *testing.T) {
	tt := preview(t, "disabled", 638)
	disabled, ok := tt.AccessByRole(ui.RoleTab, "Disabled")
	if !ok || !disabled.Disabled {
		t.Fatalf("disabled tab unavailable: %+v", disabled)
	}
	tt.Press(ui.Point{X: disabled.Bounds.X + disabled.Bounds.W/2, Y: disabled.Bounds.Y + disabled.Bounds.H/2}, 0)
	tt.Release(ui.Point{X: disabled.Bounds.X + disabled.Bounds.W/2, Y: disabled.Bounds.Y + disabled.Bounds.H/2})
	home, _ := tt.AccessByRole(ui.RoleTab, "Home")
	if !home.Selected {
		t.Fatal("disabled tab was selected")
	}
	click(t, tt, "Home")
	tt.Key(0, ui.KeyRight)
	home, _ = tt.AccessByRole(ui.RoleTab, "Home")
	if !home.Selected {
		t.Fatal("keyboard selected a disabled tab")
	}
	tt = preview(t, "vertical", 638)
	account, _ := tt.AccessByRole(ui.RoleTab, "Account")
	password, _ := tt.AccessByRole(ui.RoleTab, "Password")
	if account.Bounds.Y >= password.Bounds.Y {
		t.Fatalf("vertical tabs are not stacked: %+v %+v", account, password)
	}
	click(t, tt, "Account")
	tt.Key(0, ui.KeyDown)
	password, _ = tt.AccessByRole(ui.RoleTab, "Password")
	if !password.Selected {
		t.Fatal("Down did not select Password")
	}
}

func TestLineAndIconsSelection(t *testing.T) {
	for _, tc := range []struct{ demo, tab string }{{"line", "Reports"}, {"icons", "Code"}} {
		t.Run(tc.demo, func(t *testing.T) {
			tt := preview(t, tc.demo, 638)
			click(t, tt, tc.tab)
			info, ok := tt.AccessByRole(ui.RoleTab, tc.tab)
			if !ok || !info.Selected {
				t.Fatalf("tab %s not selected: %+v", tc.tab, info)
			}
		})
	}
}

func TestRTLLanguagesAndSelection(t *testing.T) {
	tt := preview(t, "rtl", 638)
	click(t, tt, "التحليلات")
	if !tt.HasText("زادت مشاهدات الصفحة بنسبة ٢٥٪ مقارنة بالشهر الماضي.") {
		t.Fatalf("Arabic panel did not update: %q", tt.Texts())
	}
	click(t, tt, "Arabic (العربية)")
	click(t, tt, "English")
	if !tt.HasText("Page views are up 25% compared to last month.") {
		t.Fatalf("English selection missing: %q", tt.Texts())
	}
	click(t, tt, "English")
	click(t, tt, "Hebrew (עברית)")
	if !tt.HasText("צפיות בדף עלו ב-25% בהשוואה לחודש שעבר.") {
		t.Fatalf("Hebrew selection missing: %q", tt.Texts())
	}
}
