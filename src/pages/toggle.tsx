import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/toggle/demos.go?raw"

const Bold = () => (
  <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <path d="M6 12h9a4 4 0 0 1 0 8H7a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h7a4 4 0 0 1 0 8" />
  </svg>
)

export function TogglePage() {
  return (
    <ComponentPage
      title="Toggle"
      description="A button that can be toggled between two states: pressed and not pressed."
      hero={{
        id: "demo",
        demo: "toggle/demo",
        source: demoSrc,
        preview: <button aria-label="Toggle bold" className="flex size-9 items-center justify-center rounded-md text-muted-foreground hover:bg-accent"><Bold /></button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var bold bool
components.Toggle(c, &bold, "", components.ToggleProps{Icon: boldIcon, Title: "Toggle bold"})`}
      sections={[
        {
          id: "outline",
          title: "Outline",
          demo: "toggle/outline",
          source: demoSrc,
          preview: (
            <div className="flex gap-2">
              <button className="flex h-9 items-center gap-1 rounded-md border px-2 text-sm font-medium"><Bold /> Bold</button>
              <button className="flex h-9 items-center gap-1 rounded-md border px-2 text-sm font-medium text-muted-foreground">Italic</button>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Toggle",
          rows: [
            ["Variant", "Default | Outline", "Default"],
            ["Size", "SizeDefault | SizeSM | SizeLG", "SizeDefault"],
            ["Icon", "*ui.SVG", "nil"],
            ["Disabled", "bool", "false"],
            ["Title", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Toast", to: "/docs/components/toast" }}
      next={{ title: "Toggle Group", to: "/docs/components/toggle-group" }}
    />
  )
}