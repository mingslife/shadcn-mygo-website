import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/resizable/demos.go?raw"

export function ResizablePage() {
  return (
    <ComponentPage
      title="Resizable"
      description="Accessible resizable panel groups and layouts with keyboard support."
      hero={{
        id: "demo",
        demo: "resizable/demo",
        source: demoSrc,
        height: 280,
        preview: (
          <div className="flex h-[200px] w-[420px] overflow-hidden rounded-lg border">
            <div className="flex flex-1 items-center justify-center text-sm font-semibold">One</div>
            <div className="w-px bg-border" />
            <div className="flex flex-1 flex-col">
              <div className="flex flex-1 items-center justify-center text-sm font-semibold">Two</div>
              <div className="h-px bg-border" />
              <div className="flex flex-1 items-center justify-center text-sm font-semibold">Three</div>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

// var app.percent float32 = 50 — a field of the app, not a local: a local
// resets to 50 every frame and throws away what the user drags.
components.ResizableGroup(c, &app.percent, components.ResizableHorizontal, func() {
    components.ResizablePane(c, app.files)
}, func() {
    components.ResizablePane(c, app.editor)
})`}
      sections={[
        {
          id: "vertical",
          title: "Vertical",
          description: <>The divider moves down instead of across.</>,
          demo: "resizable/vertical",
          source: demoSrc,
          height: 240,
          preview: (
            <div className="flex h-44 w-80 flex-col overflow-hidden rounded-lg border">
              <div className="flex flex-1 items-center justify-center text-sm">Top</div>
              <div className="h-px bg-border" />
              <div className="flex flex-1 items-center justify-center text-sm">Bottom</div>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Group",
          description: (
            <>
              Two panes over MyGo&apos;s split view: a 1 DIP divider between them, with a wider band
              around it for the pointer, which the arrows move once it has the focus, and a double
              click puts back at 50%. The panes share the room along the group&apos;s axis, so the
              group needs a size from the app, as shadcn&apos;s panel group does. Folded into a second
              pane, a nested group divides that pane.
            </>
          ),
          rows: [
            ["percent", "*float32", "—"],
            ["orientation", "Horizontal | Vertical", "Horizontal"],
            ["first, second", "func()", "—"],
          ],
        },
        {
          name: "Pane",
          description: (
            <>
              One pane&apos;s box, which content fills so that a nested Group fills the pane too. The
              dividers are the group&apos;s, so a pane draws no edge: wrap the group in a rounded,
              bordered box for shadcn&apos;s frame, as the demo does.
            </>
          ),
          rows: [["content", "func()", "—"]],
        },
        {
          name: "HandleIcon",
          description: (
            <>
              The grip shadcn draws in its handle: a short rounded bar, which a pane can draw at the
              divider.
            </>
          ),
          rows: [["orientation", "Horizontal | Vertical", "Horizontal"]],
        },
      ]}
      prev={{ title: "Radio Group", to: "/docs/components/radio-group" }}
      next={{ title: "Scroll Area", to: "/docs/components/scroll-area" }}
    />
  )
}
