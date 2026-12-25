package toast

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo() {
	components.Button("Show Toast", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
		c := ui.Current()
		var id string
		id = c.AddToast(ui.Toast{
			Title:       "Event created",
			Description: "Sunday, December 3 at 9:00 AM",
			Action:      "Undo",
			OnAction:    func() { c.CloseToast(id) },
		})
	})
	components.ToastHost()
}

func Types() {
	ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
		for _, example := range []struct {
			label, kind, description string
		}{
			{"Default", "", "Event has been created."},
			{"Success", "success", "Event has been created."},
			{"Info", "info", "Arrive 10 minutes before the event."},
			{"Warning", "warning", "The event cannot start before 8:00 AM."},
			{"Error", "error", "The event could not be created."},
		} {
			example := example
			components.Button(example.label, components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Type: example.kind, Description: example.description})
			})
		}
	})
	components.ToastHost()
}

// eventPromiseToast updates one toast when the asynchronous operation completes.
// The completion callback must run on the UI thread.
func eventPromiseToast(c *ui.Context, start func(func(error))) {
	dismissed, completed := false, false
	id := c.AddToast(ui.Toast{
		Title:   "Creating event…",
		Type:    "loading",
		Timeout: -1,
		OnClose: func() { dismissed = true },
	})
	start(func(err error) {
		if dismissed || completed {
			return
		}
		completed = true
		result := ui.Toast{ID: id, Type: "success", Title: "Event created."}
		if err != nil {
			result.Type = "error"
			result.Title = "Could not create event."
		}
		c.AddToast(result)
	})
}

// Promise simulates the official two-second, always-successful operation.
func Promise() {
	ui.Column().Children(func() {
		components.Button("Create Event", components.ButtonProps{Variant: components.ButtonOutline}).OnClick(func() {
			c := ui.Current()
			eventPromiseToast(c, func(done func(error)) {
				c.After(2*time.Second, func() { done(nil) })
			})
		})
	})
	components.ToastHost()
}
