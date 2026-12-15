package buttongroup

import "github.com/egoist/mygo/ui"

// icon parses a 24×24 stroke SVG body, as lucide-static's shapes.
func icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	arrowLeft = icon(`<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>`)
	plus      = icon(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
	minus     = icon(`<path d="M5 12h14"/>`)
	more      = icon(`<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`)
)
