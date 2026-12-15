package breadcrumb

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components"
)

var last = -1

func Demo(c *ui.Context) {
	trail := []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb"},
	}
	if _, chosen := components.Breadcrumb(c, trail); chosen >= 0 {
		last = chosen
	}
}

func Ellipsis(c *ui.Context) {
	components.Breadcrumb(c, []components.BreadcrumbItem{
		{Label: "Home", Link: true},
		{Ellipsis: true},
		{Label: "Components", Link: true},
		{Label: "Breadcrumb", Link: true},
		{Label: "Ellipsis"},
	})
}
