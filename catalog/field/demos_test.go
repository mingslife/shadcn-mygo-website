package field

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func tester(t *testing.T, name string, width, height int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("field/" + name)
	if !ok {
		t.Fatalf("field/%s is not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(width), float32(height))
}

func TestExamplesFit(t *testing.T) {
	examples := []struct {
		name   string
		height int
		text   []string
	}{
		{"demo", 850, []string{"Payment Method", "Name on Card", "Card Number", "Billing Address", "Comments", "Submit"}},
		{"rtl", 900, []string{"طريقة الدفع", "الاسم على البطاقة", "رقم البطاقة", "عنوان الفوترة", "تعليقات", "إرسال"}},
		{"invalid", 300, []string{"Username *", "This username is already taken."}},
		{"input", 340, []string{"Username", "Password"}},
		{"textarea", 300, []string{"Feedback", "Share your thoughts about our service."}},
		{"select", 300, []string{"Department", "Choose department"}},
		{"slider", 300, []string{"Price Range", "Set your budget range ($200 - $800)."}},
		{"fieldset", 360, []string{"Address Information", "Street Address", "City", "Postal Code"}},
		{"checkbox", 512, []string{"Show these items on the desktop", "Hard disks", "Sync Desktop & Documents folders"}},
		{"radio", 360, []string{"Subscription Plan", "Monthly ($9.99/month)", "Lifetime ($299.99)"}},
		{"switch", 260, []string{"Multi-factor authentication"}},
		{"choice-card", 420, []string{"Compute Environment", "Kubernetes", "Virtual Machine"}},
		{"group", 384, []string{"Responses", "Tasks", "Email notifications"}},
		{"responsive", 500, []string{"Profile", "Submit", "Cancel"}},
	}
	for _, example := range examples {
		for _, width := range []int{240, 320, 638} {
			t.Run(fmt.Sprintf("%s/%d", example.name, width), func(t *testing.T) {
				tt := tester(t, example.name, width, example.height)
				for _, text := range example.text {
					r, ok := tt.Find(text)
					if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > float32(width)+1 || r.Y < 0 || r.Y+r.H > float32(example.height)+1 {
						t.Errorf("%q missing or outside preview: %+v (texts %q)", text, r, tt.Texts())
					}
				}
			})
		}
	}
}

func TestSetHeadingAndDescriptionSpacing(t *testing.T) {
	for _, tc := range []struct {
		name, title, description string
		label                    bool
	}{
		{"demo", "Payment Method", "All transactions are secure and encrypted", false},
		{"fieldset", "Address Information", "We need your address to deliver your order.", false},
		{"checkbox", "Show these items on the desktop", "Select the items you want to show on the desktop.", true},
		{"radio", "Subscription Plan", "Yearly and lifetime plans offer significant savings.", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := tester(t, tc.name, 638, 850)
			group, ok := tt.AccessByRole(ui.RoleGroup, tc.title)
			if !ok {
				t.Fatal("field set not found")
			}
			description, ok := tt.Find(tc.description)
			if !ok {
				t.Fatal("description not found")
			}
			headingOnly := ui.NewTester(func() {
				theme.Apply()
				if tc.label {
					components.FieldTitle(tc.title).Style(s.FixedLineHeight(20))
				} else {
					components.FieldLegend(tc.title).Style(s.FixedLineHeight(24))
				}
			}, float32(638), float32(100))
			title, ok := headingOnly.Find(tc.title)
			if !ok {
				t.Fatal("heading not found")
			}
			gap := description.Y - (group.Bounds.Y + title.H)
			want := float32(4)
			if tc.label {
				want = 6
			}
			if gap < want-0.1 || gap > want+0.1 {
				t.Fatalf("heading-description gap = %v, want %v", gap, want)
			}
		})
	}
}

func TestResponsiveLayout(t *testing.T) {
	for _, width := range []int{320, 638} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := tester(t, "responsive", width, 500)
			input, inputOK := tt.AccessByRole(ui.RoleTextField, "Name")
			description, descriptionOK := tt.Find("Provide your full name for identification")
			submit, submitOK := tt.Find("Submit")
			cancel, cancelOK := tt.Find("Cancel")
			if !inputOK || !descriptionOK || !submitOK || !cancelOK {
				t.Fatal("responsive field content missing")
			}
			if !slices.Contains(input.DescribedBy, "Provide your full name for identification") {
				t.Fatal("responsive input is missing its description")
			}
			if width == 320 && (input.Bounds.Y < description.Y+description.H || cancel.Y <= submit.Y) {
				t.Fatalf("narrow layout should stack the field and buttons")
			}
			if width == 638 && (input.Bounds.X <= description.X || cancel.X <= submit.X) {
				t.Fatalf("wide layout should place the field and buttons in rows")
			}
		})
	}
}

