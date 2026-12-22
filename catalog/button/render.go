package button

import (
	"github.com/mingslife/shadcn-mygo/components"
)

// Render is the docs' "As Link": buttonVariants on a plain anchor, here the
// Href prop opening the url on click.
func Render() {
	components.Button("Login", components.ButtonProps{Variant: components.ButtonSecondary, Size: components.ButtonSizeSM, Href: "#"})
}
