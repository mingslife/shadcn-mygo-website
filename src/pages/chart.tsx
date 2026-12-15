import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/chart/demos.go?raw"

export function ChartPage() {
  return (
    <ComponentPage
      title="Chart"
      description="Bar, area and donut plots in the theme's chart palette, with grid lines and axis labels."
      hero={{
        id: "demo",
        demo: "chart/bar",
        source: demoSrc,
        height: 360,
        preview: (
          <div className="flex h-40 w-96 items-end gap-6 border-b px-6">
            {[60, 90, 70, 30, 65, 66].map((h, i) => (
              <div key={i} className="flex flex-1 items-end gap-1">
                <span className="w-3 rounded-t bg-[oklch(0.646_0.222_41.116)]" style={{ height: `${h}%` }} />
                <span className="w-3 rounded-t bg-[oklch(0.6_0.118_184.704)]" style={{ height: `${h * 0.6}%` }} />
              </div>
            ))}
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

tk := theme.TokensOf(c)
s := []components.ChartSeries{
    {Label: "Desktop", Color: tk.Chart[0], Values: desktop},
    {Label: "Mobile", Color: tk.Chart[1], Values: mobile},
}
components.ChartBar(c, months, s, components.ChartProps{})
components.ChartLegend(c, s)`}
      sections={[
        {
          id: "area",
          title: "Area Chart",
          description: <>Each series draws as a line over a gradient fill to the axis.</>,
          demo: "chart/area",
          source: demoSrc,
          height: 360,
          preview: <div className="h-32 w-96 rounded-t-xl bg-gradient-to-b from-[oklch(0.646_0.222_41.116/0.4)] to-transparent" />,
        },
        {
          id: "pie",
          title: "Donut Chart",
          description: <>The shares draw as a ring with the total in its hole.</>,
          demo: "chart/pie",
          source: demoSrc,
          height: 380,
          preview: (
            <div className="flex size-40 items-center justify-center rounded-full bg-[conic-gradient(oklch(0.646_0.222_41.116)_0_30%,oklch(0.6_0.118_184.704)_30%_52%,oklch(0.398_0.07_227.392)_52%_72%,oklch(0.828_0.189_84.429)_72%_90%,oklch(0.769_0.188_70.08)_90%_100%)]">
              <span className="flex size-28 flex-col items-center justify-center rounded-full bg-background">
                <b className="text-2xl">925</b>
                <span className="text-xs text-muted-foreground">Total visitors</span>
              </span>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Bar, Area",
          description: (
            <>
              Grouped bars (hovering a band washes it, as Recharts&apos; cursor) and gradient areas,
              over a dashed grid with value and category labels. The axis top rounds up from the
              data&apos;s peak.
            </>
          ),
          rows: [
            ["labels", "[]string", "—"],
            ["series", "[]Series", "—"],
            ["Props.Height", "float32", "200"],
          ],
        },
        {
          name: "Donut",
          description: <>The shares as a 200-wide ring, with the center text in its hole.</>,
          rows: [
            ["slices", "[]Slice", "—"],
            ["centerTitle, centerSub", "string", "—"],
          ],
        },
        {
          name: "Series, Slice, Legend",
          description: (
            <>
              A named run of values (one per label) and a donut share, each with its color — take
              them from the theme&apos;s Chart palette. Legend draws the dots and names.
            </>
          ),
          rows: [
            ["Series.Label / Slice.Label", "string", "—"],
            ["Series.Values", "[]float64", "—"],
            ["Slice.Value", "float64", "—"],
            ["Color", "ui.Color", "—"],
          ],
        },
      ]}
      prev={{ title: "Carousel", to: "/docs/components/carousel" }}
      next={{ title: "Checkbox", to: "/docs/components/checkbox" }}
    />
  )
}
