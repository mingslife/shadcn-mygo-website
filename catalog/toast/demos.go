package toast

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo(c *ui.Context) {
	if components.Button(c, "Show Toast", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
		var id string
		id = c.AddToast(ui.Toast{
			Title:       "Event created",
			Description: "Sunday, December 3 at 9:00 AM",
			Action:      "Undo",
			OnAction:    func() { c.CloseToast(id) },
		})
	}
	components.ToastHost(c)
}

func Types(c *ui.Context) {
	ui.Row(c).Wrap().Gap(8).Children(func() {
		for _, example := range []struct {
			label, kind, description string
		}{
			{"Default", "", "Event has been created."},
			{"Success", "success", "Event has been created."},
			{"Info", "info", "Arrive 10 minutes before the event."},
			{"Warning", "warning", "The event cannot start before 8:00 AM."},
			{"Error", "error", "The event could not be created."},
		} {
			if components.Button(c, example.label, components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
				c.AddToast(ui.Toast{Type: example.kind, Description: example.description})
			}
		}
	})
	components.ToastHost(c)
}

type pendingPromise struct {
	id       string
	deadline time.Time
}

type promiseState struct {
	pending []pendingPromise
}

// Promise simulates the official two-second promise without making a request.
func Promise(c *ui.Context) {
	box := ui.Column(c)
	state := ui.Local(box, "toast-promise", func() promiseState { return promiseState{} })
	box.Children(func() {
		now := c.Now()
		kept := state.pending[:0]
		for _, pending := range state.pending {
			if remaining := pending.deadline.Sub(now); remaining > 0 {
				kept = append(kept, pending)
				c.After(remaining)
			} else {
				c.AddToast(ui.Toast{ID: pending.id, Type: "success", Title: "Event created."})
			}
		}
		state.pending = kept

		if components.Button(c, "Create Event", components.ButtonProps{Variant: components.ButtonOutline}).Clicked() {
			var id string
			id = c.AddToast(ui.Toast{
				Title:   "Creating event…",
				Type:    "loading",
				Timeout: -1,
				OnClose: func() {
					for i, pending := range state.pending {
						if pending.id == id {
							state.pending = append(state.pending[:i], state.pending[i+1:]...)
							break
						}
					}
				},
			})
			state.pending = append(state.pending, pendingPromise{id: id, deadline: now.Add(2 * time.Second)})
			c.After(2 * time.Second)
		}
	})
	components.ToastHost(c)
}
