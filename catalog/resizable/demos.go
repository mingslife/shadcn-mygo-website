package resizable

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// The shares live outside the demo: a local would reset to 50 on every frame,
// throwing away what the user drags.
var (
	percent = float32(50)
	inner   = float32(50)
	only    = float32(50)
)

// Demo is shadcn's: a pane beside a column of two.
func Demo(c *ui.Context) {
	tk := theme.TokensOf(c)
	label := func(text string) func() {
		return func() {
			ui.Row(c).Fill().Center().Children(func() {
				ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(tk.Foreground)
			})
		}
	}
	// The frame shadcn puts around a group: a rounded, bordered box, which
	// clips the panes' corners.
	ui.Column(c).Width(420).Height(200).Radius(tk.Radius+4).Clip().
		Border(1, tk.Border).Children(func() {
		components.ResizableGroup(c, &percent, components.ResizableHorizontal, func() {
			components.ResizablePane(c, label("One"))
		}, func() {
			components.ResizableGroup(c, &inner, components.ResizableVertical, func() {
				components.ResizablePane(c, label("Two"))
			}, func() {
				components.ResizablePane(c, label("Three"))
			})
		})
	})
}

// Vertical is a single column split in two.
func Vertical(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Width(320).Height(180).Radius(tk.Radius+4).Clip().
		Border(1, tk.Border).Children(func() {
		components.ResizableGroup(c, &only, components.ResizableVertical, func() {
			components.ResizablePane(c, func() {
				ui.Row(c).Fill().Center().Children(func() {
					ui.Text(c, "Top").FontSize(14).TextColor(tk.Foreground)
				})
			})
		}, func() {
			components.ResizablePane(c, func() {
				ui.Row(c).Fill().Center().Children(func() {
					ui.Text(c, "Bottom").FontSize(14).TextColor(tk.Foreground)
				})
			})
		})
	})
}
