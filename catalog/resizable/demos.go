package resizable

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	resize "github.com/mingslife/shadcn-mygo/components/resizable"
	"github.com/mingslife/shadcn-mygo/theme"
)

func frame() ui.Element {
	tk := theme.TokensOf()
	return ui.Column().Style(s.Width(func() s.Length {
		w := ui.Current().Size().Get().Width
		return s.Px(min(384, max(1, w-40)))
	}), s.Height(200), s.Radius(tk.Radius+4), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(tk.Border))
}

func label(text string) func() {
	return func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(text).Style(s.FontSize(14), s.FontWeight(600), s.TextColor(theme.TokensOf().Foreground))
		})
	}
}

func nested(labels [3]string) {
	nestedWith(labels, ui.NewSignal(float32(50)), ui.NewSignal(float32(25)))
}

func nestedWith(labels [3]string, outer, inner *ui.Signal[float32]) {
	box := frame()
	box.Children(func() {
		resize.GroupWithHandle(outer, resize.Horizontal, func() {
			resize.Pane(label(labels[0]))
		}, func() {
			resize.GroupWithHandle(inner, resize.Vertical, func() {
				resize.Pane(label(labels[1]))
			}, func() {
				resize.Pane(label(labels[2]))
			})
		})
	})
}

// Demo is the docs' 50/50 horizontal split with a 25/75 nested split.
func Demo() {
	nested([3]string{"One", "Two", "Three"})
}

// Vertical is the docs' 25/75 split without a visible grip.
func Vertical() {
	box := frame()
	share := ui.NewSignal(float32(25))
	box.Children(func() {
		resize.Group(share, resize.Vertical, func() {
			resize.Pane(label("Header"))
		}, func() {
			resize.Pane(label("Content"))
		})
	})
}

// Handle shows a 25/75 horizontal split with a grip.
func Handle() {
	box := frame()
	share := ui.NewSignal(float32(25))
	box.Children(func() {
		resize.GroupWithHandle(share, resize.Horizontal, func() {
			resize.Pane(label("Sidebar"))
		}, func() {
			resize.Pane(label("Content"))
		})
	})
}

// RTL switches both labels and direction while preserving the panel sizes.
func RTL() {
	languages := []string{"English", "Arabic (العربية)", "Hebrew (עברית)"}
	page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
	selected := ui.NewSignal(languages[1])
	outer, inner := ui.NewSignal(float32(50)), ui.NewSignal(float32(25))
	page.Children(func() {
		tk := theme.TokensOf()
		ui.Row().Direction(ui.LeftToRight).Style(s.Height(64), s.NoShrink(true), s.Width(s.Fill), s.Padding(0, 16, 0, 16), s.Align(s.Center), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 1, 0)).
			Children(func() {
				components.Select(selected, components.SelectProps{Options: languages, Width: 144, Title: "Language"})
			})
		ui.Dynamic(func() {
			labels := [3]string{"One", "Two", "Three"}
			dir := ui.LeftToRight
			switch selected.Get() {
			case languages[1]:
				labels = [3]string{"واحد", "اثنان", "ثلاثة"}
				dir = ui.RightToLeft
			case languages[2]:
				labels = [3]string{"אחד", "שניים", "שלושה"}
				dir = ui.RightToLeft
			}
			// A nested Dynamic keeps the direction read out of this one: setting
			// the direction wakes readers of c.Direction, which would rebuild it.
			components.DirectionProvider(dir, func() {
				ui.Dynamic(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() { nestedWith(labels, outer, inner) })
				})
			}).Style(s.Width(s.Fill)).Style(s.Grow(1))
		})
	})
}
