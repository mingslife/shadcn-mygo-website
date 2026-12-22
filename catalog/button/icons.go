package button

import "github.com/egoist/mygo/ui"

// icon parses a 24×24 stroke SVG body, as lucide-static's shapes.
func icon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	arrowUp             = icon(`<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>`)
	circleFadingArrowUp = icon(`<path d="M12 2a10 10 0 0 1 7.38 16.75"/><path d="m16 12-4-4-4 4"/><path d="M12 16V8"/><path d="M2.5 8.875a10 10 0 0 0-.5 3"/><path d="M2.83 16a10 10 0 0 0 2.43 3.4"/><path d="M4.636 5.235a10 10 0 0 1 .891-.857"/><path d="M8.644 21.42a10 10 0 0 0 7.631-.38"/>`)
	gitBranch           = icon(`<line x1="6" x2="6" y1="3" y2="15"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>`)
	gitFork             = icon(`<circle cx="12" cy="18" r="3"/><circle cx="6" cy="6" r="3"/><circle cx="18" cy="6" r="3"/><path d="M18 9v2c0 .6-.4 1-1 1H7c-.6 0-1-.4-1-1V9"/><path d="M12 12v3"/>`)
	arrowUpRight        = icon(`<path d="M7 7h10v10"/><path d="M7 17 17 7"/>`)
	arrowLeft           = icon(`<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>`)
	plus                = icon(`<path d="M5 12h14"/><path d="M12 5v14"/>`)
)
