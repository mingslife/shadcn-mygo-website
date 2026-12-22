package resizable

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	resize "github.com/mingslife/shadcn-mygo/components/resizable"
	"github.com/mingslife/shadcn-mygo/theme"
)

func frame(c *ui.Context) ui.Element {
	tk := theme.TokensOf(c)
	w, _ := c.Size()
	return ui.Column(c).Width(min(384, max(1, w-40))).Height(200).
		Radius(tk.Radius+4).Clip().Border(1, tk.Border)
}

func label(c *ui.Context, text string) func() {
	return func() {
		ui.Row(c).Fill().Center().Children(func() {
			ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(theme.TokensOf(c).Foreground)
		})
	}
}

func nested(c *ui.Context, labels [3]string) {
	box := frame(c)
	outer := ui.Local(box, "outer", func() float32 { return 50 })
	inner := ui.Local(box, "inner", func() float32 { return 25 })
	box.Children(func() {
		resize.GroupWithHandle(c, outer, resize.Horizontal, func() {
			resize.Pane(c, label(c, labels[0]))
		}, func() {
			resize.GroupWithHandle(c, inner, resize.Vertical, func() {
				resize.Pane(c, label(c, labels[1]))
			}, func() {
				resize.Pane(c, label(c, labels[2]))
			})
		})
	})
}

// Demo is the docs' 50/50 horizontal split with a 25/75 nested split.
func Demo(c *ui.Context) {
	nested(c, [3]string{"One", "Two", "Three"})
}

// Vertical is the docs' 25/75 split without a visible grip.
func Vertical(c *ui.Context) {
	box := frame(c)
	share := ui.Local(box, "share", func() float32 { return 25 })
	box.Children(func() {
		resize.Group(c, share, resize.Vertical, func() {
			resize.Pane(c, label(c, "Header"))
		}, func() {
			resize.Pane(c, label(c, "Content"))
		})
	})
}

// Handle shows a 25/75 horizontal split with a grip.
func Handle(c *ui.Context) {
	box := frame(c)
	share := ui.Local(box, "share", func() float32 { return 25 })
	box.Children(func() {
		resize.GroupWithHandle(c, share, resize.Horizontal, func() {
			resize.Pane(c, label(c, "Sidebar"))
		}, func() {
			resize.Pane(c, label(c, "Content"))
		})
	})
}

// RTL switches both labels and direction while preserving the panel sizes.
func RTL(c *ui.Context) {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column(c).Fill()
	selected := ui.Local(page, "language", func() string { return languages[1] })
	page.Children(func() {
		tk := theme.TokensOf(c)
		ui.Row(c).Direction(ui.LeftToRight).Height(64).Shrink(0).FillWidth().
			PaddingX(16).AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border).
			Children(func() {
				components.Select(c, selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		labels := [3]string{"One", "Two", "Three"}
		dir := ui.LeftToRight
		switch *selected {
		case languages[1]:
			labels = [3]string{"واحد", "اثنان", "ثلاثة"}
			dir = ui.RightToLeft
		case languages[2]:
			labels = [3]string{"אחד", "שניים", "שלושה"}
			dir = ui.RightToLeft
		}
		components.DirectionProvider(c, dir, func() {
			ui.Column(c).Fill().Center().Children(func() { nested(c, labels) })
		}).FillWidth().Grow(1)
	})
}
