package toggle

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var bold, italic bool

var boldIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8"/></svg>`))

var italicIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="19" x2="10" y1="4" y2="4"/><line x1="14" x2="5" y1="20" y2="20"/><line x1="15" x2="9" y1="4" y2="20"/></svg>`))

func Demo(c *ui.Context) {
	components.Toggle(c, &bold, "", components.ToggleProps{Icon: boldIcon, Title: "Toggle bold"})
}

func Outline(c *ui.Context) {
	ui.Row(c).Gap(8).Children(func() {
		components.Toggle(c, &bold, "Bold", components.ToggleProps{Variant: components.ToggleOutline, Icon: boldIcon, Title: "Bold"})
		components.Toggle(c, &italic, "Italic", components.ToggleProps{Variant: components.ToggleOutline, Icon: italicIcon, Title: "Italic"})
	})
}
