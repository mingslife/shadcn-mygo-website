package navigationmenu

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestDemoPanels(t *testing.T) {
	gettingStarted.Set(false)
	componentMenu.Set(false)
	withIcon.Set(false)
	view, ok := registry.Get("navigation-menu/demo")
	if !ok {
		t.Fatal("demo not registered")
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { view() })
	}, float32(800), float32(384))
	for _, tc := range []struct {
		trigger string
		labels  []string
	}{
		{"Getting started", []string{"Introduction", "Installation", "Typography"}},
		{"Components", []string{"Alert Dialog", "Hover Card", "Progress", "Scroll-area", "Tabs", "Tooltip"}},
		{"With Icon", []string{"Backlog", "To Do", "Done"}},
	} {
		if err := tt.Click(tc.trigger); err != nil {
			t.Fatal(err)
		}
		for _, label := range tc.labels {
			if !tt.HasText(label) {
				t.Errorf("%s panel missing %q: %v", tc.trigger, label, tt.Texts())
			}
		}
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if withIcon.Get() {
		t.Error("choosing a panel link did not close the panel")
	}
}

func TestComponentDescriptionsFitColumns(t *testing.T) {
	gettingStarted.Set(false)
	componentMenu.Set(false)
	withIcon.Set(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { Demo() })
	}, float32(800), float32(384))
	if err := tt.Click("Components"); err != nil {
		t.Fatal(err)
	}
	for _, item := range componentLinks {
		r, ok := tt.Find(item.description)
		if !ok {
			t.Fatalf("description missing: %q", item.title)
		}
		if r.W > 246 || r.X < 0 || r.X+r.W > 800 {
			t.Errorf("%s description outside preview or column: %+v", item.title, r)
		}
	}
}

func TestRTL(t *testing.T) {
	view, ok := registry.Get("navigation-menu/rtl")
	if !ok {
		t.Fatal("RTL demo not registered")
	}
	tt := ui.NewTester(func() {
		theme.Apply()
		view()
	}, float32(800), float32(384))
	if err := tt.Click("البدء"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("مقدمة") {
		t.Fatal("Arabic menu did not open")
	}
	for _, label := range []string{"Arabic (العربية)", "English"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !tt.HasText("Getting started") {
		t.Fatal("English menu not shown")
	}
	for _, label := range []string{"English", "Hebrew (עברית)"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if !tt.HasText("התחלה") {
		t.Fatal("Hebrew menu not shown")
	}
}

func TestRTLComponentsFitPreview(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20)).Children(func() { RTL() })
	}, float32(800), float32(384))
	if err := tt.Click("المكونات"); err != nil {
		t.Fatal(err)
	}
	panel, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("menu panel not found")
	}
	left, leftOK := tt.Find(rtlLocales[0].components[2][0])
	right, rightOK := tt.Find(rtlLocales[0].components[3][0])
	if !leftOK || !rightOK || left.Y != right.Y {
		t.Errorf("links in the same row are not top-aligned: %+v, %+v", left, right)
	}
	for _, entry := range rtlLocales[0].components {
		for _, label := range entry {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %q", label)
			}
			if r.X < 0 || r.Y < 0 || r.X+r.W > 800 || r.Y+r.H > 384 {
				t.Errorf("%q outside preview: %+v", label, r)
			}
			// Rows past the panel's bottom are scrolled into view below.
			if r.X < panel.Bounds.X || r.Y < panel.Bounds.Y ||
				r.X+r.W > panel.Bounds.X+panel.Bounds.W {
				t.Errorf("%q outside panel: %+v vs %+v", label, r, panel.Bounds)
			}
		}
	}
	r := panel.Bounds
	tt.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 400)
	tt.Advance(300 * time.Millisecond)
	last := rtlLocales[0].components[5][1]
	desc, ok := tt.Find(last)
	if !ok || desc.H < 20 {
		t.Fatalf("last description is not fully visible after scrolling: %+v", desc)
	}
	if err := tt.Click(rtlLocales[0].components[5][0]); err != nil {
		t.Fatalf("last link is not reachable after scrolling: %v", err)
	}
}

