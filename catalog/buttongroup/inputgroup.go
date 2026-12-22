package buttongroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	voice        bool
	groupMessage string
)

// InputGroup is the docs' pill composer: a round add button beside a
// fully-rounded input group whose voice addon toggles recording mode.
func InputGroup(c *ui.Context) {
	tk := theme.TokensOf(c)
	items := []components.ButtonGroupItem{{Kind: components.ButtonGroupGroupItem}, {Kind: components.ButtonGroupGroupItem}}
	components.ButtonGroup(c, components.ButtonGroupProps{Items: items}, func() {
		components.ButtonGroup(c, components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			components.Button(c, "", components.ButtonProps{Variant: components.ButtonOutline, Size: components.ButtonSizeIcon, Icon: plus, Title: "Add"}).Radius(999)
		})
		components.ButtonGroup(c, components.ButtonGroupProps{Items: []components.ButtonGroupItem{components.ButtonGroupButton(true)}}, func() {
			bg := ui.Transparent
			if tk.Dark {
				bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
			}
			row := ui.Row(c).Height(36).Center().Width(260).
				Radius(999).Border(1, tk.Input).Background(bg)
			var focused bool
			row.Children(func() {
				placeholder := "Send a message..."
				if voice {
					placeholder = "Record and send audio..."
				}
				field := ui.TextInputBase(c, &groupMessage).
					Height(34).PaddingX(12).FontSize(14).
					TextColor(tk.Foreground).Placeholder(placeholder).
					FocusRing(false).Grow(1).Disabled(voice)
				focused = field.Focused()
				addon := ui.ButtonBase(c).Size(24, 24).Center().Radius(999).
					Cursor(ui.CursorPointer).FocusRing(false).Background(ui.Transparent).
					Label("Voice Mode")
				if voice {
					if tk.Dark {
						addon.Background(theme.OKLCH(0.47, 0.157, 37.304))
					} else {
						addon.Background(theme.OKLCH(0.954, 0.038, 75.164))
					}
				} else if addon.Hovered() {
					addon.Background(tk.Muted)
				}
				addon.Children(func() {
					fg := tk.MutedForeground
					if voice {
						if tk.Dark {
							fg = theme.OKLCH(0.954, 0.038, 75.164)
						} else {
							fg = theme.OKLCH(0.553, 0.195, 38.402)
						}
					}
					ui.Icon(c, audioLines).FontSize(14).TextColor(fg)
				})
				if addon.Clicked() {
					voice = !voice
				}
				ui.Row(c).PaddingX(6).Children(func() {
					components.Tooltip(c, addon, "Voice Mode")
				})
			})
			if focused && !voice {
				row.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
			}
			// Nested groups keep their gap; the pill keeps its full radius.
			row.Radius(999)
		})
	})
}