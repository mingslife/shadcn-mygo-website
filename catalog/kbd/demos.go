package kbd

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

var query string

// caps draws the docs' two rows: the four modifiers, then Ctrl + B.
func caps(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Column(c).Center().Gap(16).Children(func() {
		components.KbdGroup(c, func() {
			for _, k := range []string{"⌘", "⇧", "⌥", "⌃"} {
				components.Kbd(c, k)
			}
		})
		components.KbdGroup(c, func() {
			components.Kbd(c, "Ctrl")
			ui.Text(c, "+").FontSize(14).TextColor(tk.Foreground)
			components.Kbd(c, "B")
		})
	})
}

func Demo(c *ui.Context) {
	caps(c)
}

func Group(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Row(c).Center().Gap(6).Children(func() {
		ui.Text(c, "Use").FontSize(14).TextColor(tk.MutedForeground)
		components.KbdGroup(c, func() {
			components.Kbd(c, "Ctrl + B")
			components.Kbd(c, "Ctrl + K")
		})
		ui.Text(c, "to open the command palette").FontSize(14).TextColor(tk.MutedForeground)
	})
}

func Button(c *ui.Context) {
	tk := theme.TokensOf(c)
	// An outline button with a key cap at its end, as <Button>Accept <Kbd>⏎</Kbd>.
	btn := ui.Row(c).Height(32).Center().Gap(6).PaddingX(10).Radius(tk.Radius-2).
		Border(1, tk.Border).Cursor(ui.CursorPointer).Shrink(0).Focusable()
	if btn.Hovered() {
		btn.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
	}
	btn.Children(func() {
		ui.Text(c, "Accept").FontSize(14).FontWeight(500).TextColor(tk.Foreground)
		components.Kbd(c, "⏎")
	})
}

func Tooltip(c *ui.Context) {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		save := components.Button(c, "Save", components.ButtonProps{Variant: components.ButtonOutline})
		components.ButtonGroupStyleItem(c, save, 0, components.ButtonGroupHorizontal, items)
		components.TooltipWith(c, save, func() {
			ui.Text(c, "Save Changes").SingleLine()
			components.KbdWith(c, "S", components.KbdProps{InTooltip: true})
		})
		print := components.Button(c, "Print", components.ButtonProps{Variant: components.ButtonOutline})
		components.ButtonGroupStyleItem(c, print, 1, components.ButtonGroupHorizontal, items)
		components.TooltipWith(c, print, func() {
			ui.Text(c, "Print Document").SingleLine()
			components.KbdGroup(c, func() {
				components.KbdWith(c, "Ctrl", components.KbdProps{InTooltip: true})
				components.KbdWith(c, "P", components.KbdProps{InTooltip: true})
			})
		})
	})
}

func InputGroup(c *ui.Context) {
	components.InputGroup(c, &query, components.InputGroupProps{
		Width:       320,
		Placeholder: "Search...",
		Start:       func() { components.InputGroupIcon(c, searchIcon) },
		End: func() {
			components.KbdGroup(c, func() {
				components.Kbd(c, "⌘")
				components.Kbd(c, "K")
			})
		},
	})
}

func RTL(c *ui.Context) {
	ui.Column(c).Fill().Center().Children(func() {
		components.DirectionProvider(c, components.DirectionRightToLeft, func() {
			caps(c)
		})
	})
}
