package toast

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("toast/" + name)
	if !ok {
		t.Fatalf("toast/%s is not registered", name)
	}
	return ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(20).Children(func() { view(c) })
	}, width, 300)
}

func click(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	if err := tt.Click(text); err != nil {
		t.Fatal(err)
	}
}

func TestDemoUndo(t *testing.T) {
	tt := preview(t, "demo", 320)
	click(t, tt, "Show Toast")
	tt.Advance(time.Second)
	if !tt.HasText("Event created") || !tt.HasText("Sunday, December 3 at 9:00 AM") {
		t.Fatal("event toast content missing")
	}
	click(t, tt, "Undo")
	if tt.HasText("Event created") {
		t.Fatal("Undo did not close the toast")
	}
	click(t, tt, "Show Toast")
	tt.Advance(time.Second)
	click(t, tt, "Close toast")
	if tt.HasText("Event created") {
		t.Fatal("close button did not close the toast")
	}
}

func TestTypesButtons(t *testing.T) {
	for _, tc := range []struct{ button, description string }{
		{"Default", "Event has been created."},
		{"Success", "Event has been created."},
		{"Info", "Arrive 10 minutes before the event."},
		{"Warning", "The event cannot start before 8:00 AM."},
		{"Error", "The event could not be created."},
	} {
		t.Run(tc.button, func(t *testing.T) {
			tt := preview(t, "types", 320)
			click(t, tt, tc.button)
			if !tt.HasText(tc.description) {
				t.Fatalf("%s toast missing %q", tc.button, tc.description)
			}
		})
	}
}

// Inspect the runtime's actual toasts before the normal host claims the viewport.
// The UI tests above separately exercise the styled host and its action.
func inspectPreview(t *testing.T, name string) (*ui.Tester, *[]ui.Toast) {
	t.Helper()
	view, ok := registry.Get("toast/" + name)
	if !ok {
		t.Fatal("preview not registered")
	}
	var toasts []ui.Toast
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		// The inspection viewport precedes the view, so sample the next
		// frame after the view updates a toast.
		c.AnimationFrame()
		ui.ToastViewportBase(c, func(_ ui.Element, current []ui.Toast) {
			toasts = append(toasts[:0], current...)
		})
		ui.Column(c).Fill().Center().Padding(20).Children(func() { view(c) })
	}, 400, 300)
	return tt, &toasts
}

func TestToastTypes(t *testing.T) {
	for _, tc := range []struct{ label, kind string }{
		{"Default", ""}, {"Success", "success"}, {"Info", "info"},
		{"Warning", "warning"}, {"Error", "error"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			tt, toasts := inspectPreview(t, "types")
			click(t, tt, tc.label)
			tt.Advance(time.Millisecond)
			if len(*toasts) != 1 || (*toasts)[0].Type != tc.kind {
				t.Fatalf("got %+v, want type %q", *toasts, tc.kind)
			}
		})
	}
}

func TestPromiseIndependentUpdates(t *testing.T) {
	tt, toasts := inspectPreview(t, "promise")
	click(t, tt, "Create Event")
	tt.Advance(time.Millisecond)
	if len(*toasts) != 1 || (*toasts)[0].Title != "Creating event…" || (*toasts)[0].Type != "loading" || (*toasts)[0].Timeout >= 0 {
		t.Fatalf("expected persistent loading toast, got %+v", *toasts)
	}
	first := (*toasts)[0].ID
	tt.Advance(time.Second - time.Millisecond)
	click(t, tt, "Create Event")
	tt.Advance(time.Millisecond)
	if len(*toasts) != 2 || (*toasts)[1].ID == first {
		t.Fatalf("expected independent loading toasts, got %+v", *toasts)
	}
	second := (*toasts)[1].ID
	tt.Advance(998 * time.Millisecond)
	if (*toasts)[0].Type != "loading" || (*toasts)[1].Type != "loading" {
		t.Fatalf("completed before two seconds: %+v", *toasts)
	}
	tt.Advance(51 * time.Millisecond)
	if len(*toasts) != 2 || (*toasts)[0].ID != first || (*toasts)[0].Type != "success" || (*toasts)[0].Title != "Event created." || (*toasts)[1].Type != "loading" {
		t.Fatalf("first promise did not update independently: %+v", *toasts)
	}
	tt.Advance(time.Second)
	if len(*toasts) != 2 || (*toasts)[1].ID != second || (*toasts)[1].Type != "success" || (*toasts)[1].Title != "Event created." {
		t.Fatalf("second promise did not update independently: %+v", *toasts)
	}
	tt.Advance(4 * time.Second)
	if len(*toasts) != 0 {
		t.Fatalf("success toasts did not time out: %+v", *toasts)
	}
}

func TestPreviewIsolation(t *testing.T) {
	first := preview(t, "promise", 320)
	second := preview(t, "promise", 320)
	click(t, first, "Create Event")
	if second.HasText("Creating event…") {
		t.Fatal("another preview received the toast")
	}
	second.Advance(3 * time.Second)
	if second.HasText("Event created.") {
		t.Fatal("another preview received the completion")
	}
	first.Advance(2100 * time.Millisecond)
	if !first.HasText("Event created.") {
		t.Fatal("original preview did not complete")
	}
}

func TestClosedPromiseDoesNotReappear(t *testing.T) {
	tt := preview(t, "promise", 320)
	click(t, tt, "Create Event")
	tt.Advance(time.Second)
	if !tt.HasText("Creating event…") {
		t.Fatal("loading toast missing")
	}
	click(t, tt, "Close toast")
	tt.Advance(3 * time.Second)
	if tt.HasText("Creating event…") || tt.HasText("Event created.") {
		t.Fatal("closed promise toast reappeared")
	}
}

func TestNarrowButtons(t *testing.T) {
	for _, width := range []int{240, 320} {
		for _, tc := range []struct {
			name   string
			labels []string
		}{
			{"demo", []string{"Show Toast"}},
			{"types", []string{"Default", "Success", "Info", "Warning", "Error"}},
			{"promise", []string{"Create Event"}},
		} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, width), func(t *testing.T) {
				tt := preview(t, tc.name, width)
				for _, label := range tc.labels {
					info, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width) {
						t.Errorf("%s outside preview: %+v", label, info.Bounds)
					}
				}
			})
		}
	}
}

func TestNarrowToastActions(t *testing.T) {
	for _, width := range []int{240, 320} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			tt := preview(t, "demo", width)
			click(t, tt, "Show Toast")
			tt.Advance(time.Second)
			for _, label := range []string{"Undo", "Close toast"} {
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || info.Bounds.W <= 0 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > float32(width) {
					t.Errorf("%s outside preview: %+v", label, info.Bounds)
				}
			}
		})
	}
}
