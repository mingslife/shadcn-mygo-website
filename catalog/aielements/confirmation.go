package aielements

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

const confirmationCommand = "rm -rf dist"

// ConfirmationDemo asks before a destructive command, then folds the call
// into a trace line with the outcome.
func ConfirmationDemo() {
	c := ui.Current()
	stage := ui.NewSignal(0)
	approved := ui.NewSignal(false)
	openReasoning := ui.NewSignal(true)
	gen := 0
	start := func() {
		gen++
		run := gen
		stage.Set(1)
		openReasoning.Set(true)
		c.After(600*time.Millisecond, func() {
			if gen != run {
				return
			}
			openReasoning.Set(false)
			stage.Set(2)
		})
	}
	respond := func(ok bool) {
		if stage.Peek() != 2 {
			return
		}
		run := gen
		approved.Set(ok)
		stage.Set(3)
		if ok {
			c.After(500*time.Millisecond, func() {
				if gen != run {
					return
				}
				stage.Set(4)
			})
		}
		c.After(1100*time.Millisecond, func() {
			if gen != run {
				return
			}
			stage.Set(5)
		})
	}
	reset := func() {
		gen++
		stage.Set(0)
		approved.Set(false)
		openReasoning.Set(true)
	}
	conversation().Children(func() {
		ui.Dynamic(func() {
			n := stage.Get()
			if n == 0 {
				return
			}
			userTurn("Clean up the build folder.")
			assistantTurn(func() {
				components.Trace(func() {
					status, title, icon := components.TraceRunning, "Thinking", (*ui.SVG)(nil)
					if n >= 2 {
						status, title, icon = components.TraceDone, "Thought", circleCheck
					}
					components.TraceCollapsible(openReasoning, icon, title, "", status, func() {
						paragraph("The build output lives in dist. Deleting it cannot be undone, so I should ask before I run the command.")
					})
				})
				if n == 2 {
					components.Item(components.ItemProps{Variant: components.ItemOutline, Size: components.ItemSizeSM}, func() {
						components.ItemMediaWith(components.ItemMediaProps{Variant: components.ItemMediaIcon}, func() {
							ui.Icon(terminalIcon).Style(s.FontSize(16))
						})
						components.ItemContent(func() {
							components.ItemTitle("Run " + confirmationCommand + "?")
							components.ItemDescription("The command runs in this project.")
						})
						components.ItemActions(func() {
							components.Button("Deny", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeSM}).
								Style(s.Radius(999)).OnClick(func() { respond(false) })
							components.Button("Approve", components.ButtonProps{Size: components.ButtonSizeSM}).
								Style(s.Radius(999)).OnClick(func() { respond(true) })
						})
					})
				}
				if n >= 3 {
					components.Trace(func() {
						title, status := "Running "+confirmationCommand, components.TraceRunning
						switch {
						case !approved.Get():
							title, status = "Denied "+confirmationCommand, components.TraceDone
						case n >= 4:
							title, status = "Ran "+confirmationCommand, components.TraceDone
						}
						components.TraceLine(terminalIcon, title, "", status)
					})
				}
				if n >= 5 {
					reply := "Okay, I left the dist folder in place."
					if approved.Get() {
						reply = "Removed the dist folder."
					}
					paragraph(reply)
				}
			})
		})
		ui.Dynamic(func() {
			n := stage.Get()
			if n >= 1 && n < 5 {
				return
			}
			label, action := "Send message", start
			if n == 5 {
				label, action = "Reset", reset
			}
			replayButton(label, action)
		})
	})
}
