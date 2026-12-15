package selectui

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var fruit, placeholder string

func Demo(c *ui.Context) {
	components.Select(c, &fruit, components.SelectProps{
		Options:     []string{"Apple", "Banana", "Blueberry", "Grapes", "Pineapple"},
		Placeholder: "Select a fruit",
		Width:       200,
		Title:       "Fruit",
	})
}

func Scrollable(c *ui.Context) {
	components.Select(c, &placeholder, components.SelectProps{
		Options:     []string{"UTC", "EST", "CST", "MST", "PST", "GMT", "CET", "JST", "IST", "AEST"},
		Placeholder: "Select a timezone",
		Width:       200,
		Title:       "Timezone",
	})
}
