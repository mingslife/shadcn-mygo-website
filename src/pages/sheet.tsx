import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/sheet/demos.go?raw"

export function SheetPage() {
  return (
    <ComponentPage
      title="Sheet"
      description="Extends the Dialog component to display content that complements the main content of the screen."
      hero={{
        id: "demo",
        demo: "sheet/demo",
        source: demoSrc,
        height: 380,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Open Sheet</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open bool
components.Sheet(c, &open, components.SheetProps{Side: components.SheetRight, Title: "Edit profile"}, func() {
    components.SheetHeader(c, "Edit profile", "Make changes here.")
    // body
})`}
      sections={[
        {
          id: "left",
          title: "Side",
          description: (
            <>
              <code>Side</code> picks the edge: <code>Right</code> (default), <code>Left</code>,{" "}
              <code>Top</code>, <code>Bottom</code> — the last is the Drawer.
            </>
          ),
          demo: "sheet/left",
          source: demoSrc,
          height: 380,
          preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Open LeftSheet</button>,
        },
      ]}
      api={[
        {
          name: "Slide",
          rows: [
            ["Side", "Right | Left | Top | Bottom", "Right"],
            ["Size", "float32", "384"],
            ["Title", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Separator", to: "/docs/components/separator" }}
      next={{ title: "Sidebar", to: "/docs/components/sidebar" }}
    />
  )
}