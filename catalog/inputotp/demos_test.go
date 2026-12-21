package inputotp

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestExamplesRegisteredAndRendered(t *testing.T) {
	for _, tc := range []struct {
		name, text string
	}{
		{"input-otp/demo", "1"},
		{"input-otp/pattern", "Digits Only"},
		{"input-otp/separator", "One-time code"},
		{"input-otp/disabled", "1"},
		{"input-otp/controlled", "Enter your one-time password."},
		{"input-otp/invalid", "0"},
		{"input-otp/four-digits", "One-time code"},
		{"input-otp/alphanumeric", "One-time code"},
		{"input-otp/form", "Verify your login"},
		{"input-otp/rtl", "رمز التحقق"},
		{"inputotp/demo", "1"},
		{"inputotp/invalid", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view, ok := registry.Get(tc.name)
			if !ok {
				t.Fatal("example not registered")
			}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Children(func() { view(c) })
			}, 638, 500)
			if _, ok := tt.Find(tc.text); !ok {
				t.Fatalf("%q not rendered; text: %q", tc.text, tt.Texts())
			}
		})
	}
}

func TestControlledExample(t *testing.T) {
	ctrlCode = ""
	t.Cleanup(func() { ctrlCode = "" })
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() { Controlled(c) })
	}, 638, 200)
	if err := tt.Click("One-time code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123")
	if !tt.HasText("You entered: 123") {
		t.Fatalf("controlled value not shown: %q", tt.Texts())
	}
}

func TestRTLLanguages(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		RTL(c)
	}, 638, 260)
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
	rtlCode = "123456"
	t.Cleanup(func() { rtlCode = "123456" })
	for _, width := range []int{320, 638} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				RTL(c)
			}, width, 260)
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
				firstDigit, ok := tt.Find("1")
				if !ok {
					t.Fatal("first OTP digit not found")
				}
				cellCenter := firstDigit.X + firstDigit.W/2
				delta := label.X - (cellCenter - 18)
				if step.rtl {
					delta = label.X + label.W - (cellCenter + 18)
				}
				if math.Abs(float64(delta)) > 1 {
					t.Fatalf("%q misaligned by %v: label=%+v first digit=%+v", step.label, delta, label, firstDigit)
				}
			}
		})
	}
}

func TestRTLLabelFocusesOTP(t *testing.T) {
	rtlCode = ""
	t.Cleanup(func() { rtlCode = "123456" })
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		RTL(c)
	}, 638, 260)
	if err := tt.Click("رمز التحقق"); err != nil {
		t.Fatal(err)
	}
	tt.Type("1")
	if rtlCode != "1" {
		t.Fatalf("label did not focus the OTP input: %q", rtlCode)
	}
}
