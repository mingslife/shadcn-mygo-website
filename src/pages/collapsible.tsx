import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/collapsible/demos.go?raw"

export function CollapsiblePage() {
  return (
    <ComponentPage
      title="Collapsible"
      description="An interactive component which expands and collapses a panel."
      hero={{
        id: "demo",
        demo: "collapsible/demo",
        source: demoSrc,
        height: 280,
        preview: (
          <div className="w-72 text-sm">
            <div className="flex items-center justify-between font-medium">
              Can I use this in my project?
              <svg viewBox="0 0 24 24" className="size-4 text-muted-foreground" fill="none" stroke="currentColor" strokeWidth="2"><path d="m6 9 6 6 6-6" /></svg>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open bool
components.Collapsible(c, &open, "Can I use this in my project?", func() {
    // panel
})`}
      api={[
        {
          name: "Collapsible",
          description: <>The chevron turns 180° as the panel opens, driven by the collapse progress.</>,
          rows: [["open", "*bool", "—"], ["label", "string", "—"], ["content", "func()", "—"]],
        },
      ]}
      prev={{ title: "Code Block", to: "/docs/components/code-block" }}
      next={{ title: "Combobox", to: "/docs/components/combobox" }}
    />
  )
}