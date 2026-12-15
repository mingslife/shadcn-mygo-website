package combobox

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	open     bool
	language string
	state    = components.ComboboxState{Highlighted: -1}
)

var frameworks = []string{
	"Next.js", "SvelteKit", "Nuxt.js", "Remix", "Astro",
}

func Demo(c *ui.Context) {
	ui.Row(c).Padding(8).Children(func() {
		components.Combobox(c, &language, &open, &state, components.ComboboxProps{
			Options:     frameworks,
			Placeholder: "Select a framework",
			Title:       "Framework",
		})
	})
}
