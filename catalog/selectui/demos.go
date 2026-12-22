package selectui

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// alignOn is the Base UI default: the chosen item lays over the trigger.
var alignOn = true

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

var (
	demoFruit     string
	alignItem     = true
	alignFruit    = "banana"
	groupsFruit   string
	scrollTZ      string
	disabledFruit string
	invalidFruit  string
	rtlFruit      string
)

// Demo is the docs hero: a fruit select with a labelled group.
func Demo(c *ui.Context) {
	components.Select(c, &demoFruit, components.SelectProps{
		Placeholder: "Select a fruit", Width: 192, Title: "Fruit",
		AlignItemWithTrigger: &alignOn,
		Groups: []components.SelectGroup{
			{Label: "Fruits", Items: fruitItems},
		},
	})
}

// AlignItem toggles AlignItemWithTrigger with a switch beside a select
// whose choice (banana) lays over the trigger when aligned.
func AlignItem(c *ui.Context) {
	ui.Column(c).Width(320).Gap(16).Children(func() {
		components.FieldRoot(c, components.FieldHorizontal, func() {
			var label ui.Element
			components.FieldContent(c, func() {
				label = components.FieldLabel(c, "Align Item", false)
				components.FieldDescription(c, "Toggle to align the item with the trigger.", false)
			})
			control := components.Switch(c, &alignItem, components.SwitchProps{Title: "Align Item"})
			components.LabelFor(label, control)
		})
		components.Select(c, &alignFruit, components.SelectProps{
			Placeholder: "Select a fruit", Width: 320, Title: "Fruit",
			AlignItemWithTrigger: &alignItem,
			Groups:               []components.SelectGroup{{Items: fruitItems}},
		})
	})
}

// Groups organizes fruits and vegetables under labels with a separator.
func Groups(c *ui.Context) {
	components.Select(c, &groupsFruit, components.SelectProps{
		Placeholder: "Select a fruit", Width: 192, Title: "Fruit",
		AlignItemWithTrigger: &alignOn,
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
func Scrollable(c *ui.Context) {
	components.Select(c, &scrollTZ, components.SelectProps{
		Placeholder: "Select a timezone", Width: 256, Title: "Timezone",
		AlignItemWithTrigger: &alignOn,
		Groups:               timezoneGroups,
	})
}

// Disabled fades the whole select; the Grapes item is disabled too.
func Disabled(c *ui.Context) {
	items := make([]components.SelectItem, len(fruitItems))
	copy(items, fruitItems)
	for i := range items {
		if items[i].Value == "grapes" {
			items[i].Disabled = true
		}
	}
	components.Select(c, &disabledFruit, components.SelectProps{
		Placeholder: "Select a fruit", Width: 192, Title: "Fruit", Disabled: true,
		AlignItemWithTrigger: &alignOn,
		Groups:               []components.SelectGroup{{Items: items}},
	})
}

// Invalid rings the trigger destructively beneath a label and error.
func Invalid(c *ui.Context) {
	components.Field(c, components.FieldProps{
		Label: "Fruit", Error: "Please select a fruit.",
	}, func() ui.Element {
		return components.Select(c, &invalidFruit, components.SelectProps{
			Placeholder: "Select a fruit", Width: 192, Title: "Fruit", Invalid: true,
			AlignItemWithTrigger: &alignOn,
			Groups: []components.SelectGroup{{Items: []components.SelectItem{
				{Label: "Select a fruit", Value: ""},
				{Label: "Apple", Value: "apple"},
				{Label: "Banana", Value: "banana"},
				{Label: "Blueberry", Value: "blueberry"},
			}}},
		})
	}).Width(192)
}

// RTL lays the grouped fruit and vegetable select right to left in Arabic.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		components.Select(c, &rtlFruit, components.SelectProps{
			Placeholder: "اختر فاكهة", Width: 128, Title: "Fruit",
			AlignItemWithTrigger: &alignOn,
			Groups: []components.SelectGroup{
				{Label: "الفواكه", Items: []components.SelectItem{
					{Label: "تفاح", Value: "apple"},
					{Label: "موز", Value: "banana"},
					{Label: "توت أزرق", Value: "blueberry"},
					{Label: "عنب", Value: "grapes"},
					{Label: "أناناس", Value: "pineapple"},
				}},
				{Label: "الخضروات", SeparatorBefore: true, Items: []components.SelectItem{
					{Label: "جزر", Value: "carrot"},
					{Label: "بروكلي", Value: "broccoli"},
					{Label: "سبانخ", Value: "spinach"},
				}},
			},
		})
	})
}
