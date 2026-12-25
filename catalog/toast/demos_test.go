package toast

import (
	"errors"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func preview(t *testing.T, name string, width int) *ui.Tester {
	t.Helper()
	view, ok := registry.Get("toast/" + name)
	if !ok {
		t.Fatalf("toast/%s is not registered", name)
	}
	return ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
	}, float32(width), float32(300))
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

func TestDemoBuildsStackWithoutBlockingTrigger(t *testing.T) {
	tt := preview(t, "demo", 638)
	for range 3 {
		click(t, tt, "Show Toast")
		tt.Advance(600 * time.Millisecond)
	}
	var cards []ui.Rect
	for _, item := range tt.AccessAll() {
		if item.Role == ui.RoleStatus {
			cards = append(cards, item.Bounds)
		}
	}
	if len(cards) != 3 || cards[2].Y-cards[0].Y != 24 {
		t.Fatalf("expected three stacked event notifications: %+v", cards)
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

// toastSnap records the runtime's toasts as the custom viewport renders
// them, keeping creation order; a row's cleanup drops it from the list.
type toastSnap struct {
	list []ui.Toast
	gen  map[string]int
}

// set records the toast and returns its new generation, so that an old row's
// cleanup runs after its replacement reuses the ID, it keeps the replacement.
func (s *toastSnap) set(t ui.Toast) int {
	if s.gen == nil {
		s.gen = map[string]int{}
	}
	s.gen[t.ID]++
	for i := range s.list {
		if s.list[i].ID == t.ID {
			s.list[i] = t
			return s.gen[t.ID]
		}
	}
	s.list = append(s.list, t)
	return s.gen[t.ID]
}

func (s *toastSnap) remove(id string, gen int) {
	if s.gen[id] != gen {
		return
	}
	delete(s.gen, id)
	for i := range s.list {
		if s.list[i].ID == id {
			s.list = append(s.list[:i], s.list[i+1:]...)
			return
		}
	}
}

// Inspect the runtime's actual toasts through a custom viewport before the
// theme's host claims them. The UI tests above separately exercise the styled
// host and its action.
func inspectPreview(t *testing.T, name string) (*ui.Tester, *toastSnap) {
	t.Helper()
	view, ok := registry.Get("toast/" + name)
	if !ok {
		t.Fatal("preview not registered")
	}
	snap := &toastSnap{}
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(20)).Children(func() { view() })
		// The view's own ToastHost places the theme's look; claim the viewport
		// back so the test sees every toast the runtime holds.
		ui.ToastViewportBase(func(v ui.Element) {}, func(parts ui.ToastParts) {
			g := snap.set(parts.Toast)
			ui.OnCleanup(func() { snap.remove(parts.ID, g) })
		})
	}, float32(400), float32(300))
	return tt, snap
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
			if len(toasts.list) != 1 || (toasts.list)[0].Type != tc.kind {
				t.Fatalf("got %+v, want type %q", *toasts, tc.kind)
			}
		})
	}
}

func TestPromiseIndependentUpdates(t *testing.T) {
	tt, toasts := inspectPreview(t, "promise")
	click(t, tt, "Create Event")
	tt.Advance(time.Millisecond)
	if len(toasts.list) != 1 || (toasts.list)[0].Title != "Creating event…" || (toasts.list)[0].Type != "loading" || (toasts.list)[0].Timeout >= 0 {
		t.Fatalf("expected persistent loading toast, got %+v", *toasts)
	}
	first := (toasts.list)[0].ID
	tt.Advance(time.Second - time.Millisecond)
	click(t, tt, "Create Event")
	tt.Advance(time.Millisecond)
	if len(toasts.list) != 2 || (toasts.list)[1].ID == first {
		t.Fatalf("expected independent loading toasts, got %+v", *toasts)
	}
	second := (toasts.list)[1].ID
	tt.Advance(900 * time.Millisecond)
	if (toasts.list)[0].Type != "loading" || (toasts.list)[1].Type != "loading" {
		t.Fatalf("completed before two seconds: %+v", *toasts)
	}
	tt.Advance(100 * time.Millisecond)
	if len(toasts.list) != 2 || (toasts.list)[0].ID != first || (toasts.list)[0].Type != "success" || (toasts.list)[0].Title != "Event created." || (toasts.list)[1].Type != "loading" {
		t.Fatalf("first promise did not update independently: %+v", *toasts)
	}
	tt.Advance(time.Second)
	if len(toasts.list) != 2 || (toasts.list)[1].ID != second || (toasts.list)[1].Type != "success" || (toasts.list)[1].Title != "Event created." {
		t.Fatalf("second promise did not update independently: %+v", *toasts)
	}
	tt.Advance(4 * time.Second)
	if len(toasts.list) != 0 {
		t.Fatalf("success toasts did not time out: %+v", *toasts)
	}
}

func TestPromiseFailure(t *testing.T) {
	snap := &toastSnap{}
	var finish func(error)
	var dismiss func()
	tt := ui.NewTester(func() {
		theme.Apply()
		components.Button("Start", components.ButtonProps{}).OnClick(func() {
			eventPromiseToast(ui.Current(), func(done func(error)) { finish = done })
		})
		ui.ToastViewportBase(func(ui.Element) {}, func(parts ui.ToastParts) {
			g := snap.set(parts.Toast)
			ui.OnCleanup(func() { snap.remove(parts.ID, g) })
			dismiss = parts.Dismiss
		})
	}, 400, 300)
	click(t, tt, "Start")
	tt.Advance(time.Millisecond)
	if len(snap.list) != 1 || snap.list[0].Type != "loading" {
		t.Fatalf("missing loading toast: %+v", snap.list)
	}
	id := snap.list[0].ID
	finish(errors.New("failed"))
	tt.Advance(time.Millisecond)
	if len(snap.list) != 1 || snap.list[0].ID != id || snap.list[0].Type != "error" || snap.list[0].Title != "Could not create event." {
		t.Fatalf("failure did not update the same toast: %+v", snap.list)
	}
	finish(nil)
	tt.Advance(time.Millisecond)
	if len(snap.list) != 1 || snap.list[0].Type != "error" {
		t.Fatalf("duplicate completion changed the result: %+v", snap.list)
	}
	tt.Advance(4 * time.Second)
	if len(snap.list) != 0 {
		t.Fatalf("error toast did not time out: %+v", snap.list)
	}
	click(t, tt, "Start")
	tt.Advance(time.Millisecond)
	dismiss()
	finish(errors.New("failed after dismissal"))
	tt.Advance(time.Millisecond)
	if len(snap.list) != 0 {
		t.Fatalf("dismissed toast reappeared: %+v", snap.list)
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
