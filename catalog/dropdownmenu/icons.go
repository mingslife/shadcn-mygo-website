package dropdownmenu

import "github.com/egoist/mygo/ui"

func glyph(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	user       = glyph(`<path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>`)
	card       = glyph(`<rect width="20" height="14" x="2" y="5" rx="2"/><path d="M2 10h20"/>`)
	settings   = glyph(`<path d="m9 3-1 3-3 1v3l-2 2 2 2v3l3 1 1 3h6l1-3 3-1v-3l2-2-2-2V7l-3-1-1-3z"/><circle cx="12" cy="12" r="3"/>`)
	logout     = glyph(`<path d="M10 17l5-5-5-5m5 5H3m9-9h7a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-7"/>`)
	edit       = glyph(`<path d="m14 6 4 4M4 20l5-1L21 7a2.8 2.8 0 0 0-4-4L5 15z"/>`)
	share      = glyph(`<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="m8.6 10.5 6.8-4m-6.8 7 6.8 4"/>`)
	trash      = glyph(`<path d="M3 6h18m-2 0v14a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1V6m4 0V3h6v3m-5 4v7m4-7v7"/>`)
	mail       = glyph(`<rect x="2" y="4" width="20" height="16" rx="2"/><path d="m2 6 10 7L22 6"/>`)
	message    = glyph(`<path d="M21 11.5a8.5 8.5 0 0 1-8.5 8.5 9 9 0 0 1-4-.9L3 21l1.9-5.5a9 9 0 0 1-.9-4A8.5 8.5 0 1 1 21 11.5Z"/>`)
	bell       = glyph(`<path d="M18 8a6 6 0 1 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9m-8 12a2 2 0 0 0 4 0"/>`)
	wallet     = glyph(`<path d="M20 8V6a2 2 0 0 0-2-2H5a3 3 0 0 0 0 6h15a2 2 0 0 1 2 2v2a2 2 0 0 1-2 2h-4a2 2 0 0 1 0-4h6m-2 4v2a2 2 0 0 1-2 2H5a3 3 0 0 1-3-3V7"/>`)
	bank       = glyph(`<path d="M3 21h18M3 8l9-5 9 5v2H3zm3 6v4m4-4v4m4-4v4m4-4v4"/>`)
	badge      = glyph(`<circle cx="12" cy="12" r="9"/><path d="m8 12 3 3 5-6"/>`)
	file       = glyph(`<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zm0 0v6h6"/>`)
	code       = glyph(`<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zm0 0v6h6M10 11l-2 3 2 3m4-6 2 3-2 3"/>`)
	folder     = glyph(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`)
	folderOpen = glyph(`<path d="M3 18V7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v2m-18 7 2-7h17l-2 7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>`)
	more       = glyph(`<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`)
	save       = glyph(`<path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h12l4 4v12a2 2 0 0 1-2 2ZM7 3v6h10V3M7 21v-8h10v8"/>`)
	download   = glyph(`<path d="M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4"/>`)
	eye        = glyph(`<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/>`)
	layout     = glyph(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 15h18"/>`)
	palette    = glyph(`<path d="M12 3a9 9 0 1 0 0 18h1a2 2 0 0 0 1.5-3.3 1 1 0 0 1 .8-1.7H17a4 4 0 0 0 4-4 9 9 0 0 0-9-9Z"/><path d="M7.5 12h.01M10 8h.01M14 7.5h.01M17 11h.01"/>`)
	sun        = glyph(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1 1m12 12 1 1M5 19l1-1M18 6l1-1"/>`)
	moon       = glyph(`<path d="M20.9 13A9 9 0 0 1 11 3.1 9 9 0 1 0 20.9 13Z"/>`)
	monitor    = glyph(`<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M12 17v4m-4 0h8"/>`)
	keyboard   = glyph(`<rect x="2" y="5" width="20" height="14" rx="2"/><path d="M6 9h.01M10 9h.01M14 9h.01M18 9h.01M6 13h.01M10 13h.01M14 13h.01M18 13h.01M8 16h8"/>`)
	language   = glyph(`<path d="M3 5h12m-6-3v3m3 0c0 5-4 8-8 10m2-7c1 3 4 6 7 7m0 6 4-9 4 9m-7-2h6"/>`)
	shield     = glyph(`<path d="M12 22S4 18 4 12V5l8-3 8 3v7c0 6-8 10-8 10Z"/>`)
	help       = glyph(`<circle cx="12" cy="12" r="9"/><path d="M9 9a3 3 0 0 1 6 0c0 2-3 2-3 4m0 3h.01"/>`)
	textFile   = glyph(`<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zm0 0v6h6m-12 4h8m-8 4h8"/>`)
)
