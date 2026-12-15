package trace

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var (
	searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))
	docIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
	brainIcon  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5a3 3 0 1 0-5.997.125 4 4 0 0 0-2.526 5.77 4 4 0 0 0 .556 6.588A4 4 0 1 0 12 18Z"/><path d="M12 5a3 3 0 1 1 5.997.125 4 4 0 0 1 2.526 5.77 4 4 0 0 1-.556 6.588A4 4 0 1 1 12 18Z"/></svg>`))
	docsOpen   = true
)

// Demo is an agent run: settled steps, a collapsible group, one running.
func Demo(c *ui.Context) {
	ui.Column(c).Width(420).Children(func() {
		components.Trace(c, func() {
			components.TraceLine(c, searchIcon, "Searched the web", "240ms", components.TraceDone)
			components.TraceCollapsible(c, &docsOpen, docIcon, "Read 4 documents", "1.1s", components.TraceDone, func() {
				components.TraceLine(c, docIcon, "shadcn/ui docs", "320ms", components.TraceDone)
				components.TraceLine(c, docIcon, "MyGo reference", "280ms", components.TraceDone)
				components.TraceLine(c, docIcon, "Release notes", "190ms", components.TraceDone)
				components.TraceLine(c, docIcon, "Changelog", "310ms", components.TraceDone)
			})
			components.TraceLine(c, brainIcon, "Generating answer", "", components.TraceRunning)
			components.TraceLine(c, nil, "Cite sources", "", components.TracePending)
		})
	})
}
