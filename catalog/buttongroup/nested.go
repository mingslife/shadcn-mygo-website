package buttongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var message = ui.NewSignal("")

var audioLines = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 10v3"/><path d="M6 6v11"/><path d="M10 3v18"/><path d="M14 8v7"/><path d="M18 5v13"/><path d="M22 10v3"/></svg>`))

func Nested() {
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroup(components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"})
		})
		components.ButtonGroup(components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			inputGroup()
		})
	})
}

// inputGroup mirrors shadcn's InputGroup: a bordered rounded-lg row holding
// a borderless input and an inline-end icon addon. The focus ring wraps the
// whole group, not the inner field.
func inputGroup() {
	tk := theme.TokensOf()
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	row := ui.Row().Style(s.Height(36), s.Align(s.Center), s.Justify(s.Center), s.Width(240), s.Radius(tk.Radius), s.BorderWidth(1), s.BorderColor(tk.Input), s.Background(bg))
	var focused bool
	row.Children(func() {
		// TextInputBase, not components/input: the field must carry no
		// border or ring of its own inside the group.
		field := ui.TextInputBase(message).
			Placeholder("Send a message...").Style(s.Height(34), s.Padding(0, 10, 0, 10), s.FontSize(14), s.TextColor(tk.Foreground), s.Grow(1)).FocusRing(false)
		_ = field
		addon := ui.Row().Style(s.Padding(0, 8, 0, 8)).Children(func() {
			ui.Icon(audioLines).Style(s.FontSize(16), s.TextColor(tk.MutedForeground))
		})
		components.Tooltip(addon, "Voice Mode")
	})
	if focused {
		row.Style(s.BorderWidth(1), s.BorderColor(tk.Ring)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: tk.Ring.Alpha(0.5)}))
	}
}
