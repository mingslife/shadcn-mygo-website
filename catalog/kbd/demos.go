package kbd

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

var query = ui.NewSignal("")

// caps draws the docs' two rows: the four modifiers, then Ctrl + B.
func caps() {
	tk := theme.TokensOf()
	ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(16)).Children(func() {
		components.KbdGroup(func() {
			for _, k := range []string{"⌘", "⇧", "⌥", "⌃"} {
				components.Kbd(k)
			}
		})
		components.KbdGroup(func() {
			components.Kbd("Ctrl")
			ui.Text("+").Style(s.FontSize(14), s.TextColor(tk.Foreground))
			components.Kbd("B")
		})
	})
}

func Demo() {
	caps()
}

func Group() {
	tk := theme.TokensOf()
	ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
		ui.Text("Use").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
		components.KbdGroup(func() {
			components.Kbd("Ctrl + B")
			components.Kbd("Ctrl + K")
		})
		ui.Text("to open the command palette").Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
	})
}

func Button() {
	btn := ui.ButtonBase().Label("Accept")
	components.StyleButton(btn, "", components.ButtonProps{Variant: components.ButtonOutline}).
		Style(s.PaddingEnd(8))
	btn.Children(func() {
		ui.Text("Accept").Style(s.SingleLine(true))
		components.Kbd("⏎").Style(s.Translate(2, 0))
	})
}

func Tooltip() {
	items := []components.ButtonGroupItem{components.ButtonGroupButton(true), components.ButtonGroupButton(true)}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		save := components.Button("Save", components.ButtonProps{Variant: components.ButtonOutline})
		components.ButtonGroupStyleItem(save, 0, components.ButtonGroupHorizontal, items)
		components.TooltipWith(save, func() {
			ui.Text("Save Changes").Style(s.SingleLine(true))
			components.KbdWith("S", components.KbdProps{InTooltip: true})
		})
		print := components.Button("Print", components.ButtonProps{Variant: components.ButtonOutline})
		components.ButtonGroupStyleItem(print, 1, components.ButtonGroupHorizontal, items)
		components.TooltipWith(print, func() {
			ui.Text("Print Document").Style(s.SingleLine(true))
			components.KbdGroup(func() {
				components.KbdWith("Ctrl", components.KbdProps{InTooltip: true})
				components.KbdWith("P", components.KbdProps{InTooltip: true})
			})
		})
	})
}

func InputGroup() {
	components.InputGroup(query, components.InputGroupProps{
		Width:       320,
		Placeholder: "Search...",
		Start:       func() { components.InputGroupIcon(searchIcon) },
		End: func() {
			components.KbdGroup(func() {
				components.Kbd("⌘")
				components.Kbd("K")
			})
		},
	})
}

func RTL() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		components.DirectionProvider(components.DirectionRightToLeft, func() {
			caps()
		})
	})
}
