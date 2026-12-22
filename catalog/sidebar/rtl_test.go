package sidebar

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestRTLLanguagesAndLayout(t *testing.T) {
	view, ok := registry.Get("sidebar/rtl")
	if !ok {
		t.Fatal("sidebar/rtl is not registered")
	}
	// 638x560 is the documentation preview; 720x300 is the catalog's
	// default desktop window size.
	for _, size := range [][2]int{{638, 560}, {720, 300}, {320, 560}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				view()
			}, float32(size[0]), float32(size[1]))
			for i, index := range []int{1, 0, 2, 1} {
				if i > 0 {
					click(t, tt, rtlLanguages[[]int{1, 0, 2, 1}[i-1]])
					click(t, tt, rtlLanguages[index])
				}
				name, ok := tt.Find(rtlCopy[index].teamName)
				if !ok {
					t.Fatalf("missing team for %s: %q", rtlLanguages[index], tt.Texts())
				}
				trigger, ok := tt.AccessByRole(ui.RoleButton, "Toggle sidebar")
				if !ok {
					t.Fatal("missing sidebar trigger")
				}
				rtl := index != 0
				if (name.X > trigger.Bounds.X) != rtl {
					t.Fatalf("%s: sidebar %v and trigger %v are on the wrong sides", rtlLanguages[index], name, trigger.Bounds)
				}
				if !tt.HasText(rtlCopy[index].platform) || !tt.HasText(rtlCopy[index].history) {
					t.Fatalf("%s: translated navigation missing: %q", rtlLanguages[index], tt.Texts())
				}
				if footer, ok := tt.Find("shadcn"); !ok || footer.Y+footer.H > float32(size[1]) {
					t.Fatalf("%s: footer is not visible: %+v", rtlLanguages[index], footer)
				}
			}
		})
	}
}

func TestRTLInteractions(t *testing.T) {
	view, _ := registry.Get("sidebar/rtl")
	tt := ui.NewTester(func() {
		theme.Apply()
		view()
	}, float32(638), float32(560))
	click(t, tt, "ملعب")
	if tt.HasText("السجل") {
		t.Fatal("Playground did not close")
	}
	click(t, tt, "النماذج")
	if !tt.HasText("جينيسيس") {
		t.Fatal("Models did not open")
	}
	click(t, tt, "جينيسيس")
	click(t, tt, "Toggle sidebar")
	if tt.HasText("المشاريع") || tt.HasText("شركة أكمي") {
		t.Fatal("icon collapse did not hide sidebar text")
	}
	click(t, tt, "Toggle sidebar")
	if !tt.HasText("المشاريع") || !tt.HasText("جينيسيس") {
		t.Fatal("expansion did not preserve the open group")
	}
	action, ok := tt.AccessByRole(ui.RoleButton, "المزيد هندسة التصميم")
	if !ok {
		t.Fatal("missing project action")
	}
	b := action.Bounds
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(200 * time.Millisecond)
	menu, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok || menu.Bounds.X >= b.X {
		t.Fatalf("RTL project menu should open to the left: trigger %+v menu %+v", b, menu.Bounds)
	}
	click(t, tt, "مشاركة المشروع")
	click(t, tt, "shadcn")
	if !tt.HasText("الإشعارات") {
		t.Fatalf("account menu missing: %q", tt.Texts())
	}
	click(t, tt, "الإشعارات")
}

func TestCollapsedIconAlignment(t *testing.T) {
	for _, language := range []int{1, 0, 2} {
		t.Run(rtlLanguages[language], func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				RTL()
			}, float32(638), float32(560))
			if language != 1 {
				click(t, tt, rtlLanguages[1])
				click(t, tt, rtlLanguages[language])
			}
			click(t, tt, "Toggle sidebar")
			brand, ok := tt.AccessByRole(ui.RoleImage, "Brand")
			if !ok {
				t.Fatal("brand not found")
			}
			item, ok := tt.AccessByRole(ui.RoleButton, rtlCopy[language].playground)
			if !ok {
				t.Fatal("navigation item not found")
			}
			delta := brand.Bounds.X + brand.Bounds.W/2 - item.Bounds.X - item.Bounds.W/2
			if delta < -1 || delta > 1 {
				t.Fatalf("brand and navigation are not centered on the same axis: brand=%+v item=%+v delta=%v", brand.Bounds, item.Bounds, delta)
			}
			avatar, ok := tt.Find("CN")
			if !ok {
				t.Fatal("account avatar not found")
			}
			delta = avatar.X + avatar.W/2 - item.Bounds.X - item.Bounds.W/2
			if delta < -1 || delta > 1 {
				t.Fatalf("avatar and navigation are not centered on the same axis: avatar=%+v item=%+v delta=%v", avatar, item.Bounds, delta)
			}
		})
	}
}

func TestRTLSwitchWhileCollapsedAndLTRMenu(t *testing.T) {
	view, _ := registry.Get("sidebar/rtl")
	tt := ui.NewTester(func() {
		theme.Apply()
		view()
	}, float32(638), float32(560))
	click(t, tt, "Toggle sidebar")
	click(t, tt, rtlLanguages[1])
	click(t, tt, rtlLanguages[0])
	if tt.HasText("Platform") {
		t.Fatal("changing language expanded the collapsed sidebar")
	}
	click(t, tt, "Toggle sidebar")
	if !tt.HasText("Platform") || !tt.HasText("History") {
		t.Fatal("English navigation did not restore after expanding")
	}
	action, ok := tt.AccessByRole(ui.RoleButton, "More Design Engineering")
	if !ok {
		t.Fatal("missing LTR project action")
	}
	b := action.Bounds
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(200 * time.Millisecond)
	menu, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok || menu.Bounds.X < b.X+b.W-1 {
		t.Fatalf("LTR project menu should open to the right: trigger %+v menu %+v", b, menu.Bounds)
	}
	click(t, tt, "View Project")
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("Platform") {
		t.Fatal("keyboard shortcut did not collapse the sidebar")
	}
}

func TestRTLAccountMenuInShortWindow(t *testing.T) {
	view, _ := registry.Get("sidebar/rtl")
	tt := ui.NewTester(func() {
		theme.Apply()
		view()
	}, float32(720), float32(300))
	click(t, tt, "shadcn")
	logout, ok := tt.Find("تسجيل الخروج")
	if !ok || logout.Y < 0 || logout.Y+logout.H > 300 {
		t.Fatalf("logout is not visible in the short window: %+v", logout)
	}
	click(t, tt, "تسجيل الخروج")
}