func TestPasswordDescriptionPrecedesInput(t *testing.T) {
	tt := tester(t, "input", 638, 340)
	description, ok := tt.Find("Must be at least 8 characters long.")
	input, inputOK := tt.AccessByRole(ui.RoleTextField, "Password")
	if !ok || !inputOK || description.Y+description.H > input.Bounds.Y {
		t.Fatalf("password description should precede input: %+v %+v", description, input.Bounds)
	}
	if !slices.Contains(input.DescribedBy, "Must be at least 8 characters long.") {
		t.Fatal("password input is missing its description")
	}
}

func TestTasksDescriptionLink(t *testing.T) {
	tt := tester(t, "group", 638, 384)
	if _, ok := tt.AccessByRole(ui.RoleLink, "Manage tasks"); !ok {
		t.Fatal("tasks description is missing its link")
	}
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatalf("click %q: %v", text, err)
	}
	tt.Advance(100 * time.Millisecond)
}

func TestInteractions(t *testing.T) {
	t.Run("input label focuses", func(t *testing.T) {
		username.Set("")
		tt := tester(t, "input", 320, 380)
		click(t, tt, "Username")
		tt.Type("Alice")
		tt.Advance(100 * time.Millisecond)
		if username.Get() != "Alice" {
			t.Fatalf("input = %q", username)
		}
	})
	t.Run("checkbox", func(t *testing.T) {
		for _, d := range desktop {
			d.Set(false)
		}
		tt := tester(t, "checkbox", 320, 500)
		click(t, tt, "Hard disks")
		if !desktop[0].Get() {
			t.Fatal("checkbox was not checked")
		}
	})
	t.Run("radio", func(t *testing.T) {
		plan.Set("monthly")
		tt := tester(t, "radio", 320, 380)
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "Subscription Plan"); !ok {
			t.Fatal("radio group has no accessible name")
		}
		monthly, ok := tt.AccessByRole(ui.RoleRadio, "Monthly ($9.99/month)")
		if !ok || !monthly.Checked {
			t.Fatal("monthly plan should be selected initially")
		}
		click(t, tt, "Yearly ($99.99/year)")
		if plan.Get() != "yearly" {
			t.Fatalf("plan = %q", plan)
		}
		yearly, ok := tt.AccessByRole(ui.RoleRadio, "Yearly ($99.99/year)")
		monthly, _ = tt.AccessByRole(ui.RoleRadio, "Monthly ($9.99/month)")
		if !ok || !yearly.Checked || monthly.Checked {
			t.Fatal("radio selection was not updated")
		}
	})
	t.Run("select", func(t *testing.T) {
		department.Set("")
		tt := tester(t, "select", 320, 300)
		click(t, tt, "Choose department")
		click(t, tt, "Design")
		if department.Get() != "Design" {
			t.Fatalf("department = %q", department)
		}
	})
	t.Run("switch", func(t *testing.T) {
		twoFactor.Set(false)
		tt := tester(t, "switch", 320, 300)
		click(t, tt, "Multi-factor authentication")
		if !twoFactor.Get() {
			t.Fatal("switch was not enabled")
		}
	})
	t.Run("slider", func(t *testing.T) {
		low.Set(200)
		high.Set(800)
		tt := tester(t, "slider", 320, 300)
		minimum, minOK := tt.AccessByRole(ui.RoleSlider, "Price Range minimum")
		maximum, maxOK := tt.AccessByRole(ui.RoleSlider, "Price Range maximum")
		track, trackOK := tt.AccessByRole(ui.RoleGroup, "Price Range")
		if !minOK || !maxOK || !trackOK {
			t.Fatal("range slider or its two thumbs are not accessible")
		}
		if minimum.Bounds.Y != maximum.Bounds.Y {
			t.Fatal("the range thumbs are not on the same track")
		}
		image := tt.Image()
		scale := float32(image.Bounds().Dx()) / 320
		y := track.Bounds.Y + track.Bounds.H/2
		pixel := func(x, y float32) uint8 {
			return image.RGBAAt(int(x*scale), int(y*scale)).R
		}
		selected := pixel(track.Bounds.X+track.Bounds.W/2, y)
		unselected := pixel(track.Bounds.X+track.Bounds.W*0.1, y)
		background := pixel(track.Bounds.X+track.Bounds.W*0.1, y-8)
		if selected >= unselected || unselected >= background {
			t.Fatalf("slider track missing or incorrect: selected=%d unselected=%d background=%d", selected, unselected, background)
		}
		tt.ClickAt(ui.Point{X: track.Bounds.X + track.Bounds.W*0.45, Y: track.Bounds.Y + track.Bounds.H/2})
		tt.Advance(100 * time.Millisecond)
		if low.Get() <= 200 || low.Get() > high.Get() || math.Mod(low.Get(), 10) != 0 {
			t.Fatalf("minimum did not snap: %v - %v", low.Get(), high.Get())
		}
		tt.ClickAt(ui.Point{X: track.Bounds.X + track.Bounds.W*0.9, Y: track.Bounds.Y + track.Bounds.H/2})
		tt.Advance(100 * time.Millisecond)
		if high.Get() <= 800 || low.Get() > high.Get() || math.Mod(high.Get(), 10) != 0 {
			t.Fatalf("maximum did not snap: %v - %v", low.Get(), high.Get())
		}
		tt.Key(0, ui.KeyHome)
		if high.Get() != low.Get() {
			t.Fatalf("maximum crossed minimum: %v - %v", low.Get(), high.Get())
		}
		low.Set(200)
		high.Set(800)
		tt.Advance(100 * time.Millisecond)
		x := func(v float32) float32 { return track.Bounds.X + 10 + (track.Bounds.W-20)*v/1000 }
		tt.Press(ui.Point{X: x(200), Y: y}, 0)
		tt.MoveTo(ui.Point{X: x(350), Y: y})
		tt.Release(ui.Point{X: x(350), Y: y})
		if low.Get() != 350 || high.Get() != 800 {
			t.Fatalf("dragging minimum: %v - %v", low.Get(), high.Get())
		}
		tt.Press(ui.Point{X: x(800), Y: y}, 0)
		tt.MoveTo(ui.Point{X: x(900), Y: y})
		tt.Release(ui.Point{X: x(900), Y: y})
		if low.Get() != 350 || high.Get() != 900 {
			t.Fatalf("dragging maximum: %v - %v", low.Get(), high.Get())
		}
		low.Set(200)
		high.Set(800)
	})
	t.Run("choice card", func(t *testing.T) {
		environment.Set("kubernetes")
		tt := tester(t, "choice-card", 320, 500)
		title, titleOK := tt.Find("Kubernetes")
		low, lowOK := tt.AccessByRole(ui.RoleRadio, "Kubernetes")
		high, highOK := tt.AccessByRole(ui.RoleRadio, "Virtual Machine")
		if !titleOK || !lowOK || !highOK || !low.Checked || high.Checked {
			t.Fatal("choice cards do not expose the initial radio selection")
		}
		if title.X+title.W >= low.Bounds.X || math.Abs(float64(title.Y-low.Bounds.Y)) > 6 {
			t.Fatalf("radio should be at the right of the title: %+v %+v", title, low.Bounds)
		}
		if !slices.Contains(low.DescribedBy, "Run GPU workloads on a K8s cluster.") {
			t.Fatal("radio is missing its description")
		}
		otherTitle, ok := tt.Find("Virtual Machine")
		if !ok {
			t.Fatal("second title missing")
		}
		image := tt.Image()
		scale := float32(image.Bounds().Dx()) / 320
		selectedBG := image.RGBAAt(int((title.X-5)*scale), int((title.Y-5)*scale))
		otherBG := image.RGBAAt(int((otherTitle.X-5)*scale), int((otherTitle.Y-5)*scale))
		if selectedBG.R >= otherBG.R {
			t.Fatalf("selected card should have a tinted background: selected=%v unselected=%v", selectedBG, otherBG)
		}
		click(t, tt, "Access a cluster to run GPU workloads.")
		if environment.Get() != "vm" {
			t.Fatalf("clicking the card description did not select it: %q", environment.Get())
		}
		low, _ = tt.AccessByRole(ui.RoleRadio, "Kubernetes")
		high, _ = tt.AccessByRole(ui.RoleRadio, "Virtual Machine")
		if low.Checked || !high.Checked {
			t.Fatal("accessible selection did not update")
		}
		tt.ClickAt(ui.Point{X: low.Bounds.X + low.Bounds.W/2, Y: low.Bounds.Y + low.Bounds.H/2})
		if environment.Get() != "kubernetes" {
			t.Fatal("clicking the radio did not select it")
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeySpace)
		if environment.Get() != "vm" {
			t.Fatal("keyboard did not select the other card")
		}
	})
	t.Run("payment validation and cancel", func(t *testing.T) {
		paymentDemo = newPaymentState()
		tt := tester(t, "demo", 638, 880)
		click(t, tt, "Submit")
		if paymentDemo.result.Get() != english.required {
			t.Fatal("required fields not validated")
		}
		click(t, tt, "Name on Card")
		tt.Type("Alice")
		tt.Advance(100 * time.Millisecond)
		if paymentDemo.name.Get() != "Alice" {
			t.Fatalf("name = %q", paymentDemo.name.Get())
		}
		click(t, tt, "Cancel")
		if paymentDemo.name.Get() != "" || paymentDemo.result.Get() != "" || !paymentDemo.sameAddress.Get() {
			t.Fatalf("reset failed")
		}
	})
}

