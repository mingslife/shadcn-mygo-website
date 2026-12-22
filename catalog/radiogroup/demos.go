package radiogroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
	"github.com/mingslife/shadcn-mygo/theme"
)

// densities are the docs' three spacing options.
var densities = []struct{ value, label, description string }{
	{"default", "Default", "Standard spacing for most use cases."},
	{"comfortable", "Comfortable", "More space between elements."},
	{"compact", "Compact", "Minimal spacing for dense layouts."},
}

var (
	density     = ui.NewSignal("comfortable")
	description = ui.NewSignal("comfortable")
	planCard    = ui.NewSignal("plus")
	plan        = ui.NewSignal("monthly")
	disabled    = ui.NewSignal("option2")
	notify      = ui.NewSignal("email")
	rtlDensity  = ui.NewSignal("comfortable")
)

// fieldSet lays a legend and description above the fields, gap 12, as the
// docs' FieldSet holding a RadioGroup.
func fieldSet(legend, description string, content func()) ui.Element {
	tk := theme.TokensOf()
	return ui.Column().Style(s.Width(320), s.Gap(12)).Role(ui.RoleGroup).Label(legend).Children(func() {
		ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
			components.FieldTitle(legend).Style(s.FixedLineHeight(20))
			ui.Text(description).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(tk.MutedForeground))
		})
		content()
	})
}

// Demo is the docs hero: three circles with medium-weight labels.
func Demo() {
	components.RadioGroup(func() {
		for _, d := range densities {
			d := d
			components.RadioGroupItem(density, d.value, d.label, components.RadioGroupProps{})
		}
	})
}

// Description adds muted helper text under each label, as a horizontal Field.
func Description() {
	components.RadioGroup(func() {
		for _, d := range densities {
			d := d
			components.RadioGroupItemWith(description, d.value, components.RadioGroupLabelProps{
				Label: d.label, Description: d.description,
			}, components.RadioGroupProps{})
		}
	})
}

// ChoiceCard wraps each field in a clickable card, circle at the trailing edge.
func ChoiceCard() {
	components.RadioGroup(func() {
		for _, p := range []struct{ value, title, description string }{
			{"plus", "Plus", "For individuals and small teams."},
			{"pro", "Pro", "For growing businesses."},
			{"enterprise", "Enterprise", "For large teams and enterprises."},
		} {
			p := p
			components.RadioGroupItemWith(planCard, p.value, components.RadioGroupLabelProps{
				Label: p.title, Description: p.description, Card: true,
			}, components.RadioGroupProps{})
		}
	}).Style(s.Width(384))
}

// Fieldset groups the plans beneath a label-sized legend and its description.
func Fieldset() {
	fieldSet("Subscription Plan", "Yearly and lifetime plans offer significant savings.", func() {
		components.RadioGroup(func() {
			for _, p := range []struct{ value, label string }{
				{"monthly", "Monthly ($9.99/month)"},
				{"yearly", "Yearly ($99.99/year)"},
				{"lifetime", "Lifetime ($299.99)"},
			} {
				p := p
				components.RadioGroupItemWith(plan, p.value, components.RadioGroupLabelProps{
					Label: p.label, Normal: true,
				}, components.RadioGroupProps{})
			}
		}).Style(s.Width(s.Fill))
	})
}

// Disabled fades the first item and stops it responding.
func Disabled() {
	components.RadioGroup(func() {
		components.RadioGroupItemWith(disabled, "option1", components.RadioGroupLabelProps{
			Label: "Disabled", Normal: true,
		}, components.RadioGroupProps{Disabled: true})
		components.RadioGroupItemWith(disabled, "option2", components.RadioGroupLabelProps{
			Label: "Option 2", Normal: true,
		}, components.RadioGroupProps{})
		components.RadioGroupItemWith(disabled, "option3", components.RadioGroupLabelProps{
			Label: "Option 3", Normal: true,
		}, components.RadioGroupProps{})
	})
}

// Invalid rings each circle with the destructive color and colors its label.
func Invalid() {
	fieldSet("Notification Preferences", "Choose how you want to receive notifications.", func() {
		components.RadioGroup(func() {
			for _, n := range []struct{ value, label string }{
				{"email", "Email only"},
				{"sms", "SMS only"},
				{"both", "Both Email & SMS"},
			} {
				n := n
				components.RadioGroupItemWith(notify, n.value, components.RadioGroupLabelProps{
					Label: n.label, Normal: true,
				}, components.RadioGroupProps{Invalid: true})
			}
		}).Style(s.Width(s.Fill))
	})
}

// RTL lays the fields right to left with Arabic labels and descriptions.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() {
		components.RadioGroup(func() {
			for _, d := range []struct{ value, label, description string }{
				{"default", "افتراضي", "تباعد قياسي لمعظم حالات الاستخدام."},
				{"comfortable", "مريح", "مساحة أكبر بين العناصر."},
				{"compact", "مضغوط", "تباعد أدنى للتخطيطات الكثيفة."},
			} {
				d := d
				components.RadioGroupItemWith(rtlDensity, d.value, components.RadioGroupLabelProps{
					Label: d.label, Description: d.description,
				}, components.RadioGroupProps{})
			}
		})
	})
}
