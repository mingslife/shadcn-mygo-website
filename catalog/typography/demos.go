package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

func Demo() {
	ui.Column().Style(s.Gap(16), s.Width(s.Fill), s.MaxWidth(480)).Children(func() {
		components.H1("The art of simplicity")
		components.Lead("Design is not just what it looks like. Design is how it works.")
		components.P("Good design is as little design as possible. Less, but better — because it concentrates on the essential aspects, and the products are not burdened with non-essentials.")
		components.Blockquote("Simplicity is the ultimate sophistication.")
		ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			components.P("Use")
			components.InlineCode("go get")
			components.P("to install.")
		})
	})
}

func Headings() {
	ui.Column().Style(s.Gap(12)).Children(func() {
		components.H1("Heading 1")
		components.H2("Heading 2")
		components.H3("Heading 3")
		components.H4("Heading 4")
		components.H5("Heading 5")
		components.H6("Heading 6")
	})
}

func Text() {
	ui.Column().Style(s.Gap(10)).Children(func() {
		components.Large("Large text")
		components.P("Default paragraph text")
		components.Small("Small text")
		components.Muted("Muted text")
	})
}

func Lead() {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(480)).Children(func() {
		components.Lead("Design is not just what it looks like. Design is how it works.")
	})
}

func InlineCode() {
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		components.P("Run")
		components.InlineCode("go get")
		components.P("to install.")
	})
}

func Blockquote() {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(480)).Children(func() {
		components.Blockquote("Simplicity is the ultimate sophistication.")
	})
}

// Selectable shares a selection across the text inside the container.
func Selectable() {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(480), s.Gap(8)).Selectable().Children(func() {
		components.H3("Select this text")
		components.P("Drag across these paragraphs to select and copy them.")
		components.P("The selection can span more than one text element.")
	})
}
