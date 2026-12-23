package buttongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	voice        = ui.NewSignal(false)
	groupMessage = ui.NewSignal("")
)

// InputGroup is the docs' pill composer: a round add button beside a
// fully-rounded input group whose voice addon toggles recording mode.
func InputGroup() {
	tk := theme.TokensOf()
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	components.ButtonGroup(components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroup(components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button("", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"}).Style(s.Radius(999))
		})
		components.ButtonGroup(components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return theme.Over(t.Background, t.Input.Alpha(0.3))
				}
				return s.Transparent
			})
			ring := s.FocusWithin(s.BorderColor(tk.Ring), s.Shadow(s.BoxShadow{Spread: 3, Color: tk.Ring.Alpha(0.5)}))
			row := ui.Row().Style(s.Height(36), s.Align(s.Center), s.Justify(s.Center), s.Width(260), s.Radius(999), s.BorderWidth(1), s.BorderColor(tk.Input), s.Background(bg), ring)
			row.Children(func() {
				placeholder := "Send a message..."
				if voice.Peek() {
					placeholder = "Record and send audio..."
				}
				field := ui.TextInputBase(groupMessage).
					Placeholder(placeholder).Style(s.Height(34), s.Padding(0, 12, 0, 12), s.FontSize(14), s.TextColor(tk.Foreground), s.Grow(1)).FocusRing(false)
				_ = field
				addon := ui.ButtonBase().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Cursor(s.CursorPointer), s.Background(s.Transparent)).FocusRing(false).
					Label("Voice Mode")
				addon.Style(s.Background(func() s.Color {
					if voice.Get() {
						return theme.Adaptive(func(t *theme.Tokens) s.Color {
							if t.Dark {
								return theme.OKLCH(0.47, 0.157, 37.304)
							}
							return theme.OKLCH(0.954, 0.038, 75.164)
						})
					}
					return s.Transparent
				}), s.Hover(s.Background(tk.Muted)))
				addon.Children(func() {
					fg := func() s.Color {
						if voice.Get() {
							return theme.Adaptive(func(t *theme.Tokens) s.Color {
								if t.Dark {
									return theme.OKLCH(0.954, 0.038, 75.164)
								}
								return theme.OKLCH(0.553, 0.195, 38.402)
							})
						}
						return tk.MutedForeground
					}
					ui.Icon(audioLines).Style(s.FontSize(14), s.TextColor(fg))
				})
				addon.OnClick(func() {
					voice.Set(!voice.Peek())
				})
				ui.Row().Style(s.Padding(0, 6, 0, 6)).Children(func() {
					components.Tooltip(addon, "Voice Mode")
				})
			})
		})
	})
}
