package radiogroup

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestSelections(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		view                 func()
		signal               *ui.Signal[string]
		initial, label, want string
	}{
		{"demo", Demo, density, "comfortable", "Compact", "compact"},
		{"description", Description, description, "comfortable", "Default", "default"},
		{"card", ChoiceCard, planCard, "plus", "Pro", "pro"},
		{"fieldset", Fieldset, plan, "monthly", "Yearly ($99.99/year)", "yearly"},
		{"disabled", Disabled, disabled, "option2", "Option 3", "option3"},
		{"invalid", Invalid, notify, "email", "SMS only", "sms"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.signal.Set(tc.initial)
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(tc.view)
			}, 320, 320)
			if err := tt.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			if got := tc.signal.Peek(); got != tc.want {
				t.Fatalf("selection = %q, want %q", got, tc.want)
			}
			if tc.name == "disabled" {
				radio, ok := tt.AccessByRole(ui.RoleRadio, "Disabled")
				if !ok {
					t.Fatal("disabled radio not found")
				}
				tt.ClickAt(ui.Point{X: radio.Bounds.X + 8, Y: radio.Bounds.Y + 8})
				if err := tt.Click("Disabled"); err != nil {
					t.Fatal(err)
				}
				if got := tc.signal.Peek(); got != tc.want {
					t.Fatalf("disabled radio changed selection to %q", got)
				}
			}
		})
	}
}

func TestRTLLanguageSwitch(t *testing.T) {
	rtlLanguage.Set("Arabic (العربية)")
	rtlDensity.Set("comfortable")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(RTL)
	}, 638, 260)
	current := "Arabic (العربية)"
	for _, tc := range []struct{ language, label string }{
		{"Arabic (العربية)", "مريح"},
		{"English", "Comfortable"},
		{"Hebrew (עברית)", "נוח"},
	} {
		if current != tc.language {
			if err := tt.Click(current); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click(tc.language); err != nil {
				t.Fatal(err)
			}
		}
		current = tc.language
		if _, ok := tt.AccessByRole(ui.RoleRadio, tc.label); !ok {
			t.Fatalf("radio %q not found", tc.label)
		}
	}
}

func TestNarrowPreview(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		view        func()
	}{
		{"card", "Enterprise", ChoiceCard},
		{"fieldset", "Lifetime ($299.99)", Fieldset},
		{"invalid", "Both Email & SMS", Invalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(tc.view)
			}, 320, 400)
			item, ok := tt.AccessByRole(ui.RoleRadio, tc.label)
			if !ok || item.Bounds.X < 20 || item.Bounds.X+item.Bounds.W > 300 {
				t.Fatalf("radio outside preview: %+v (found %v)", item.Bounds, ok)
			}
		})
	}
}
