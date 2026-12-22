package questionnaire

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
)

func init() {
	for _, name := range []string{"demo", "multiple", "freeform", "skip", "shortcuts", "validation", "controlled", "resume", "conditional", "navigation-state", "progress", "animated", "card", "dialog"} {
		name := name
		registry.Add("questionnaire/"+name, func(c *ui.Context) { render(c, name) })
	}
}
