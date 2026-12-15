package empty

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var folderIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/></svg>`))

func Demo(c *ui.Context) {
	components.Empty(c, components.EmptyProps{
		Icon:        folderIcon,
		Title:       "No projects yet",
		Description: "You haven't created any projects yet. Get started by creating your first project.",
	}, func() {
		components.Button(c, "Create project", components.ButtonProps{})
		components.Button(c, "Import project", components.ButtonProps{Variant: components.ButtonOutline})
	}).Width(420)
}
