package switchui

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func tester(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("switch/" + name)
	if !ok {
		t.Fatalf("switch/%s not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		container := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		if name != "rtl" {
			container.Style(s.Align(s.Center), s.Justify(s.Center)).Style(s.Padding(20))
		}
		container.Children(func() { view() })
	}, float32(width), float32(height))
}

func switchInfo(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSwitch, name)
	if !ok {
		t.Fatalf("switch %q missing", name)
	}
	return info
}

func clickText(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatalf("click %q: %v", text, err)
	}
	tt.Advance(200 * time.Millisecond)
}

func clickSwitch(tt *ui.Tester, info ui.AccessInfo) {
	b := info.Bounds
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Advance(200 * time.Millisecond)
}

// In these rows the switch precedes its label, so Find(name) resolves to the
// switch first. Click just inside the separate label to exercise the binding.
func clickTrailingLabel(tt *ui.Tester, info ui.AccessInfo) {
	b := info.Bounds
	tt.ClickAt(ui.Point{X: b.X + b.W + 10, Y: b.Y + b.H/2})
	tt.Advance(200 * time.Millisecond)
}

func TestExamplesFitAndAreCentered(t *testing.T) {
	for _, example := range []struct {
		name string
		text []string
	}{
		{"demo", []string{"Airplane Mode"}},
		{"small", []string{"Notifications"}},
		{"description", []string{shareLabel, shareDescription}},
		{"choice-card", []string{shareLabel, shareDescription, notifyLabel, notifyDescription}},
		{"disabled", []string{"Disabled"}},
		{"invalid", []string{"Accept terms and conditions", "You must accept the terms and conditions to continue."}},
		{"sizes", []string{"Small", "Default"}},
		{"rtl", []string{"المشاركة عبر الأجهزة", "يتم مشاركة التركيز عبر الأجهزة، ويتم إيقاف تشغيله عند مغادرة التطبيق."}},
	} {
		for _, width := range []int{240, 320, 638} {
			t.Run(fmt.Sprintf("%s/%d", example.name, width), func(t *testing.T) {
				height := 288
				if example.name == "choice-card" {
					height = 360
				} else if example.name == "rtl" {
					height = 320
				}
				tt := tester(t, example.name, width, height)
				for _, text := range example.text {
					r, ok := tt.Find(text)
					if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > float32(width)+1 || r.Y < 0 || r.Y+r.H > float32(height)+1 {
						t.Errorf("%q outside preview: %+v (texts %q)", text, r, tt.Texts())
					}
				}
				if example.name == "demo" || example.name == "disabled" {
					control := switchInfo(t, tt, example.text[0]).Bounds
					labelTester := ui.NewTester(func() {
						theme.Apply()
						ui.Row().Children(func() {
							ui.Text(example.text[0]).Style(s.FontSize(14), s.FontWeight(500))
						})
					}, float32(width), float32(100))
					label, _ := labelTester.Find(example.text[0])
					center := control.X + (control.W+8+label.W)/2
					if math.Abs(float64(center-float32(width)/2)) > 1 {
						t.Errorf("row center = %v, want %v: control=%+v label=%+v", center, float32(width)/2, control, label)
					}
				}
			})
		}
	}
}

func TestLabelsAndIndependentSizes(t *testing.T) {
	for _, tc := range []struct{ example, label string }{
		{"demo", "Airplane Mode"}, {"description", shareLabel},
		{"invalid", "Accept terms and conditions"}, {"small", "Notifications"},
	} {
		t.Run(tc.example, func(t *testing.T) {
			tt := tester(t, tc.example, 638, 300)
			if switchInfo(t, tt, tc.label).Checked {
				t.Fatal("should start unchecked")
			}
			if tc.example == "demo" || tc.example == "small" {
				clickTrailingLabel(tt, switchInfo(t, tt, tc.label))
			} else {
				clickText(t, tt, tc.label)
			}
			if !switchInfo(t, tt, tc.label).Checked {
				t.Fatal("label did not toggle switch")
			}
		})
	}
	tt := tester(t, "sizes", 638, 300)
	small, normal := switchInfo(t, tt, "Small"), switchInfo(t, tt, "Default")
	if small.Checked || normal.Checked || small.Bounds.W >= normal.Bounds.W {
		t.Fatalf("unexpected initial sizes: small=%+v default=%+v", small, normal)
	}
	clickTrailingLabel(tt, small)
	if !switchInfo(t, tt, "Small").Checked || switchInfo(t, tt, "Default").Checked {
		t.Fatal("size switches do not have independent state")
	}
	clickTrailingLabel(tt, normal)
	if !switchInfo(t, tt, "Small").Checked || !switchInfo(t, tt, "Default").Checked {
		t.Fatal("default switch did not toggle independently")
	}
}

