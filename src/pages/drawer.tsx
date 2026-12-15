import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/sheet/drawer.go?raw"

export function DrawerPage() {
  return (
    <ComponentPage
      title="Drawer"
      description="A drawer component for touch-friendly interfaces, sliding in from the bottom."
      hero={{
        id: "demo",
        demo: "drawer/demo",
        source: demoSrc,
        height: 380,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Open Drawer</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open bool
components.Sheet(c, &open, components.SheetProps{Side: components.SheetBottom, Size: 220, Title: "Move Goal"}, func() {
    // body
})`}
      api={[
        {
          name: "Drawer",
          description: (
            <>
              The Drawer is <code>components.Sheet</code> with <code>Side: components.SheetBottom</code> —
              one component, two names.
            </>
          ),
          rows: [],
        },
      ]}
      prev={{ title: "Dialog", to: "/docs/components/dialog" }}
      next={{ title: "Dropdown Menu", to: "/docs/components/dropdown-menu" }}
    />
  )
}