func TestRTLOrder(t *testing.T) {
	rtlLanguage.Set("Arabic (العربية)")
	tt := tester(t, "rtl", 638, 880)
	click(t, tt, "MM")
	if _, ok := tt.Find("٠١"); !ok {
		t.Fatal("Arabic month options are not localized")
	}
	click(t, tt, "٠١")
	if paymentRTL.month.Get() != "01" {
		t.Fatalf("month value = %q, want 01", paymentRTL.month.Get())
	}
	paymentRTL.month.Set("")
	submit, ok1 := tt.Find("إرسال")
	cancel, ok2 := tt.Find("إلغاء")
	if !ok1 || !ok2 || submit.X <= cancel.X {
		t.Fatalf("RTL buttons not mirrored: submit=%+v cancel=%+v", submit, cancel)
	}
	click(t, tt, "Arabic (العربية)")
	click(t, tt, "English")
	submit, ok1 = tt.Find("Submit")
	cancel, ok2 = tt.Find("Cancel")
	if !ok1 || !ok2 || submit.X >= cancel.X {
		t.Fatalf("English buttons not LTR: submit=%+v cancel=%+v", submit, cancel)
	}
	click(t, tt, "English")
	click(t, tt, "Hebrew (עברית)")
	if _, ok := tt.Find("אמצעי תשלום"); !ok {
		t.Fatal("Hebrew translation missing")
	}
	rtlLanguage.Set("Arabic (العربية)")
}
