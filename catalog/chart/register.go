package chart

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("chart/bar", BarDemo)
	registry.Add("chart/area", AreaDemo)
	registry.Add("chart/pie", PieDemo)
}
