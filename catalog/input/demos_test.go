package input

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func tester(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("input/" + name)
	if !ok {
		t.Fatalf("input/%s not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		if name == "rtl" {
			view()
		} else {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
		}
	}, float32(width), float32(height))
}

func TestExamples(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
	}{
		{"demo", "API Key"},
		{"basic", "Enter text"},
		{"field", "Username"},
		{"fieldgroup", "Name"},
		{"disabled", "Email"},
		{"invalid", "Invalid Input"},
		{"file", "Choose File"},
		{"inline", "Search"},
		{"grid", "First Name"},
		{"required", "Required Field *"},
		{"badge", "Webhook URL"},
		{"input-group", "Website URL"},
		{"button-group", "Search"},
		{"form", "Name"},
		{"rtl", "مفتاح API"},
	} {
		for _, width := range []int{320, 638} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				tt := tester(t, tc.name, width, 700)
				if tc.name == "basic" {
					info, ok := tt.AccessByRole(ui.RoleTextField, "")
					if !ok || info.Bounds.W <= 0 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width)+1 {
						t.Fatalf("basic input missing or outside preview: %+v", info)
					}
					return
				}
				r, ok := tt.Find(tc.text)
				if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > float32(width)+1 {
					t.Fatalf("%q missing or outside preview: %+v, texts: %q", tc.text, r, tt.Texts())
				}
			})
		}
	}
}

func TestFieldExamplesCentered(t *testing.T) {
	for _, tc := range []struct {
		name, label string
	}{
		{"demo", "API Key"},
		{"field", "Username"},
		{"disabled", "Email"},
		{"invalid", "Invalid Input"},
		{"file", "Picture"},
		{"required", "Required Field *"},
		{"input-group", "Website URL"},
		{"button-group", "Search"},
	} {
		for _, width := range []int{320, 638, 960} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				tt := tester(t, tc.name, width, 300)
				r, ok := tt.Find(tc.label)
				want := (float32(width) - min(320, float32(width)-40)) / 2
				if !ok || r.X < want-1 || r.X > want+1 {
					t.Fatalf("label %q x=%v, want %v", tc.label, r.X, want)
				}
			})
		}
	}
}

func TestButtonGroupFillsCenteredField(t *testing.T) {
	tt := tester(t, "button-group", 638, 300)
	control, ok := tt.AccessByRole(ui.RoleTextField, "Search")
	if !ok {
		t.Fatal("search input not found")
	}
	button, ok := tt.AccessByRole(ui.RoleButton, "Search")
	if !ok {
		t.Fatal("search button not found")
	}
	left, right := control.Bounds.X, button.Bounds.X+button.Bounds.W
	if left < 158 || left > 160 || right < 478 || right > 480 {
		t.Fatalf("button group bounds = %v..%v, want 159..479", left, right)
	}
}

func TestPreviewHeights(t *testing.T) {
	for _, tc := range []struct {
		name   string
		height int
		text   string
	}{
		{"demo", 200, "Your API key is encrypted and stored securely."},
		{"fieldgroup", 320, "Submit"},
		{"file", 200, "Select a picture to upload."},
		{"form", 560, "Submit"},
		{"rtl", 260, "مفتاح API الخاص بك مشفر ومخزن بأمان."},
	} {
		for _, width := range []int{320, 638} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				tt := tester(t, tc.name, width, tc.height)
				r, ok := tt.Find(tc.text)
				if !ok || r.Y < 0 || r.Y+r.H > float32(tc.height)+1 {
					t.Fatalf("%q outside %dpx preview: %+v", tc.text, tc.height, r)
				}
			})
		}
	}
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
}

func TestLabelAndFormInteractions(t *testing.T) {
	username.Set("")
	tt := tester(t, "field", 638, 300)
	click(t, tt, "Username")
	tt.Type("Alice")
	if username.Get() != "Alice" {
		t.Fatalf("label did not focus input: %q", username.Get())
	}

	webhook.Set("")
	tt = tester(t, "badge", 638, 300)
	click(t, tt, "Webhook URL")
	tt.Type("test")
	if webhook.Get() != "test" {
		t.Fatalf("badge label did not focus input: %q", webhook.Get())
	}

	groupURL.Set("")
	tt = tester(t, "input-group", 638, 300)
	click(t, tt, "Website URL")
	tt.Type("test")
	if groupURL.Get() != "test" {
		t.Fatalf("input-group label did not focus input: %q", groupURL.Get())
	}

	bgQuery.Set("")
	tt = tester(t, "button-group", 638, 300)
	click(t, tt, "Search")
	tt.Type("test")
	if bgQuery.Get() != "test" {
		t.Fatalf("button-group label did not focus input: %q", bgQuery.Get())
	}

	groupName.Set("Alice")
	groupEmail.Set("alice@example.com")
	tt = tester(t, "fieldgroup", 638, 400)
	click(t, tt, "Submit")
	if groupMessage.Get() != "Form submitted." {
		t.Fatal("group submit did not report success")
	}
	click(t, tt, "Reset")
	if groupName.Get() != "" || groupEmail.Get() != "" || groupMessage.Get() != "" {
		t.Fatal("group reset did not clear the form")
	}

	formName.Set("")
	formMessage.Set("")
	tt = tester(t, "form", 638, 700)
	click(t, tt, "Submit")
	if formMessage.Get() != "Please enter your name." {
		t.Fatal("form submit did not validate the name")
	}
	click(t, tt, "Name")
	tt.Type("Alice")
	click(t, tt, "Submit")
	if formMessage.Get() != "Form submitted." {
		t.Fatal("form submit did not report success")
	}
	click(t, tt, "Cancel")
	if formName.Get() != "" || formMessage.Get() != "" || formCountry.Get() != "us" {
		t.Fatal("form cancel did not reset values")
	}
}

func TestFormNameHasNoRequiredMarker(t *testing.T) {
	tt := tester(t, "form", 638, 700)
	if !tt.HasText("Name") || tt.HasText("Name *") {
		t.Fatal("form name label should match the official example without an asterisk")
	}
}

func TestRTLLanguages(t *testing.T) {
	rtlLanguage.Set("Arabic (العربية)")
	tt := tester(t, "rtl", 638, 400)
	click(t, tt, "Arabic (العربية)")
	click(t, tt, "English")
	if !tt.HasText("API Key") {
		t.Fatal("English translation missing")
	}
	click(t, tt, "English")
	click(t, tt, "Hebrew (עברית)")
	if !tt.HasText("מפתח API") {
		t.Fatal("Hebrew translation missing")
	}
	rtlLanguage.Set("Arabic (العربية)")
}
