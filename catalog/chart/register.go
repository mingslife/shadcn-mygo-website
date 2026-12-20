package chart

import "github.com/mingslife/shadcn-mygo-website/catalog/registry"

func init() {
	registry.Add("chart/bar", BarDemo)
	registry.Add("chart/example", Example)
	registry.Add("chart/example-grid", ExampleGrid)
	registry.Add("chart/example-axis", ExampleAxis)
	registry.Add("chart/example-tooltip", ExampleTooltip)
	registry.Add("chart/example-legend", ExampleLegend)
	registry.Add("chart/area", AreaDemo)
	registry.Add("chart/pie", PieDemo)
	registry.Add("chart/rtl", RTL)
}
