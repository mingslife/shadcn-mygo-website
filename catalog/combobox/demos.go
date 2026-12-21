package combobox

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var frameworks = []string{"Next.js", "SvelteKit", "Nuxt.js", "Remix", "Astro"}

var globeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/></svg>`))

// per-demo state, keyed by a distinct open flag each.
type box struct {
	open  bool
	value string
	s     components.ComboboxState
}

func newBox() *box { return &box{s: components.ComboboxState{Highlighted: -1}} }

var (
	demo     = newBox()
	basic    = newBox()
	clearBox = &box{value: "Next.js", s: components.ComboboxState{Highlighted: -1, Query: "Next.js"}}
	invalidB = newBox()
	disabled = newBox()
	autoHi   = newBox()
	popupBox = &box{value: "Select country", s: components.ComboboxState{Highlighted: -1}}
	inputGrp = newBox()
	rtlBox   = newBox()
	customB  = newBox()

	multiOpen  bool
	multiState = components.ComboboxState{Highlighted: -1}
	multiSel   = []string{"Next.js"}

	groupsBox = newBox()
)

var timezones = []components.ComboboxGroup{
	{Label: "Americas", Options: []string{
		"(GMT-5) New York", "(GMT-8) Los Angeles", "(GMT-6) Chicago",
		"(GMT-5) Toronto", "(GMT-8) Vancouver", "(GMT-3) São Paulo",
	}},
	{Label: "Europe", Options: []string{
		"(GMT+0) London", "(GMT+1) Paris", "(GMT+1) Berlin",
		"(GMT+1) Rome", "(GMT+1) Madrid", "(GMT+1) Amsterdam",
	}},
	{Label: "Asia/Pacific", Options: []string{
		"(GMT+9) Tokyo", "(GMT+8) Shanghai", "(GMT+8) Singapore",
		"(GMT+4) Dubai", "(GMT+11) Sydney", "(GMT+9) Seoul",
	}},
}

var countries = []struct{ label, continent, code string }{
	{"Argentina", "South America", "ar"},
	{"Australia", "Oceania", "au"},
	{"Brazil", "South America", "br"},
	{"Canada", "North America", "ca"},
	{"China", "Asia", "cn"},
	{"Colombia", "South America", "co"},
	{"Egypt", "Africa", "eg"},
	{"France", "Europe", "fr"},
	{"Germany", "Europe", "de"},
	{"Italy", "Europe", "it"},
	{"Japan", "Asia", "jp"},
	{"Kenya", "Africa", "ke"},
	{"Mexico", "North America", "mx"},
	{"New Zealand", "Oceania", "nz"},
	{"Nigeria", "Africa", "ng"},
	{"South Africa", "Africa", "za"},
	{"South Korea", "Asia", "kr"},
	{"United Kingdom", "Europe", "gb"},
	{"United States", "North America", "us"},
}

func countryLabels() []string {
	out := make([]string, len(countries))
	for i, c := range countries {
		out[i] = c.label
	}
	return out
}

// popupOptions leads with the empty choice, as countries[0] in the docs.
func popupOptions() []string {
	return append([]string{"Select country"}, countryLabels()...)
}

// top pins the demo near the top so the list opens into view.
func top(c *ui.Context, content func()) {
	ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Start).PaddingTop(40).Children(content)
}

func frameworkBox(c *ui.Context, b *box, p components.ComboboxProps) {
	p.Options = frameworks
	if p.Placeholder == "" {
		p.Placeholder = "Select a framework"
	}
	if p.Title == "" {
		p.Title = "Framework"
	}
	components.Combobox(c, &b.value, &b.open, &b.s, p)
}

// Demo is the basic framework combobox, as the hero.
func Demo(c *ui.Context) {
	top(c, func() { frameworkBox(c, demo, components.ComboboxProps{}) })
}

// Basic is the same simple combobox.
func Basic(c *ui.Context) {
	top(c, func() { frameworkBox(c, basic, components.ComboboxProps{}) })
}

// Multiple picks several frameworks as removable chips.
func Multiple(c *ui.Context) {
	top(c, func() {
		components.ComboboxMultiple(c, &multiSel, &multiOpen, &multiState, components.ComboboxProps{
			Options: frameworks, Title: "Frameworks",
			AutoHighlight: true,
		})
	})
}

// Clear shows the × that empties a chosen framework.
func Clear(c *ui.Context) {
	top(c, func() { frameworkBox(c, clearBox, components.ComboboxProps{ShowClear: true}) })
}

// Groups lists timezones under labelled regions with separators.
func Groups(c *ui.Context) {
	top(c, func() {
		components.Combobox(c, &groupsBox.value, &groupsBox.open, &groupsBox.s, components.ComboboxProps{
			Groups: timezones, Placeholder: "Select a timezone", Empty: "No timezones found.",
			Width: 240, Title: "Timezone",
		})
	})
}

// Custom renders each country with its continent and code beneath.
func Custom(c *ui.Context) {
	tk := theme.TokensOf(c)
	top(c, func() {
		components.Combobox(c, &customB.value, &customB.open, &customB.s, components.ComboboxProps{
			Options: countryLabels(), Placeholder: "Search countries...", Empty: "No countries found.",
			Width: 256, Title: "Country",
			Item: func(c *ui.Context, label string) {
				for _, co := range countries {
					if co.label != label {
						continue
					}
					ui.Column(c).Gap(1).Children(func() {
						ui.Text(c, co.label).SingleLine().FontSize(14).FontWeight(500).TextColor(tk.Foreground)
						ui.Text(c, co.continent+" ("+co.code+")").SingleLine().FontSize(12).TextColor(tk.MutedForeground)
					})
				}
			},
		})
	})
}

// Invalid rings the field with the destructive color.
func Invalid(c *ui.Context) {
	top(c, func() { frameworkBox(c, invalidB, components.ComboboxProps{Invalid: true}) })
}

// Disabled fades the field and stops it responding.
func Disabled(c *ui.Context) {
	top(c, func() { frameworkBox(c, disabled, components.ComboboxProps{Disabled: true}) })
}

// AutoHighlight highlights the first match as the query filters.
func AutoHighlight(c *ui.Context) {
	top(c, func() { frameworkBox(c, autoHi, components.ComboboxProps{AutoHighlight: true}) })
}

// Popup triggers the list from an outline button; the search field lives
// inside the panel. "Select country" is itself the first, default option.
func Popup(c *ui.Context) {
	top(c, func() {
		components.Combobox(c, &popupBox.value, &popupBox.open, &popupBox.s, components.ComboboxProps{
			Options: popupOptions(), Placeholder: "Search", Empty: "No items found.",
			Width: 256, Title: "Country", Popup: true,
		})
	})
}

// InputGroup adds a globe addon inside the timezone field.
func InputGroup(c *ui.Context) {
	top(c, func() {
		components.Combobox(c, &inputGrp.value, &inputGrp.open, &inputGrp.s, components.ComboboxProps{
			Groups: timezones, Placeholder: "Select a timezone", Empty: "No timezones found.",
			Width: 240, Title: "Timezone", Addon: globeIcon,
		})
	})
}

var rtlCategories = []string{"تصميم", "تطوير", "تسويق", "مبيعات", "دعم"}

// RTL lays the combobox out right to left with Arabic categories.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		top(c, func() {
			components.Combobox(c, &rtlBox.value, &rtlBox.open, &rtlBox.s, components.ComboboxProps{
				Options: rtlCategories, Placeholder: "اختر فئة", Empty: "لا توجد عناصر.",
				Title: "فئة",
			})
		})
	})
}
