package pagination

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var page = 2

func Demo(c *ui.Context) {
	ui.Column(c).Gap(8).Children(func() {
		components.Pagination(c, &page, 10, components.PaginationProps{})
		ui.Text(c, "Page "+itoa(page)+" of 10").FontSize(12).
			TextColor(theme.TokensOf(c).MutedForeground)
	})
}

// Short is a trail that fits, with every page shown.
func Short(c *ui.Context) {
	short := 2
	components.Pagination(c, &short, 4, components.PaginationProps{})
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}