func TestResponsiveMenu(t *testing.T) {
	for _, tc := range []struct {
		width      float32
		components bool
		panelWidth float32
	}{
		{375, false, 0},
		{767, false, 0},
		{768, true, 508},
		{1024, true, 608},
	} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			gettingStarted.Set(false)
			componentMenu.Set(false)
			withIcon.Set(false)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(Demo)
			}, tc.width, float32(500))
			_, found := tt.AccessByRole(ui.RoleButton, "Components")
			if found != tc.components {
				t.Fatalf("Components visible = %v, want %v", found, tc.components)
			}
			if !found {
				if err := tt.Click("Getting started"); err != nil {
					t.Fatal(err)
				}
				popup, ok := tt.AccessByRole(ui.RolePopup, "")
				if !ok || popup.Bounds.X < 0 || popup.Bounds.X+popup.Bounds.W > tc.width {
					t.Fatalf("small-screen popup exceeds canvas: %+v", popup.Bounds)
				}
				return
			}
			if err := tt.Click("Components"); err != nil {
				t.Fatal(err)
			}
			popup, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok || popup.Bounds.W != tc.panelWidth {
				t.Fatalf("popup width = %v, want %v", popup.Bounds.W, tc.panelWidth)
			}
		})
	}
}

func TestResponsiveMenuResizeAndRTL(t *testing.T) {
	gettingStarted.Set(false)
	componentMenu.Set(false)
	withIcon.Set(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		Demo()
	}, float32(767), float32(500))
	if _, ok := tt.AccessByRole(ui.RoleButton, "Components"); ok {
		t.Fatal("Components visible below medium breakpoint")
	}
	tt.Resize(768, 500)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Components"); !ok {
		t.Fatal("Components did not appear after resizing")
	}
	if err := tt.Click("Components"); err != nil {
		t.Fatal(err)
	}
	tt.Resize(767, 500)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Components"); ok {
		t.Fatal("Components remained visible after shrinking")
	}
	if componentMenu.Peek() {
		t.Fatal("hidden Components panel remained open")
	}

	rtl := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, float32(375), float32(500))
	if _, ok := rtl.AccessByRole(ui.RoleButton, "المكونات"); ok {
		t.Fatal("RTL Components visible below medium breakpoint")
	}
	if err := rtl.Click("البدء"); err != nil {
		t.Fatal(err)
	}
	if !rtl.HasText("مقدمة") {
		t.Fatal("RTL menu did not open on a narrow canvas")
	}
}

func TestMenuUsesHostViewportInsteadOfCanvas(t *testing.T) {
	saved := viewportWidth
	host := ui.NewSignal(float32(1200))
	viewportWidth = func() func() float32 { return host.Get }
	defer func() { viewportWidth = saved }()
	gettingStarted.Set(false)
	componentMenu.Set(false)
	withIcon.Set(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(Demo)
	}, float32(638), float32(500))
	if err := tt.Click("Components"); err != nil {
		t.Fatal(err)
	}
	popup, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok || popup.Bounds.X < 0 || popup.Bounds.X+popup.Bounds.W > 638 {
		t.Fatalf("desktop popup does not fit preview: %+v", popup.Bounds)
	}
	host.Set(767)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Components"); ok || componentMenu.Peek() {
		t.Fatal("Components remained visible or open below the host breakpoint")
	}
	host.Set(768)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Components"); !ok {
		t.Fatal("Components did not reappear at the host breakpoint")
	}
}

func TestPopupAlignsToTrigger(t *testing.T) {
	gettingStarted.Set(false)
	componentMenu.Set(false)
	withIcon.Set(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { Demo() })
	}, float32(1400), float32(600))
	for _, trigger := range []string{"Getting started", "Components", "With Icon"} {
		if err := tt.Click(trigger); err != nil {
			t.Fatal(err)
		}
		anchor, ok := tt.AccessByRole(ui.RoleButton, trigger)
		if !ok {
			t.Fatalf("%s trigger not found", trigger)
		}
		panel, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatal("panel not found")
		}
		if panel.Bounds.X != anchor.Bounds.X || panel.Bounds.Y < anchor.Bounds.Y+anchor.Bounds.H {
			t.Errorf("%s panel not aligned below trigger: trigger=%+v panel=%+v", trigger, anchor.Bounds, panel.Bounds)
		}
	}
}

func TestRTLPopupAlignsToTrigger(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, float32(1400), float32(800))
	for _, trigger := range []string{"البدء", "المكونات", "مع أيقونة"} {
		if err := tt.Click(trigger); err != nil {
			t.Fatal(err)
		}
		anchor, ok := tt.AccessByRole(ui.RoleButton, trigger)
		if !ok {
			t.Fatalf("%s trigger not found", trigger)
		}
		panel, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatal("panel not found")
		}
		if panel.Bounds.X+panel.Bounds.W != anchor.Bounds.X+anchor.Bounds.W ||
			panel.Bounds.Y < anchor.Bounds.Y+anchor.Bounds.H {
			t.Errorf("%s panel not aligned below trigger: trigger=%+v panel=%+v", trigger, anchor.Bounds, panel.Bounds)
		}
	}
}
