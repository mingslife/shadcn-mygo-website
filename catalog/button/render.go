package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

// Render is the docs' "As Link": buttonVariants on a plain anchor, here the
// Href prop opening the url on click.
func Render(c *ui.Context) {
	components.Button(c, "Login", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM, Href: "#"})
}