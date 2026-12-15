import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/scrollarea/demos.go?raw"

export function ScrollAreaPage() {
  return (
    <ComponentPage
      title="Scroll Area"
      description="Augments native scroll functionality for custom, cross-browser styling."
      hero={{
        id: "demo",
        demo: "scroll-area/demo",
        source: demoSrc,
        height: 300,
        // The area scrolls its own content: keep the wheel in the demo.
        scroll: true,
        preview: (
          <div className="h-[200px] w-72 divide-y overflow-auto rounded-lg border text-sm">
            {Array.from({ length: 8 }).map((_, i) => (
              <p key={i} className="px-3 py-2">v1.2.0-beta.{i + 1}</p>
            ))}
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.ScrollArea(c, components.ScrollAreaProps{Height: 200, Width: 300}, func() {
    // tall content
})`}
      api={[
        {
          name: "ScrollArea",
          rows: [
            ["Height", "float32", "0 (natural)"],
            ["Width", "float32", "0 (fills parent)"],
          ],
        },
      ]}
      prev={{ title: "Resizable", to: "/docs/components/resizable" }}
      next={{ title: "Select", to: "/docs/components/select" }}
    />
  )
}