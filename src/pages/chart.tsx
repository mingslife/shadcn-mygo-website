import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/chart/demos.go?raw"

const toc: TocItem[] = [
  ["component", "Component"],
  ["installation", "Installation"],
  ["your-first-chart", "Your First Chart"],
  ["chart-config", "Chart Config"],
  ["theming", "Theming"],
  ["tooltip", "Tooltip"],
  ["legend", "Legend"],
  ["area-chart", "Area Chart"],
  ["donut-chart", "Donut Chart"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function ChartPage() {
  return (
    <DocsPage
      title="Chart"
      description="Beautiful charts, drawn natively by MyGo. Copy and paste into your apps."
      toc={toc}
      prev={{ title: "Carousel", to: "/docs/components/carousel" }}
      next={{ title: "Checkbox", to: "/docs/components/checkbox" }}
    >
      <Example
        id="demo"
        demo="chart/bar"
        source={demoSrc}
        height={430}
        align="start"
        scroll
      />
      <p>
        Introducing <strong>Charts</strong>. A collection of chart components that you can
        copy and paste into your apps. Charts are designed to look great out of the box,
        work well with the other components and are fully customizable to fit your project.
      </p>

      <DocHeading id="component">Component</DocHeading>
      <p>
        The charts draw natively on the GPU through MyGo. They are designed with composition
        in mind: <strong>you build your chart from the plot functions and bring in the parts
        — grid, axis, tooltip, legend — only when and where you need them</strong>, as the
        shadcn/ui component composes Recharts.
      </p>
      <CodeBlock
        lang="go"
        code={`series := []components.ChartSeries{
    {Label: "Desktop", Color: s.Hex("#2563eb"), Values: desktop},
    {Label: "Mobile", Color: s.Hex("#60a5fa"), Values: mobile},
}
components.ChartBar(months, series, components.ChartProps{
    Grid: true, Axis: true, Tooltip: true,
})`}
      />
      <p>
        <strong>The components are yours.</strong>
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <p>
        The theme package carries the chart palette — <code>tk.Chart[0..4]</code>, the five{" "}
        <code>--chart-1..5</code> tokens, light and dark.
      </p>

      <DocHeading id="your-first-chart">Your First Chart</DocHeading>
      <p>
        Let&apos;s build your first chart: a bar chart, then add a grid, axis, tooltip and
        legend. Start by defining your data and the series config — labels and colors.
      </p>
      <CodeBlock
        lang="go"
        code={`var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}
var desktop = []float64{186, 305, 237, 73, 209, 214}
var mobile = []float64{80, 200, 120, 190, 130, 140}

series := []components.ChartSeries{
    {Label: "Desktop", Color: s.Hex("#2563eb"), Values: desktop},
    {Label: "Mobile", Color: s.Hex("#60a5fa"), Values: mobile},
}
components.ChartBar(months, series, components.ChartProps{})`}
      />
      <Example
        id="first-chart-example"
        demo="chart/example"
        source={demoSrc}
        height={300}
      />
      <h3>Add a Grid</h3>
      <p>
        Set <code>Grid: true</code> to draw the dashed grid and value labels, as{" "}
        <code>CartesianGrid</code>.
      </p>
      <Example
        id="first-chart-grid-example"
        demo="chart/example-grid"
        source={demoSrc}
        height={300}
      />
      <h3>Add an Axis</h3>
      <p>
        Set <code>Axis: true</code> to draw the category labels under the bands, as{" "}
        <code>XAxis</code>.
      </p>
      <Example
        id="first-chart-axis-example"
        demo="chart/example-axis"
        source={demoSrc}
        height={300}
      />
      <h3>Add Tooltip</h3>
      <p>
        Set <code>Tooltip: true</code>: hovering a band washes it and floats its values in
        a card, as <code>ChartTooltip</code>. Hover to see it.
      </p>
      <Example
        id="first-chart-tooltip-example"
        demo="chart/example-tooltip"
        source={demoSrc}
        height={300}
      />
      <h3>Add Legend</h3>
      <p>
        Add <code>components.ChartLegend(s)</code> under the plot for the series&apos;
        dots and names.
      </p>
      <Example
        id="first-chart-legend-example"
        demo="chart/example-legend"
        source={demoSrc}
        height={330}
      />

      <DocHeading id="chart-config">Chart Config</DocHeading>
      <p>
        The <code>[]components.ChartSeries</code> is the config: each series carries its
        label, color and values. It is intentionally decoupled from the plot, so you can
        share it between charts — the same series feeds Bar, Area and Legend.
      </p>
      <CodeBlock
        lang="go"
        code={`type Series struct {
    Label  string
    Color  s.Color
    Values []float64
}`}
      />

      <DocHeading id="theming">Theming</DocHeading>
      <p>
        Take the colors from the theme&apos;s chart palette — the equivalent of{" "}
        <code>var(--chart-1)</code> — or set any <code>s.Color</code> directly:{" "}
        <code>s.Hex</code>, <code>theme.OKLCH</code>, <code>s.RGBA</code>. The palette
        follows the light and dark appearance automatically.
      </p>
      <CodeBlock
        lang="go"
        code={`tk := theme.TokensOf()
s := []components.ChartSeries{
    {Label: "Desktop", Color: tk.Chart[1], Values: desktop}, // var(--chart-2)
    {Label: "Mobile", Color: tk.Chart[0], Values: mobile},   // var(--chart-1)
}
// or any color:
// {Label: "Desktop", Color: s.Hex("#2563eb"), ...}
// {Label: "Mobile", Color: theme.OKLCH(0.5, 0.2, 240), ...}`}
      />

      <DocHeading id="tooltip">Tooltip</DocHeading>
      <p>
        The tooltip card contains the band&apos;s label, then a dot, name and value per
        series — the colors come from the series config automatically. The band under the
        pointer washes, as Recharts&apos; cursor does.
      </p>

      <DocHeading id="legend">Legend</DocHeading>
      <p>
        <code>components.ChartLegend(s)</code> draws the series&apos; dots and names on
        a centered row; the labels and colors come from the same series config. For the
        donut, pass its slices&apos; labels the same way.
      </p>

      <DocHeading id="area-chart">Area Chart</DocHeading>
      <p>Each series draws as a line over a gradient fill to the axis.</p>
      <Example
        id="area-chart-example"
        demo="chart/area"
        source={demoSrc}
        height={330}
      />

      <DocHeading id="donut-chart">Donut Chart</DocHeading>
      <p>The shares draw as a ring with the total in its hole.</p>
      <Example
        id="donut-chart-example"
        demo="chart/pie"
        source={demoSrc}
        height={380}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the chart in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the labels and legend lay out right
        to left.
      </p>
      <Example
        id="rtl-example"
        demo="chart/rtl"
        source={demoSrc}
        height={360}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>ChartBar / ChartArea</h3>
      <p>
        Grouped bars and gradient areas. The axis top rounds up from the data&apos;s peak.
      </p>
      <ApiTable
        rows={[
          ["labels", "[]string", "—"],
          ["series", "[]Series", "—"],
          ["Height", "float32", "200"],
          ["Grid", "bool", "false"],
          ["Axis", "bool", "false"],
          ["Tooltip", "bool", "false"],
        ]}
      />
      <h3>ChartDonut</h3>
      <p>The shares as a 200-wide ring, with the center text in its hole.</p>
      <ApiTable
        rows={[
          ["slices", "[]Slice", "—"],
          ["centerTitle, centerSub", "string", "—"],
        ]}
      />
      <h3>Series / Slice / ChartLegend</h3>
      <p>
        A named run of values (one per label) and a donut share, each with its color — take
        them from the theme&apos;s Chart palette. Legend draws the dots and names.
      </p>
      <ApiTable
        rows={[
          ["Series.Label / Slice.Label", "string", "—"],
          ["Series.Values", "[]float64", "—"],
          ["Slice.Value", "float64", "—"],
          ["Color", "s.Color", "—"],
        ]}
      />
    </DocsPage>
  )
}
