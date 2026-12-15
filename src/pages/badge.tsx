import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/badge/demos.go?raw"

export function BadgePage() {
  return (
    <ComponentPage
      title="Badge"
      description="Displays a badge or a component that looks like a badge."
      hero={{
        id: "demo",
        demo: "badge/demo",
        source: demoSrc,
        preview: <span className="inline-flex h-5 items-center rounded-full bg-primary px-2 text-xs font-medium text-primary-foreground">Badge</span>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Badge(c, "Badge", components.BadgeProps{})`}
      sections={[
        {
          id: "variants",
          title: "Variants",
          demo: "badge/variants",
          source: demoSrc,
          preview: (
            <div className="flex gap-2">
              <span className="inline-flex h-5 items-center rounded-full bg-primary px-2 text-xs font-medium text-primary-foreground">Default</span>
              <span className="inline-flex h-5 items-center rounded-full bg-secondary px-2 text-xs font-medium text-secondary-foreground">Secondary</span>
              <span className="inline-flex h-5 items-center rounded-full bg-destructive/10 px-2 text-xs font-medium text-destructive">Destructive</span>
              <span className="inline-flex h-5 items-center rounded-full border px-2 text-xs font-medium">Outline</span>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Badge",
          rows: [
            ["Variant", "Default | Secondary | Destructive | Outline", "Default"],
            ["Icon", "*ui.SVG", "nil"],
          ],
        },
      ]}
      prev={{ title: "Avatar", to: "/docs/components/avatar" }}
      next={{ title: "Breadcrumb", to: "/docs/components/breadcrumb" }}
    />
  )
}