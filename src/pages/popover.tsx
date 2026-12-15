import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/popover/demos.go?raw"

export function PopoverPage() {
  return (
    <ComponentPage
      title="Popover"
      description="Displays rich content in a portal, triggered by a button."
      hero={{
        id: "demo",
        demo: "popover/demo",
        source: demoSrc,
        height: 320,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Open popover</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open bool
b := components.Button(c, "Open popover", components.ButtonProps{Variant: components.ButtonOutline})
components.Popover(c, b, &open, components.PopoverProps{Width: 280}, func() {
    // panel content
})`}
      api={[
        {
          name: "Popover",
          description: (
            <>
              Clicking the trigger toggles <code>*open</code>; clicking outside or Escape closes it.
            </>
          ),
          rows: [
            ["Width", "float32", "0 (fits content)"],
            ["Align", "ui.Align", "Start"],
          ],
        },
      ]}
      prev={{ title: "Pagination", to: "/docs/components/pagination" }}
      next={{ title: "Progress", to: "/docs/components/progress" }}
    />
  )
}