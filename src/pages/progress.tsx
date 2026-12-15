import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/progress/demos.go?raw"

export function ProgressPage() {
  return (
    <ComponentPage
      title="Progress"
      description="Displays an indicator showing the completion progress of a task."
      hero={{
        id: "demo",
        demo: "progress/demo",
        source: demoSrc,
        preview: <div className="h-2 w-80 overflow-hidden rounded-full bg-primary/20"><div className="h-full w-2/3 rounded-full bg-primary" /></div>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Progress(c, 66).Width(320)`}
      sections={[
        {
          id: "animated",
          title: "Animated",
          description: <>The bar animates as the value changes. Click the button to advance.</>,
          demo: "progress/animated",
          source: demoSrc,
          preview: (
            <div className="w-80 space-y-4">
              <div className="h-2 w-full overflow-hidden rounded-full bg-primary/20"><div className="h-full w-1/3 rounded-full bg-primary transition-all" /></div>
              <button className="h-8 rounded-md border px-3 text-sm font-medium">+10%</button>
            </div>
          ),
        },
      ]}
      api={[{ name: "Progress", rows: [["value", "float64 (0..100)", "—"]] }]}
      prev={{ title: "Popover", to: "/docs/components/popover" }}
      next={{ title: "Questionnaire", to: "/docs/components/questionnaire" }}
    />
  )
}