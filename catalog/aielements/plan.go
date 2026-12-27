package aielements

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const (
	planUser  = "Migrate the dialog components to Base UI."
	planTitle = "Plan: migrate to Base UI"
	planReply = "Migrated Dialog and AlertDialog. The type checker passes."
)

var planSteps = []string{
	"Install @base-ui/react",
	"Replace the Radix imports",
	"Rename asChild to render",
	"Run the type checker",
}

// PlanDemo plays the plan: each step turns from running to done while the
// title counts how many are done.
func PlanDemo() {
	c := ui.Current()
	done := ui.NewSignal(len(planSteps)) // settled: the whole plan is done
	streaming := ui.NewSignal(false)
	answered := ui.NewSignal(true)
	open := ui.NewSignal(true)
	gen := 0
	replay := func() {
		gen++
		run := gen
		done.Set(0)
		streaming.Set(true)
		answered.Set(false)
		for i := 0; i < len(planSteps); i++ {
			at := time.Duration(700*(i+1)) * time.Millisecond
			i := i
			c.After(at, func() {
				if gen != run {
					return
				}
				done.Set(i + 1)
				if i == len(planSteps)-1 {
					streaming.Set(false)
					answered.Set(true)
				}
			})
		}
	}
	conversation().Children(func() {
		userTurn(planUser)
		assistantTurn(func() {
			ui.Dynamic(func() {
				n := done.Get()
				live := streaming.Get()
				status := components.TraceDone
				if live && n < len(planSteps) {
					status = components.TraceRunning
				}
				components.Trace(func() {
					components.TraceCollapsible(open, routeIcon, planTitle,
						fmt.Sprintf("%d of %d done", n, len(planSteps)), status, func() {
							components.Trace(func() {
								for i, title := range planSteps {
									stepStatus := components.TraceDone
									icon := circleCheck
									switch {
									case i < n:
									case live && i == n:
										stepStatus, icon = components.TraceRunning, circleDot
									default:
										stepStatus, icon = components.TracePending, circleIcon
									}
									components.TraceLine(icon, title, "", stepStatus)
								}
							})
						})
				})
				if answered.Get() {
					paragraph(planReply)
				}
			})
		})
		ui.Dynamic(func() {
			if streaming.Get() {
				return
			}
			replayButton("Replay", replay)
		})
	})
}

var planDescriptionSteps = []string{
	"Add a dark variant to the theme tokens",
	"Read the theme from a cookie on the server",
	"Add a toggle to the settings page",
	"Check contrast on the charts",
}

// PlanDescription is a settled plan with a sentence above its steps.
func PlanDescription() {
	open := ui.NewSignal(true)
	ui.Column().Style(s.Width(previewWidth(384)), s.PaddingY(24)).Children(func() {
		components.Trace(func() {
			components.TraceCollapsible(open, routeIcon, "Plan: add dark mode",
				fmt.Sprintf("1 of %d done", len(planDescriptionSteps)), components.TraceDone, func() {
					ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
						paragraph("Store the theme in a cookie so the server renders the right one and the page does not flash on load.")
						components.Trace(func() {
							for i, title := range planDescriptionSteps {
								status, icon := components.TracePending, circleIcon
								if i == 0 {
									status, icon = components.TraceDone, circleCheck
								}
								components.TraceLine(icon, title, "", status)
							}
						})
					})
				})
		})
	})
}
