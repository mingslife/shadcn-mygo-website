import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/tooltip/demos.go?raw"

export function TooltipPage() {
  return (
    <ComponentPage
      title="Tooltip"
      description="A popup that displays information related to an element on hover or keyboard focus."
      hero={{
        id: "demo",
        demo: "tooltip/demo",
        source: demoSrc,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Hover me</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

b := components.Button(c, "Hover me", components.ButtonProps{Variant: components.ButtonOutline})
components.Tooltip(c, b, "Add to library")`}
      api={[
        {
          name: "Tooltip",
          description: <>Shows after a short hover delay, above the anchor (below when there is no room); one tip shows at a time.</>,
          rows: [
            ["anchor", "ui.Element", "—"],
            ["text", "string", "—"],
          ],
        },
      ]}
      prev={{ title: "Toggle Group", to: "/docs/components/toggle-group" }}
      next={{ title: "Trace", to: "/docs/components/trace" }}
    />
  )
}