import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/togglegroup/demos.go?raw"

export function ToggleGroupPage() {
  return (
    <ComponentPage
      title="Toggle Group"
      description="A set of two-state buttons that can be toggled on or off."
      hero={{
        id: "demo",
        demo: "toggle-group/demo",
        source: demoSrc,
        preview: (
          <div className="flex gap-px rounded-lg bg-muted p-[3px]">
            <span className="flex size-7 items-center justify-center rounded-md bg-background shadow-sm">
              <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8" /></svg>
            </span>
            <span className="flex size-7 items-center justify-center rounded-md text-muted-foreground">
              <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><line x1="19" x2="10" y1="4" y2="4" /><line x1="14" x2="5" y1="20" y2="20" /><line x1="15" x2="9" y1="4" y2="20" /></svg>
            </span>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var bold, italic bool
components.ToggleGroup(c, components.ToggleGroupProps{}, func() {
    components.ToggleGroupItem(c, &bold, "", boldIcon)
    components.ToggleGroupItem(c, &italic, "", italicIcon)
})`}
      sections={[
        {
          id: "vertical",
          title: "Vertical",
          description: <>Set <code>Orientation: components.ToggleGroupVertical</code> to stack the items.</>,
          demo: "toggle-group/vertical",
          source: demoSrc,
          preview: (
            <div className="flex flex-col gap-px rounded-lg bg-muted p-[3px]">
              <span className="flex size-7 items-center justify-center rounded-md bg-background shadow-sm">
                <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8" /></svg>
              </span>
              <span className="flex size-7 items-center justify-center rounded-md text-muted-foreground">
                <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><path d="M6 4v6a6 6 0 0 0 12 0V4" /><line x1="4" x2="20" y1="20" y2="20" /></svg>
              </span>
            </div>
          ),
        },
      ]}
      api={[
        { name: "Group", rows: [["Orientation", "Horizontal | Vertical", "Horizontal"]] },
        { name: "Item", rows: [["on", "*bool", "—"], ["label", "string", '""'], ["icon", "*ui.SVG", "nil"]] },
      ]}
      prev={{ title: "Toggle", to: "/docs/components/toggle" }}
      next={{ title: "Tooltip", to: "/docs/components/tooltip" }}
    />
  )
}