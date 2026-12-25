package combobox

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

var frameworks = []string{"Next.js", "SvelteKit", "Nuxt.js", "Remix", "Astro"}

var globeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/></svg>`))

// per-demo state, keyed by a distinct open flag each.
type box struct {
	open  *ui.Signal[bool]
	value *ui.Signal[string]
	s     *components.ComboboxState
}

func newBox() *box {
	return &box{open: ui.NewSignal(false), value: ui.NewSignal(""), s: components.ComboboxNewState()}
}

func newBoxWith(value string) *box {
	b := newBox()
	b.value.Set(value)
	b.s.Query.Set(value)
	return b
}

var (
	demo     = newBox()
	basic    = newBox()
	clearBox = newBoxWith("Next.js")
	invalidB = newBox()
	disabled = newBox()
	autoHi   = newBox()
	popupBox = newBoxWith("Select country")
	inputGrp = newBox()
	rtlBox   = newBox()
	customB  = newBox()

	multiOpen  = ui.NewSignal(false)
	multiState = components.ComboboxNewState()
	multiSel   = ui.NewSignalFunc([]string{"Next.js"}, slices.Equal)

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

var countries = []string{
	"Argentina", "Australia", "Brazil", "Canada", "China", "Colombia",
	"Egypt", "France", "Germany", "Italy", "Japan", "Kenya", "Mexico",
	"New Zealand", "Nigeria", "South Africa", "South Korea", "United Kingdom",
	"United States",
}

var countryDetails = map[string]struct{ continent, code string }{
	"Argentina":      {"South America", "ar"},
	"Australia":      {"Oceania", "au"},
	"Brazil":         {"South America", "br"},
	"Canada":         {"North America", "ca"},
	"China":          {"Asia", "cn"},
	"Colombia":       {"South America", "co"},
	"Egypt":          {"Africa", "eg"},
	"France":         {"Europe", "fr"},
	"Germany":        {"Europe", "de"},
	"Italy":          {"Europe", "it"},
	"Japan":          {"Asia", "jp"},
	"Kenya":          {"Africa", "ke"},
	"Mexico":         {"North America", "mx"},
	"New Zealand":    {"Oceania", "nz"},
	"Nigeria":        {"Africa", "ng"},
	"South Africa":   {"Africa", "za"},
	"South Korea":    {"Asia", "kr"},
	"United Kingdom": {"Europe", "gb"},
	"United States":  {"North America", "us"},
}

// popupOptions leads with the empty choice, as countries[0] in the docs.
func popupOptions() []string {
	return append([]string{"Select country"}, countries...)
}

// top pins the demo near the top so the list opens into view.
func top(content func()) {
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Start), style.Padding(40, 0, 0, 0)).Children(content)
}

func frameworkBox(b *box, p components.ComboboxProps) {
	p.Options = frameworks
	if p.Placeholder == "" {
		p.Placeholder = "Select a framework"
	}
	if p.Title == "" {
		p.Title = "Framework"
	}
	if p.Width == 0 {
		p.Width = 215
	}
	components.Combobox(b.value, b.open, b.s, p)
}

// Demo is the basic framework combobox, as the hero.
func Demo() {
	top(func() { frameworkBox(demo, components.ComboboxProps{}) })
}

// Basic is the same simple combobox.
func Basic() {
	top(func() { frameworkBox(basic, components.ComboboxProps{}) })
}

// Multiple picks several frameworks as removable chips.
func Multiple() {
	top(func() {
		components.ComboboxMultiple(multiSel, multiOpen, multiState, components.ComboboxProps{
			Options: frameworks, Title: "Frameworks",
			AutoHighlight: true,
		})
	})
}

// Clear shows the × that empties a chosen framework.
func Clear() {
	top(func() { frameworkBox(clearBox, components.ComboboxProps{ShowClear: true}) })
}

// Groups lists timezones under labelled regions with separators.
func Groups() {
	top(func() {
		components.Combobox(groupsBox.value, groupsBox.open, groupsBox.s, components.ComboboxProps{
			Groups: timezones, Placeholder: "Select a timezone", Empty: "No timezones found.",
			Width: 215, Title: "Timezone",
		})
	})
}

// Custom renders each country with its continent and code beneath.
func Custom() {
	tk := theme.TokensOf()
	top(func() {
		components.Combobox(customB.value, customB.open, customB.s, components.ComboboxProps{
			Options: countries, Placeholder: "Search countries...", Empty: "No countries found.",
			Width: 256, Title: "Country",
			Item: func(label string) {
				if co, ok := countryDetails[label]; ok {
					ui.Column().Style(style.Gap(1)).Children(func() {
						ui.Text(label).Style(style.SingleLine(true), style.FontSize(14), style.FontWeight(500), style.TextColor(tk.Foreground))
						ui.Text(co.continent+" ("+co.code+")").Style(style.SingleLine(true), style.FontSize(12), style.TextColor(tk.MutedForeground))
					})
				}
			},
		})
	})
}

// Invalid rings the field with the destructive color.
func Invalid() {
	top(func() { frameworkBox(invalidB, components.ComboboxProps{Invalid: true}) })
}

// Disabled fades the field and stops it responding.
func Disabled() {
	top(func() { frameworkBox(disabled, components.ComboboxProps{Disabled: true}) })
}

// AutoHighlight highlights the first match as the query filters.
func AutoHighlight() {
	top(func() { frameworkBox(autoHi, components.ComboboxProps{AutoHighlight: true}) })
}

// Popup triggers the list from an outline button; the search field lives
// inside the panel. "Select country" is itself the first, default option.
func Popup() {
	top(func() {
		components.Combobox(popupBox.value, popupBox.open, popupBox.s, components.ComboboxProps{
			Options: popupOptions(), Placeholder: "Search", Empty: "No items found.",
			Width: 256, Title: "Country", Popup: true,
		})
	})
}

// InputGroup adds a globe addon inside the timezone field.
func InputGroup() {
	top(func() {
		components.Combobox(inputGrp.value, inputGrp.open, inputGrp.s, components.ComboboxProps{
			Groups: timezones, Placeholder: "Select a timezone", Empty: "No timezones found.",
			Width: 235, Title: "Timezone", Addon: globeIcon,
		})
	})
}

var rtlCategories = []string{"تصميم", "تطوير", "تسويق", "مبيعات", "دعم"}

// RTL lays the combobox out right to left with Arabic categories.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		top(func() {
			components.Combobox(rtlBox.value, rtlBox.open, rtlBox.s, components.ComboboxProps{
				Options: rtlCategories, Placeholder: "اختر فئة", Empty: "لا توجد عناصر.",
				Title: "فئة",
			})
		})
	})
}
