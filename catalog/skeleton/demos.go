package skeleton

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// hero is the docs' avatar-and-lines placeholder, shared by Demo and RTL.
func hero(c *ui.Context) {
	ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
		components.Skeleton(c).Size(48, 48).Radius(999)
		ui.Column(c).Gap(8).Children(func() {
			components.Skeleton(c).Size(250, 16)
			components.Skeleton(c).Size(200, 16)
		})
	})
}

// Demo is the docs hero: a circle beside two lines of loading text.
func Demo(c *ui.Context) { hero(c) }

// Avatar is the smaller avatar placeholder: a 40px circle and two lines.
func Avatar(c *ui.Context) {
	ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
		components.Skeleton(c).Size(40, 40).Radius(999)
		ui.Column(c).Gap(8).Children(func() {
			components.Skeleton(c).Size(150, 16)
			components.Skeleton(c).Size(100, 16)
		})
	})
}

// Card loads a card: header lines at 2/3 and 1/2 width, then a video block.
func Card(c *ui.Context) {
	components.Card(c, func() {
		ui.Column(c).PaddingX(16).Gap(4).FillWidth().Children(func() {
			components.Skeleton(c).Height(16).WidthPercent(66.7)
			components.Skeleton(c).Height(16).WidthPercent(50)
		})
		components.CardContent(c, func() {
			components.Skeleton(c).FillWidth().AspectRatio(16.0 / 9.0)
		})
	}).Width(320)
}

// Text loads a paragraph: two full lines and a three-quarter line.
func Text(c *ui.Context) {
	ui.Column(c).Width(320).Gap(8).Children(func() {
		components.Skeleton(c).Height(16).FillWidth()
		components.Skeleton(c).Height(16).FillWidth()
		components.Skeleton(c).Height(16).WidthPercent(75)
	})
}

// Form loads two labelled inputs and a submit button.
func Form(c *ui.Context) {
	ui.Column(c).Width(320).Gap(28).Children(func() {
		ui.Column(c).Gap(12).FillWidth().Children(func() {
			components.Skeleton(c).Size(80, 16)
			components.Skeleton(c).Height(32).FillWidth()
		})
		ui.Column(c).Gap(12).FillWidth().Children(func() {
			components.Skeleton(c).Size(96, 16)
			components.Skeleton(c).Height(32).FillWidth()
		})
		components.Skeleton(c).Size(96, 32)
	})
}

// Table loads five rows of three columns.
func Table(c *ui.Context) {
	ui.Column(c).Width(384).Gap(8).Children(func() {
		for range 5 {
			ui.Row(c).Gap(16).FillWidth().Children(func() {
				components.Skeleton(c).Height(16).Grow(1)
				components.Skeleton(c).Size(96, 16)
				components.Skeleton(c).Size(80, 16)
			})
		}
	})
}

// RTL mirrors the hero right to left.
func RTL(c *ui.Context) {
	components.DirectionProvider(c, components.DirectionRightToLeft, func() { hero(c) })
}
