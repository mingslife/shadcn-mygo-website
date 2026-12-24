package contextmenu

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func closeAllMenus() {
	for _, sig := range []*ui.Signal[bool]{
		demoOpen, demoTools, basicOpen, subOpen, subTools, shortOpen, groupsOpen, iconsOpen,
		checkOpen, radioOpen, destructOpen, sideTopOpen, sideRightOpen, sideBottomOpen, sideLeftOpen,
		rtlOpen, rtlNavigation, rtlTools,
	} {
		sig.Set(false)
	}
}

// fitHarness centers a demo the way the docs preview does, at the height the
// page gives it.
func fitHarness(demo func(), height float32) *ui.Tester {
	closeAllMenus()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20)).Children(demo)
	}, 638, height)
	tt.Frame()
	return tt
}

// openAtTrigger right-clicks the label and returns the open panel's bounds.
func openAtTrigger(t *testing.T, tt *ui.Tester, label string, height float32) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("trigger %q not found", label)
	}
	tt.RightClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	pop, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("menu did not open")
	}
	p := pop.Bounds
	if p.X < 0 || p.Y < 0 || p.X+p.W > 638 || p.Y+p.H > height {
		t.Fatalf("panel %+v outside the 638×%v preview", p, height)
	}
	return p
}

// The docs give each preview enough height that a right-click on the trigger
// opens its menu whole, as the official examples do.
func TestMenuHeightsFitPreview(t *testing.T) {
	for _, c := range []struct {
		name    string
		demo    func()
		height  float32
		trigger string
		menuH   float32
		items   []string
	}{
		{"demo", Demo, 580, "Right click here", 274, []string{"Back", "More Tools", "Show Bookmarks", "People", "Pedro Duarte", "Colm Tuite"}},
		{"shortcuts", Shortcuts, 360, "Right click here", 157, []string{"Back", "Forward", "Reload", "Save", "Save As..."}},
		{"groups", Groups, 700, "Right click here", 335, []string{"File", "New File", "Edit", "Undo", "Cut", "Delete"}},
		{"radio", Radio, 430, "Right click here", 205, []string{"People", "Pedro Duarte", "Theme", "Light", "System"}},
		{"rtl", RTL, 460, "انقر بزر الماوس الأيمن هنا", 218, []string{"التنقل", "المزيد من الأدوات", "الأشخاص", "Pedro Duarte", "Colm Tuite"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt := fitHarness(c.demo, c.height)
			p := openAtTrigger(t, tt, c.trigger, c.height)
			if p.H != c.menuH {
				t.Errorf("menu height %v, want %v as the official menu", p.H, c.menuH)
			}
			for _, l := range c.items {
				r, ok := tt.Find(l)
				if !ok {
					t.Errorf("missing %q", l)
					continue
				}
				if r.Y < p.Y-1 || r.Y+r.H > p.Y+p.H+1 {
					t.Errorf("%q at %+v outside panel %+v", l, r, p)
				}
			}
		})
	}
}

// The demo's More Tools submenu is w-44 (176) and opens beside its row
// (flipping to the left when the preview has no room on the right), inside
// the preview.
func TestDemoSubMenuFits(t *testing.T) {
	tt := fitHarness(Demo, 580)
	openAtTrigger(t, tt, "Right click here", 580)
	row, ok := tt.Find("More Tools")
	if !ok {
		t.Fatal("submenu row not found")
	}
	tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if _, ok := tt.Find("Save Page..."); !ok {
		t.Fatal("submenu did not open")
	}
	var sub ui.Rect
	found := false
	for _, a := range tt.AccessAll() {
		if a.Bounds.W == 176 {
			sub, found = a.Bounds, true
		}
	}
	if !found {
		t.Fatal("submenu panel (w-44, 176 wide) not found")
	}
	if sub.X < 8 || sub.X+sub.W > 630 || sub.Y < 8 || sub.Y+sub.H > 572 {
		t.Fatalf("submenu panel %+v outside the preview", sub)
	}
}
