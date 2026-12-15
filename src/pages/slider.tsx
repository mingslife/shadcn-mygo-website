import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/slider/demos.go?raw"

export function SliderPage() {
  return (
    <ComponentPage
      title="Slider"
      description="An input where the user selects a value from within a given range."
      hero={{
        id: "demo",
        demo: "slider/demo",
        source: demoSrc,
        preview: (
          <div className="relative h-5 w-80">
            <div className="absolute top-1/2 h-1 w-full -translate-y-1/2 rounded-full bg-muted" />
            <div className="absolute top-1/2 h-1 w-1/2 -translate-y-1/2 rounded-full bg-primary" />
            <span className="absolute top-1/2 left-1/2 size-4 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-primary bg-background shadow" />
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var volume = 50.0
components.Slider(c, &volume, 0, 100, components.SliderProps{Title: "Volume"}).Width(320)`}
      api={[
        {
          name: "Slider",
          description: <>Dragging sets the value; arrows step by 1% of the range while focused. Changed reports a new value.</>,
          rows: [
            ["value", "*float64", "—"],
            ["lo, hi", "float64", "—"],
            ["Disabled", "bool", "false"],
            ["Title", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Skeleton", to: "/docs/components/skeleton" }}
      next={{ title: "Spinner", to: "/docs/components/spinner" }}
    />
  )
}