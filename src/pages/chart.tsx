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

const desktop = [186, 305, 237, 73, 209, 214]
const mobile = [80, 200, 120, 190, 130, 140]
const desktop30 = [222, 97, 167, 242, 373, 301, 245, 409, 59, 261, 327, 292, 342, 137, 120, 138, 446, 364, 243, 89, 137, 224, 138, 387, 215, 75, 383, 122, 315, 454]
const maxV = 305 / 0.95

function BarsPreview({ grid = false, axis = false }: { grid?: boolean; axis?: boolean }) {
  return (
    <div className="w-full max-w-xl text-xs text-muted-foreground">
      <div className="relative flex items-end px-2" style={{ height: 200 }}>
        {grid && (
          <div className="pointer-events-none absolute inset-x-2 inset-y-0 flex flex-col justify-between">
            {[0, 1, 2, 3, 4].map((i) => <div key={i} className="border-t border-border/60" />)}
          </div>
        )}
        {desktop.map((d, i) => (
          <div key={i} className="flex flex-1 items-end justify-center gap-1">
            <span className="w-[43%] rounded-t bg-[#2563eb]" style={{ height: `${(d / maxV) * 200}px` }} />
            <span className="w-[43%] rounded-t bg-[#60a5fa]" style={{ height: `${(mobile[i] / maxV) * 200}px` }} />
          </div>
        ))}
      </div>
      {axis && (
        <div className="flex px-2 pt-2">
          {["Jan", "Feb", "Mar", "Apr", "May", "Jun"].map((m) => (
            <span key={m} className="flex-1 text-center">{m}</span>
          ))}
        </div>
      )}
    </div>
  )
}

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
        preview={
          <div className="absolute inset-0 flex flex-col bg-background text-sm">
            <div className="flex border-b">
              <div className="flex flex-1 flex-col justify-center gap-1 px-6 py-4">
                <p className="text-base font-medium">Bar Chart - Interactive</p>
                <p className="text-sm text-muted-foreground">Showing total visitors for the last 3 months</p>
              </div>
              <div className="flex flex-col justify-center gap-1 border-l bg-muted/50 px-8 py-6">
                <span className="text-xs text-muted-foreground">Desktop</span>
                <span className="text-3xl leading-none font-bold">7,324</span>
              </div>
              <div className="flex flex-col justify-center gap-1 border-l px-8 py-6">
                <span className="text-xs text-muted-foreground">Mobile</span>
                <span className="text-3xl leading-none font-bold">7,250</span>
              </div>
            </div>
            <div className="flex flex-1 items-end gap-1 px-9 py-6">
              {desktop30.map((v, i) => (
                <span key={i} className="flex-1 bg-[oklch(0.623_0.214_259.815)]" style={{ height: `${(v / 478) * 100}%` }} />
              ))}
            </div>
          </div>
        }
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
        code={`s := []components.ChartSeries{
    {Label: "Desktop", Color: ui.Hex("#2563eb"), Values: desktop},
    {Label: "Mobile", Color: ui.Hex("#60a5fa"), Values: mobile},
}
components.ChartBar(c, months, s, components.ChartProps{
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

s := []components.ChartSeries{
    {Label: "Desktop", Color: ui.Hex("#2563eb"), Values: desktop},
    {Label: "Mobile", Color: ui.Hex("#60a5fa"), Values: mobile},
}
components.ChartBar(c, months, s, components.ChartProps{})`}
      />
      <Example
        id="first-chart-example"
        demo="chart/example"
        source={demoSrc}
        height={300}
        preview={<BarsPreview />}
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
        preview={<BarsPreview grid />}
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
        preview={<BarsPreview grid axis />}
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
        preview={<BarsPreview grid axis />}
      />
      <h3>Add Legend</h3>
      <p>
        Add <code>components.ChartLegend(c, s)</code> under the plot for the series&apos;
        dots and names.
      </p>
      <Example
        id="first-chart-legend-example"
        demo="chart/example-legend"
        source={demoSrc}
        height={330}
        preview={
          <div className="w-full max-w-xl">
            <BarsPreview grid axis />
            <div className="flex justify-center gap-4 pt-2 text-xs">
              <span className="flex items-center gap-1.5"><span className="size-2 rounded-[2px] bg-[#2563eb]" />Desktop</span>
              <span className="flex items-center gap-1.5"><span className="size-2 rounded-[2px] bg-[#60a5fa]" />Mobile</span>
            </div>
          </div>
        }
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
    Color  ui.Color
    Values []float64
}`}
      />

      <DocHeading id="theming">Theming</DocHeading>
      <p>
        Take the colors from the theme&apos;s chart palette — the equivalent of{" "}
        <code>var(--chart-1)</code> — or set any <code>ui.Color</code> directly:{" "}
        <code>ui.Hex</code>, <code>theme.OKLCH</code>, <code>ui.RGBA</code>. The palette
        follows the light and dark appearance automatically.
      </p>
      <CodeBlock
        lang="go"
        code={`tk := theme.TokensOf(c)
s := []components.ChartSeries{
    {Label: "Desktop", Color: tk.Chart[1], Values: desktop}, // var(--chart-2)
    {Label: "Mobile", Color: tk.Chart[0], Values: mobile},   // var(--chart-1)
}
// or any color:
// {Label: "Desktop", Color: ui.Hex("#2563eb"), ...}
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
        <code>components.ChartLegend(c, s)</code> draws the series&apos; dots and names on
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
        preview={<div className="h-32 w-full max-w-xl rounded-t-xl bg-gradient-to-b from-[oklch(0.6_0.118_184.704/0.4)] to-transparent" />}
      />

      <DocHeading id="donut-chart">Donut Chart</DocHeading>
      <p>The shares draw as a ring with the total in its hole.</p>
      <Example
        id="donut-chart-example"
        demo="chart/pie"
        source={demoSrc}
        height={380}
        preview={
          <div className="flex size-40 items-center justify-center rounded-full bg-[conic-gradient(oklch(0.646_0.222_41.116)_0_30%,oklch(0.6_0.118_184.704)_30%_52%,oklch(0.398_0.07_227.392)_52%_72%,oklch(0.828_0.189_84.429)_72%_90%,oklch(0.769_0.188_70.08)_90%_100%)]">
            <span className="flex size-28 flex-col items-center justify-center rounded-full bg-background">
              <b className="text-2xl">925</b>
              <span className="text-xs text-muted-foreground">Total visitors</span>
            </span>
          </div>
        }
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
        preview={
          <div dir="rtl" className="w-full max-w-xl">
            <BarsPreview grid axis />
          </div>
        }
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
          ["Color", "ui.Color", "—"],
        ]}
      />
    </DocsPage>
  )
}
