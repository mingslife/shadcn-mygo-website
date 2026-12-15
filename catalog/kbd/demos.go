package kbd

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Demo(c *ui.Context) {
	components.KbdGroup(c, "⌘", "K")
}

func InText(c *ui.Context) {
	tk := theme.TokensOf(c)
	ui.Row(c).Center().Gap(6).Children(func() {
		ui.Text(c, "Search with").FontSize(14).TextColor(tk.MutedForeground)
		components.Kbd(c, "⌘")
		components.Kbd(c, "K")
		ui.Text(c, "or press").FontSize(14).TextColor(tk.MutedForeground)
		components.Kbd(c, "Esc")
	})
}
