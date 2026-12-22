package inputotp

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestExamplesRegisteredAndRendered(t *testing.T) {
	for _, tc := range []struct {
		name, text string
	}{
		{"input-otp/demo", "One-time code"},
		{"input-otp/pattern", "Digits Only"},
		{"input-otp/separator", "One-time code"},
		{"input-otp/disabled", "One-time code"},
		{"input-otp/controlled", "Enter your one-time password."},
		{"input-otp/invalid", "One-time code"},
		{"input-otp/four-digits", "One-time code"},
		{"input-otp/alphanumeric", "One-time code"},
		{"input-otp/form", "Verify your login"},
		{"input-otp/rtl", "رمز التحقق"},
		{"inputotp/demo", "One-time code"},
		{"inputotp/invalid", "One-time code"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, ok := registry.Get(tc.name)
			if !ok {
				t.Fatal("example not registered")
			}
			tt := ui.NewTester(func() {
				theme.Apply()
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { view() })
			}, float32(638), float32(500))
			if _, ok := tt.Find(tc.text); !ok {
				t.Fatalf("%q not rendered; text: %q", tc.text, tt.Texts())
			}
		})
	}
}

func TestControlledExample(t *testing.T) {
	ctrlCode.Set("")
	t.Cleanup(func() { ctrlCode.Set("") })
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { Controlled() })
	}, float32(638), float32(200))
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123")
	if !tt.HasText("You entered: 123") {
		t.Fatalf("controlled value not shown: %q", tt.Texts())
	}
}

func TestRTLLanguages(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, float32(638), float32(260))
	for _, step := range []struct {
		from, to, label string
	}{
		{"Arabic (العربية)", "English", "Verification code"},
		{"English", "Hebrew (עברית)", "קוד אימות"},
		{"Hebrew (עברית)", "Arabic (العربية)", "رمز التحقق"},
	} {
		for _, label := range []string{step.from, step.to} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		if !tt.HasText(step.label) {
			t.Fatalf("missing %q: %q", step.label, tt.Texts())
		}
	}
}

func TestRTLLabelAlignsWithOTP(t *testing.T) {
	rtlCode.Set("123456")
	t.Cleanup(func() { rtlCode.Set("123456") })
	for _, width := range []int{320, 638} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := ui.NewTester(func() {
				theme.Apply()
				RTL()
			}, float32(width), float32(260))
			for _, step := range []struct {
				from, to, label string
				rtl             bool
			}{
				{"", "", "رمز التحقق", true},
				{"Arabic (العربية)", "English", "Verification code", false},
				{"English", "Hebrew (עברית)", "קוד אימות", true},
			} {
				if step.from != "" {
					for _, label := range []string{step.from, step.to} {
						if err := tt.Click(label); err != nil {
							t.Fatal(err)
						}
					}
				}
				label, ok := tt.Find(step.label)
				if !ok {
					t.Fatalf("label %q not found", step.label)
				}
				field, ok := tt.AccessByRole(ui.RoleTextField, step.label)
				if !ok || field.Bounds.W <= 0 {
					t.Fatal("OTP field not found")
				}
				// The label shares the code field's column and sits above it.
				if label.X < field.Bounds.X-1 || label.X+label.W > field.Bounds.X+field.Bounds.W+1 {
					t.Fatalf("%q outside the field column: label=%+v field=%+v", step.label, label, field.Bounds)
				}
				if label.Y+label.H > field.Bounds.Y+1 {
					t.Fatalf("%q overlaps the field: label=%+v field=%+v", step.label, label, field.Bounds)
				}
			}
		})
	}
}

func TestRTLLabelFocusesOTP(t *testing.T) {
	rtlCode.Set("")
	t.Cleanup(func() { rtlCode.Set("123456") })
	tt := ui.NewTester(func() {
		theme.Apply()
		RTL()
	}, float32(638), float32(260))
	if err := tt.Click("رمز التحقق"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1")
	if rtlCode.Get() != "1" {
		t.Fatalf("label did not focus the OTP input: %q", rtlCode.Get())
	}
}
