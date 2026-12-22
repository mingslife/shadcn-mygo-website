package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var message string

var audioLines = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 10v3"/><path d="M6 6v11"/><path d="M10 3v18"/><path d="M14 8v7"/><path d="M18 5v13"/><path d="M22 10v3"/></svg>`))

func Nested(c *ui.Context) {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroup(c, components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"})
		})
		components.ButtonGroup(c, components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			inputGroup(c)
		})
	})
}

// inputGroup mirrors shadcn's InputGroup: a bordered rounded-lg row holding
// a borderless input and an inline-end icon addon. The focus ring wraps the
// whole group, not the inner field.
func inputGroup(c *ui.Context) {
	tk := theme.TokensOf(c)
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	row := ui.Row(c).Height(36).Center().Width(240).
		Radius(tk.Radius).Border(1, tk.Input).Background(bg)
	var focused bool
	row.Children(func() {
		// TextInputBase, not components/input: the field must carry no
		// border or ring of its own inside the group.
		field := ui.TextInputBase(c, &message).
			Height(34).PaddingX(10).FontSize(14).
			TextColor(tk.Foreground).Placeholder("Send a message...").
			FocusRing(false).Grow(1)
		focused = field.Focused()
		addon := ui.Row(c).PaddingX(8).Children(func() {
			ui.Icon(c, audioLines).FontSize(16).TextColor(tk.MutedForeground)
		})
		components.Tooltip(c, addon, "Voice Mode")
	})
	if focused {
		row.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}
}
