import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/direction/demos.go?raw"

export function DirectionPage() {
  return (
    <ComponentPage
      title="Direction"
      description="Lays a subtree out left to right or right to left."
      hero={{
        id: "demo",
        demo: "direction/demo",
        source: demoSrc,
        height: 140,
        preview: (
          <div className="flex flex-col gap-2 text-sm">
            <div className="flex gap-2">
              <span>1</span>
              <span>2</span>
              <span>3</span>
              <span className="text-xs text-muted-foreground">left to right</span>
            </div>
            <div className="flex flex-row-reverse justify-end gap-2">
              <span>1</span>
              <span>2</span>
              <span>3</span>
              <span className="text-xs text-muted-foreground">right to left</span>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.DirectionProvider(c, components.DirectionRightToLeft, func() {
    app.render(c)   // laid out right to left, whatever the window does
})

components.DirectionRTL(c)          // whether the elements built now go right to left`}
      api={[
        {
          name: "Provider",
          description: (
            <>
              Lays content out in the direction given and builds it. What is inside inherits the
              direction, popups attached to it included.
            </>
          ),
          rows: [
            ["d", "Dir", "—"],
            ["content", "func()", "—"],
          ],
        },
        {
          name: "Of, RTL",
          description: (
            <>
              The direction the elements built now go — the provider&apos;s around them, or the
              window&apos;s — and whether it is right to left.
            </>
          ),
          rows: [["c", "*ui.Context", "—"]],
        },
      ]}
      prev={{ title: "Dialog", to: "/docs/components/dialog" }}
      next={{ title: "Drawer", to: "/docs/components/drawer" }}
    />
  )
}
