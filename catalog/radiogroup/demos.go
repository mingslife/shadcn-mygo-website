package radiogroup

import (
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
	density     = "comfortable"
	description = "comfortable"
	planCard    = "plus"
	plan        = "monthly"
	disabled    = "option2"
	notify      = "email"
	rtlDensity  = "comfortable"
)

// fieldSet lays a legend and description above the fields, gap 12, as the
// docs' FieldSet holding a RadioGroup.
func fieldSet(c *ui.Context, legend, description string, content func()) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Column(c).Width(320).Gap(12).Role(ui.RoleGroup).Label(legend).Children(func() {
		ui.Column(c).Gap(2).FillWidth().Children(func() {
			components.FieldTitle(c, legend).FixedLineHeight(20)
			ui.Text(c, description).FontSize(14).LineHeight(1.5).TextColor(tk.MutedForeground)
		})
		content()
	})
}

// Demo is the docs hero: three circles with medium-weight labels.
func Demo(c *ui.Context) {
	components.RadioGroup(c, func() {
		for _, d := range densities {
			d := d
			components.RadioGroupItem(c, &density, d.value, d.label, components.RadioGroupProps{})
		}
	})
}

// Description adds muted helper text under each label, as a horizontal Field.
func Description(c *ui.Context) {
	components.RadioGroup(c, func() {
		for _, d := range densities {
			d := d
			components.RadioGroupItemWith(c, &description, d.value, components.RadioGroupLabelProps{
				Label: d.label, Description: d.description,
			}, components.RadioGroupProps{})
		}
	})
}

// ChoiceCard wraps each field in a clickable card, circle at the trailing edge.
func ChoiceCard(c *ui.Context) {
	components.RadioGroup(c, func() {
		for _, p := range []struct{ value, title, description string }{
			{"plus", "Plus", "For individuals and small teams."},
			{"pro", "Pro", "For growing businesses."},
			{"enterprise", "Enterprise", "For large teams and enterprises."},
		} {
			p := p
			components.RadioGroupItemWith(c, &planCard, p.value, components.RadioGroupLabelProps{
				Label: p.title, Description: p.description, Card: true,
			}, components.RadioGroupProps{})
		}
	}).Width(384)
}

// Fieldset groups the plans beneath a label-sized legend and its description.
func Fieldset(c *ui.Context) {
	fieldSet(c, "Subscription Plan", "Yearly and lifetime plans offer significant savings.", func() {
		components.RadioGroup(c, func() {
			for _, p := range []struct{ value, label string }{
				{"monthly", "Monthly ($9.99/month)"},
				{"yearly", "Yearly ($99.99/year)"},
				{"lifetime", "Lifetime ($299.99)"},
			} {
				p := p
				components.RadioGroupItemWith(c, &plan, p.value, components.RadioGroupLabelProps{
					Label: p.label, Normal: true,
				}, components.RadioGroupProps{})
			}
		}).FillWidth()
	})
}

// Disabled fades the first item and stops it responding.
func Disabled(c *ui.Context) {
	components.RadioGroup(c, func() {
		components.RadioGroupItemWith(c, &disabled, "option1", components.RadioGroupLabelProps{
			Label: "Disabled", Normal: true,
		}, components.RadioGroupProps{Disabled: true})
		components.RadioGroupItemWith(c, &disabled, "option2", components.RadioGroupLabelProps{
			Label: "Option 2", Normal: true,
		}, components.RadioGroupProps{})
		components.RadioGroupItemWith(c, &disabled, "option3", components.RadioGroupLabelProps{
			Label: "Option 3", Normal: true,
		}, components.RadioGroupProps{})
	})
}

// Invalid rings each circle with the destructive color and colors its label.
func Invalid(c *ui.Context) {
	fieldSet(c, "Notification Preferences", "Choose how you want to receive notifications.", func() {
		components.RadioGroup(c, func() {
			for _, n := range []struct{ value, label string }{
				{"email", "Email only"},
				{"sms", "SMS only"},
				{"both", "Both Email & SMS"},
			} {
				n := n
				components.RadioGroupItemWith(c, &notify, n.value, components.RadioGroupLabelProps{
					Label: n.label, Normal: true,
				}, components.RadioGroupProps{Invalid: true})
			}
		}).FillWidth()
	})
}

// RTL lays the fields right to left with Arabic labels and descriptions.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() {
		components.RadioGroup(c, func() {
			for _, d := range []struct{ value, label, description string }{
				{"default", "افتراضي", "تباعد قياسي لمعظم حالات الاستخدام."},
				{"comfortable", "مريح", "مساحة أكبر بين العناصر."},
				{"compact", "مضغوط", "تباعد أدنى للتخطيطات الكثيفة."},
			} {
				d := d
				components.RadioGroupItemWith(c, &rtlDensity, d.value, components.RadioGroupLabelProps{
					Label: d.label, Description: d.description,
				}, components.RadioGroupProps{})
			}
		})
	})
}
