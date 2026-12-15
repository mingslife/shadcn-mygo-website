package spinner

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

func Demo(c *ui.Context) {
	components.Spinner(c)
}

func Button(c *ui.Context) {
	tk := theme.TokensOf(c)
	row := components.StyleButton(c, ui.ButtonBase(c), "", components.ButtonProps{})
	row.Disabled(true).Opacity(0.5)
	row.Children(func() {
		components.Spinner(c).TextColor(tk.PrimaryForeground)
		ui.Text(c, "Loading").SingleLine()
	})
}