func TestDescriptionAndInvalidSemantics(t *testing.T) {
	for _, tc := range []struct {
		example, label, description string
		invalid                     bool
	}{
		{"description", shareLabel, shareDescription, false},
		{"invalid", "Accept terms and conditions", "You must accept the terms and conditions to continue.", true},
	} {
		tt := tester(t, tc.example, 638, 300)
		info := switchInfo(t, tt, tc.label)
		if info.Invalid != tc.invalid || !slices.Contains(info.DescribedBy, tc.description) {
			t.Fatalf("%s semantics: %+v", tc.example, info)
		}
	}
}

func TestDisabledCannotToggle(t *testing.T) {
	tt := tester(t, "disabled", 638, 300)
	info := switchInfo(t, tt, "Disabled")
	if !info.Disabled || info.Checked {
		t.Fatalf("unexpected state: %+v", info)
	}
	clickTrailingLabel(tt, info)
	clickSwitch(tt, info)
	if switchInfo(t, tt, "Disabled").Checked {
		t.Fatal("disabled switch toggled")
	}
}

func TestChoiceCardActivation(t *testing.T) {
	tt := tester(t, "choice-card", 638, 300)
	share, notify := switchInfo(t, tt, shareLabel), switchInfo(t, tt, notifyLabel)
	if share.Checked || !notify.Checked || !slices.Contains(share.DescribedBy, shareDescription) {
		t.Fatalf("unexpected initial cards: %+v %+v", share, notify)
	}
	clickText(t, tt, shareDescription)
	if !switchInfo(t, tt, shareLabel).Checked || !switchInfo(t, tt, notifyLabel).Checked {
		t.Fatal("clicking card description did not toggle only its switch")
	}
	clickSwitch(tt, switchInfo(t, tt, shareLabel))
	if switchInfo(t, tt, shareLabel).Checked {
		t.Fatal("clicking switch did not toggle exactly once")
	}
	clickText(t, tt, notifyLabel)
	if switchInfo(t, tt, notifyLabel).Checked || switchInfo(t, tt, shareLabel).Checked {
		t.Fatal("clicking second card did not toggle only its switch")
	}
	// Click card padding, outside its title, description and switch.
	share = switchInfo(t, tt, shareLabel)
	tt.ClickAt(ui.Point{X: (638-384)/2 + 4, Y: share.Bounds.Y + share.Bounds.H/2})
	tt.Advance(200 * time.Millisecond)
	if !switchInfo(t, tt, shareLabel).Checked || switchInfo(t, tt, notifyLabel).Checked {
		t.Fatal("card padding did not toggle only its switch")
	}
	// A direct click focuses the control; Space should also toggle exactly once.
	clickSwitch(tt, switchInfo(t, tt, shareLabel))
	tt.Key(0, ui.KeySpace)
	tt.Advance(200 * time.Millisecond)
	if !switchInfo(t, tt, shareLabel).Checked {
		t.Fatal("Space did not toggle focused card switch")
	}
}

func TestSeparateDemoInstancesHaveIndependentState(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(24)).Children(func() {
			Demo()
			Demo()
		})
	}, float32(320), float32(300))
	switches := func() []ui.AccessInfo {
		var found []ui.AccessInfo
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleSwitch && info.Name == "Airplane Mode" {
				found = append(found, info)
			}
		}
		return found
	}
	before := switches()
	if len(before) != 2 || before[0].Checked || before[1].Checked {
		t.Fatalf("unexpected initial switches: %+v", before)
	}
	clickSwitch(tt, before[0])
	after := switches()
	if len(after) != 2 || !after[0].Checked || after[1].Checked {
		t.Fatalf("instances share state: %+v", after)
	}
}

func TestRTLDirectionAndLanguage(t *testing.T) {
	tt := tester(t, "rtl", 638, 300)
	const arabic = "المشاركة عبر الأجهزة"
	label, ok := tt.Find(arabic)
	control := switchInfo(t, tt, arabic)
	if !ok || control.Bounds.X >= label.X {
		t.Fatalf("RTL order incorrect: label=%+v switch=%+v", label, control.Bounds)
	}
	clickText(t, tt, arabic)
	if !switchInfo(t, tt, arabic).Checked {
		t.Fatal("RTL label did not toggle switch")
	}
	clickText(t, tt, "Arabic (العربية)")
	clickText(t, tt, "English")
	label, ok = tt.Find(shareLabel)
	control = switchInfo(t, tt, shareLabel)
	if !ok || control.Bounds.X <= label.X || !control.Checked {
		t.Fatalf("English order or state incorrect: label=%+v switch=%+v", label, control)
	}
	clickText(t, tt, "English")
	clickText(t, tt, "Hebrew (עברית)")
	if !switchInfo(t, tt, "שיתוף בין מכשירים").Checked {
		t.Fatal("switch state lost after changing language")
	}
}
