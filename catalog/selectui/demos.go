package selectui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// fruitItems is the docs' fruit list, leading with the null placeholder
// choice ("Select a fruit", value "").
var fruitItems = []components.SelectItem{
	{Label: "Select a fruit", Value: ""},
	{Label: "Apple", Value: "apple"},
	{Label: "Banana", Value: "banana"},
	{Label: "Blueberry", Value: "blueberry"},
	{Label: "Grapes", Value: "grapes"},
	{Label: "Pineapple", Value: "pineapple"},
}

var demoFruit = ui.NewSignal("")
var alignItem = ui.NewSignal(false)
var alignFruit = ui.NewSignal("banana")
var groupsFruit = ui.NewSignal("")
var scrollTZ = ui.NewSignal("")
var disabledFruit = ui.NewSignal("")
var invalidFruit = ui.NewSignal("")

// Demo is the docs hero: a fruit select with a labelled group.
func Demo() {
	components.Select(demoFruit, components.SelectProps{
		Placeholder: "Select a fruit", Width: 192, Title: "Fruit",
		Groups: []components.SelectGroup{
			{Label: "Fruits", Items: fruitItems},
		},
	})
}

// AlignItem shows the current edge-aligned behavior.
func AlignItem() {
	ui.Column().Style(s.Width(320), s.Gap(16)).Children(func() {
		components.FieldRoot(components.FieldHorizontal, func() {
			var label ui.Element
			components.FieldContent(func() {
				label = components.FieldLabel("Align Item", false)
				components.FieldDescription("Item alignment is not supported yet.", false)
			})
			control := components.Switch(alignItem, components.SwitchProps{Title: "Align Item", Disabled: true})
			components.LabelFor(label, control)
		})
		components.Select(alignFruit, components.SelectProps{
			Placeholder: "Select a fruit", Width: 320, Title: "Fruit",
			Groups: []components.SelectGroup{{Items: fruitItems}},
		})
	})
}

// Groups organizes fruits and vegetables under labels with a separator.
func Groups() {
	components.Select(groupsFruit, components.SelectProps{
		Placeholder: "Select a fruit", Width: 192, Title: "Fruit",
		Groups: []components.SelectGroup{
			{Label: "Fruits", Items: []components.SelectItem{
				{Label: "Apple", Value: "apple"},
				{Label: "Banana", Value: "banana"},
				{Label: "Blueberry", Value: "blueberry"},
			}},
			{Label: "Vegetables", SeparatorBefore: true, Items: []components.SelectItem{
				{Label: "Carrot", Value: "carrot"},
				{Label: "Broccoli", Value: "broccoli"},
				{Label: "Spinach", Value: "spinach"},
			}},
		},
	})
}

// timezoneGroups are the docs' five labelled runs of timezones.
var timezoneGroups = []components.SelectGroup{
	{Label: "North America", Items: []components.SelectItem{
		{Label: "Eastern Standard Time", Value: "est"},
		{Label: "Central Standard Time", Value: "cst"},
		{Label: "Mountain Standard Time", Value: "mst"},
		{Label: "Pacific Standard Time", Value: "pst"},
		{Label: "Alaska Standard Time", Value: "akst"},
		{Label: "Hawaii Standard Time", Value: "hst"},
	}},
	{Label: "Europe & Africa", Items: []components.SelectItem{
		{Label: "Greenwich Mean Time", Value: "gmt"},
		{Label: "Central European Time", Value: "cet"},
		{Label: "Eastern European Time", Value: "eet"},
		{Label: "Western European Summer Time", Value: "west"},
		{Label: "Central Africa Time", Value: "cat"},
		{Label: "East Africa Time", Value: "eat"},
	}},
	{Label: "Asia", Items: []components.SelectItem{
		{Label: "Moscow Time", Value: "msk"},
		{Label: "India Standard Time", Value: "ist"},
		{Label: "China Standard Time", Value: "cst_china"},
		{Label: "Japan Standard Time", Value: "jst"},
		{Label: "Korea Standard Time", Value: "kst"},
		{Label: "Indonesia Central Standard Time", Value: "ist_indonesia"},
	}},
	{Label: "Australia & Pacific", Items: []components.SelectItem{
		{Label: "Australian Western Standard Time", Value: "awst"},
		{Label: "Australian Central Standard Time", Value: "acst"},
		{Label: "Australian Eastern Standard Time", Value: "aest"},
		{Label: "New Zealand Standard Time", Value: "nzst"},
		{Label: "Fiji Time", Value: "fjt"},
	}},
	{Label: "South America", Items: []components.SelectItem{
		{Label: "Argentina Time", Value: "art"},
		{Label: "Bolivia Time", Value: "bot"},
		{Label: "Brasilia Time", Value: "brt"},
		{Label: "Chile Standard Time", Value: "clt"},
	}},
}

// Scrollable is a timezone select whose long grouped list scrolls.
func Scrollable() {
	components.Select(scrollTZ, components.SelectProps{
		Placeholder: "Select a timezone", Width: 256, Title: "Timezone",
		Groups: timezoneGroups,
	})
}

// Disabled fades the whole select; the Grapes item is disabled too.
func Disabled() {
	items := make([]components.SelectItem, len(fruitItems))
	copy(items, fruitItems)
	for i := range items {
		if items[i].Value == "grapes" {
			items[i].Disabled = true
		}
	}
	components.Select(disabledFruit, components.SelectProps{
		Placeholder: "Select a fruit", Width: 192, Title: "Fruit", Disabled: true,
		Groups: []components.SelectGroup{{Items: items}},
	})
}

// Invalid rings the trigger destructively beneath a label and error.
func Invalid() {
	components.Field(components.FieldProps{
		Label: "Fruit", Error: "Please select a fruit.",
	}, func() ui.Element {
		return components.Select(invalidFruit, components.SelectProps{
			Placeholder: "Select a fruit", Width: 192, Title: "Fruit", Invalid: true,
			Groups: []components.SelectGroup{{Items: []components.SelectItem{
				{Label: "Select a fruit", Value: ""},
				{Label: "Apple", Value: "apple"},
				{Label: "Banana", Value: "banana"},
				{Label: "Blueberry", Value: "blueberry"},
			}}},
		})
	}).Style(s.Width(192))
}
