package aielements

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

const checkpointLabel = "Button renamed"

// CheckpointDemo splits the conversation with a checkpoint marker: Restore
// cuts the transcript back to it, and Continue replays the dropped turn.
func CheckpointDemo() {
	c := ui.Current()
	count := ui.NewSignal(4)
	gen := 0
	restore := func() {
		gen++
		count.Set(2)
	}
	cont := func() {
		gen++
		run := gen
		count.Set(3)
		c.After(700*time.Millisecond, func() {
			if gen != run {
				return
			}
			count.Set(4)
		})
	}
	conversation().Children(func() {
		ui.Dynamic(func() {
			n := count.Get()
			userTurn("Rename the button component to action.")
			assistantTurn(func() { paragraph("Renamed Button to Action in components/ui/button.tsx.") })
			if n >= 2 {
				tk := theme.TokensOf()
				canRestore := n > 2
				components.Marker(components.MarkerSeparator, func() {
					ui.Text(checkpointLabel).Style(s.FontSize(14), s.Shrink(0), s.TextColor(tk.MutedForeground))
					if canRestore {
						components.Button("Restore", components.ButtonProps{
							Variant: components.ButtonOutline, Size: components.ButtonSizeXS,
							Title: "Restore to " + checkpointLabel,
						}).Style(s.Radius(999)).OnClick(restore)
					}
				})
			}
			if n >= 3 {
				userTurn("Update the docs to match.")
			}
			if n >= 4 {
				assistantTurn(func() { paragraph("Updated the Button page to say Action.") })
			}
		})
		ui.Dynamic(func() {
			if count.Get() != 2 {
				return
			}
			replayButton("Continue", cont)
		})
	})
}
