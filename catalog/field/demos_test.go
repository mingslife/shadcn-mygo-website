package field

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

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
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(20).Children(func() { view(c) })
	}, width, height)
}

func TestExamplesFit(t *testing.T) {
	examples := []struct {
		name   string
		height int
		text   []string
	}{
		{"demo", 850, []string{"Payment Method", "Name on Card *", "Card Number *", "Billing Address", "Comments", "Submit"}},
		{"rtl", 900, []string{"طريقة الدفع", "الاسم على البطاقة *", "رقم البطاقة *", "عنوان الفوترة", "تعليقات", "إرسال"}},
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
			headingOnly := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				if tc.label {
					components.FieldTitle(c, tc.title).FixedLineHeight(20)
				} else {
					components.FieldLegend(c, tc.title).FixedLineHeight(24)
				}
			}, 638, 100)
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

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatalf("click %q: %v", text, err)
	}
	tt.Advance(100 * time.Millisecond)
}

func TestInteractions(t *testing.T) {
	t.Run("input label focuses", func(t *testing.T) {
		username = ""
		tt := tester(t, "input", 320, 380)
		click(t, tt, "Username")
		tt.Type("Alice")
		tt.Advance(100 * time.Millisecond)
		if username != "Alice" {
			t.Fatalf("input = %q", username)
		}
	})
	t.Run("checkbox", func(t *testing.T) {
		desktop = [4]bool{}
		tt := tester(t, "checkbox", 320, 500)
		click(t, tt, "Hard disks")
		if !desktop[0] {
			t.Fatal("checkbox was not checked")
		}
	})
	t.Run("radio", func(t *testing.T) {
		plan = "monthly"
		tt := tester(t, "radio", 320, 380)
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "Subscription Plan"); !ok {
			t.Fatal("radio group has no accessible name")
		}
		monthly, ok := tt.AccessByRole(ui.RoleRadio, "Monthly ($9.99/month)")
		if !ok || !monthly.Checked {
			t.Fatal("monthly plan should be selected initially")
		}
		click(t, tt, "Yearly ($99.99/year)")
		if plan != "yearly" {
			t.Fatalf("plan = %q", plan)
		}
		yearly, ok := tt.AccessByRole(ui.RoleRadio, "Yearly ($99.99/year)")
		monthly, _ = tt.AccessByRole(ui.RoleRadio, "Monthly ($9.99/month)")
		if !ok || !yearly.Checked || monthly.Checked {
			t.Fatal("radio selection was not updated")
		}
	})
	t.Run("select", func(t *testing.T) {
		department = ""
		tt := tester(t, "select", 320, 300)
		click(t, tt, "Choose department")
		click(t, tt, "Design")
		if department != "Design" {
			t.Fatalf("department = %q", department)
		}
	})
	t.Run("switch", func(t *testing.T) {
		twoFactor = false
		tt := tester(t, "switch", 320, 300)
		click(t, tt, "Multi-factor authentication")
		if !twoFactor {
			t.Fatal("switch was not enabled")
		}
	})
	t.Run("slider", func(t *testing.T) {
		low, high = 200, 800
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
		tt.ClickAt(track.Bounds.X+track.Bounds.W*0.45, track.Bounds.Y+track.Bounds.H/2)
		tt.Advance(100 * time.Millisecond)
		if low <= 200 || low > high || math.Mod(low, 10) != 0 {
			t.Fatalf("minimum did not snap: %v - %v", low, high)
		}
		tt.ClickAt(track.Bounds.X+track.Bounds.W*0.9, track.Bounds.Y+track.Bounds.H/2)
		tt.Advance(100 * time.Millisecond)
		if high <= 800 || low > high || math.Mod(high, 10) != 0 {
			t.Fatalf("maximum did not snap: %v - %v", low, high)
		}
		tt.Key(0, ui.KeyHome)
		if high != low {
			t.Fatalf("maximum crossed minimum: %v - %v", low, high)
		}
		low, high = 200, 800
		tt.Advance(100 * time.Millisecond)
		x := func(v float32) float32 { return track.Bounds.X + 10 + (track.Bounds.W-20)*v/1000 }
		y := track.Bounds.Y + track.Bounds.H/2
		tt.Press(x(200), y)
		tt.Move(x(350), y)
		tt.Release(x(350), y)
		if low != 350 || high != 800 {
			t.Fatalf("dragging minimum: %v - %v", low, high)
		}
		tt.Press(x(800), y)
		tt.Move(x(900), y)
		tt.Release(x(900), y)
		if low != 350 || high != 900 {
			t.Fatalf("dragging maximum: %v - %v", low, high)
		}
		low, high = 200, 800
	})
	t.Run("choice card", func(t *testing.T) {
		environment = "kubernetes"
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
		if environment != "vm" {
			t.Fatalf("clicking the card description did not select it: %q", environment)
		}
		low, _ = tt.AccessByRole(ui.RoleRadio, "Kubernetes")
		high, _ = tt.AccessByRole(ui.RoleRadio, "Virtual Machine")
		if low.Checked || !high.Checked {
			t.Fatal("accessible selection did not update")
		}
		tt.ClickAt(low.Bounds.X+low.Bounds.W/2, low.Bounds.Y+low.Bounds.H/2)
		if environment != "kubernetes" {
			t.Fatal("clicking the radio did not select it")
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeySpace)
		if environment != "vm" {
			t.Fatal("keyboard did not select the other card")
		}
	})
	t.Run("payment validation and cancel", func(t *testing.T) {
		paymentDemo = paymentState{sameAddress: true}
		tt := tester(t, "demo", 638, 880)
		click(t, tt, "Submit")
		if paymentDemo.result != english.required {
			t.Fatal("required fields not validated")
		}
		click(t, tt, "Name on Card *")
		tt.Type("Alice")
		tt.Advance(100 * time.Millisecond)
		if paymentDemo.name != "Alice" {
			t.Fatalf("name = %q", paymentDemo.name)
		}
		click(t, tt, "Cancel")
		if paymentDemo.name != "" || paymentDemo.result != "" || !paymentDemo.sameAddress {
			t.Fatalf("reset failed: %+v", paymentDemo)
		}
	})
}

func TestRTLOrder(t *testing.T) {
	rtlLanguage = "Arabic (العربية)"
	tt := tester(t, "rtl", 638, 880)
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
	rtlLanguage = "Arabic (العربية)"
}
