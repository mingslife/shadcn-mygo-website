package skeleton

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// hero is the docs' avatar-and-lines placeholder, shared by Demo and RTL.
func hero() {
	ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		components.Skeleton().Style(s.Width(48), s.Height(48)).Style(s.Radius(999))
		ui.Column().Style(s.Gap(8)).Children(func() {
			components.Skeleton().Style(s.Width(250), s.Height(16))
			components.Skeleton().Style(s.Width(200), s.Height(16))
		})
	})
}

// Demo is the docs hero: a circle beside two lines of loading text.
func Demo() { hero() }

// Avatar is the smaller avatar placeholder: a 40px circle and two lines.
func Avatar() {
	ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		components.Skeleton().Style(s.Width(40), s.Height(40)).Style(s.Radius(999))
		ui.Column().Style(s.Gap(8)).Children(func() {
			components.Skeleton().Style(s.Width(150), s.Height(16))
			components.Skeleton().Style(s.Width(100), s.Height(16))
		})
	})
}

// Card loads a card: header lines at 2/3 and 1/2 width, then a video block.
func Card() {
	components.Card(func() {
		ui.Column().Style(s.Padding(0, 16, 0, 16), s.Gap(4), s.Width(s.Fill)).Children(func() {
			components.Skeleton().Style(s.Height(16)).Style(s.Width(s.Percent(66.7)))
			components.Skeleton().Style(s.Height(16)).Style(s.Width(s.Percent(50)))
		})
		components.CardContent(func() {
			components.Skeleton().Style(s.Width(s.Fill)).Style(s.AspectRatio(16.0 / 9.0))
		})
	}).Style(s.Width(320))
}

// Text loads a paragraph: two full lines and a three-quarter line.
func Text() {
	ui.Column().Style(s.Width(320), s.Gap(8)).Children(func() {
		components.Skeleton().Style(s.Height(16)).Style(s.Width(s.Fill))
		components.Skeleton().Style(s.Height(16)).Style(s.Width(s.Fill))
		components.Skeleton().Style(s.Height(16)).Style(s.Width(s.Percent(75)))
	})
}

// Form loads two labelled inputs and a submit button.
func Form() {
	ui.Column().Style(s.Width(320), s.Gap(28)).Children(func() {
		ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
			components.Skeleton().Style(s.Width(80), s.Height(16))
			components.Skeleton().Style(s.Height(32)).Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Gap(12), s.Width(s.Fill)).Children(func() {
			components.Skeleton().Style(s.Width(96), s.Height(16))
			components.Skeleton().Style(s.Height(32)).Style(s.Width(s.Fill))
		})
		components.Skeleton().Style(s.Width(96), s.Height(32))
	})
}

// Table loads five rows of three columns.
func Table() {
	ui.Column().Style(s.Width(384), s.Gap(8)).Children(func() {
		for range 5 {
			ui.Row().Style(s.Gap(16), s.Width(s.Fill)).Children(func() {
				components.Skeleton().Style(s.Height(16)).Style(s.Grow(1))
				components.Skeleton().Style(s.Width(96), s.Height(16))
				components.Skeleton().Style(s.Width(80), s.Height(16))
			})
		}
	})
}

// RTL mirrors the hero right to left.
func RTL() {
	components.DirectionProvider(components.DirectionRightToLeft, func() { hero() })
}
