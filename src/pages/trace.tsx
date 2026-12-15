import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/trace/demos.go?raw"

export function TracePage() {
  return (
    <ComponentPage
      title="Trace"
      description="The steps of a run as muted lines — an icon, a title and a duration — with collapsible groups."
      hero={{
        id: "demo",
        demo: "trace/demo",
        source: demoSrc,
        height: 360,
        preview: (
          <div className="flex w-80 flex-col gap-1.5 text-[13px] text-muted-foreground">
            <p>🔍 Searched the web <span className="text-xs opacity-70">240ms</span></p>
            <p>📄 Read 4 documents <span className="text-xs opacity-70">1.1s</span> ›</p>
            <div className="ml-2 border-l pl-3">
              <p>shadcn/ui docs <span className="text-xs opacity-70">320ms</span></p>
              <p>MyGo reference <span className="text-xs opacity-70">280ms</span></p>
            </div>
            <p>◌ Generating answer</p>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open = true
components.Trace(c, func() {
    components.TraceLine(c, searchIcon, "Searched the web", "240ms", components.TraceDone)
    components.TraceCollapsible(c, &open, docIcon, "Read 4 documents", "1.1s", components.TraceDone, func() {
        components.TraceLine(c, docIcon, "shadcn/ui docs", "320ms", components.TraceDone)
    })
    components.TraceLine(c, brainIcon, "Generating answer", "", components.TraceRunning)
})`}
      api={[
        {
          name: "Trace, Line",
          description: (
            <>
              The steps stacked 6 apart. A line draws the icon, title and trailing duration: Running
              spins the icon, Error colors the line red, Pending fades it to 60%.
            </>
          ),
          rows: [
            ["icon", "*ui.SVG", "nil"],
            ["title, desc", "string", "—"],
            ["s", "Status", "Done"],
          ],
        },
        {
          name: "Collapsible",
          description: (
            <>
              A step folding its children behind a guide line; the trigger toggles the open flag,
              turning its chevron.
            </>
          ),
          rows: [
            ["open", "*bool", "—"],
            ["content", "func()", "—"],
          ],
        },
      ]}
      prev={{ title: "Tooltip", to: "/docs/components/tooltip" }}
      next={{ title: "Typography", to: "/docs/components/typography" }}
    />
  )
}
