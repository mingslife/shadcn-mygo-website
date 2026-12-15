import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/inputgroup/demos.go?raw"

const SearchIcon = () => (
  <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
    <circle cx="11" cy="11" r="8" />
    <path d="m21 21-4.3-4.3" />
  </svg>
)

export function InputGroupPage() {
  return (
    <ComponentPage
      title="Input Group"
      description="Group an input with addons, buttons or icons in one bordered row."
      hero={{
        id: "demo",
        demo: "input-group/demo",
        source: demoSrc,
        preview: (
          <div className="flex h-8 w-80 items-center gap-2 rounded-lg border border-input px-2.5 text-sm">
            <span className="text-muted-foreground"><SearchIcon /></span>
            <input placeholder="Search..." className="min-w-0 flex-1 bg-transparent outline-none placeholder:text-muted-foreground" />
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.InputGroup(c, &search, components.InputGroupProps{
    Width:       320,
    Placeholder: "Search...",
    Start:       func() { components.InputGroupIcon(c, searchIcon) },
})`}
      sections={[
        {
          id: "addons",
          title: "With Addons",
          description: <>Put text or icons at either edge; the focus ring wraps the whole group.</>,
          demo: "input-group/addons",
          source: demoSrc,
          height: 260,
          preview: (
            <div className="w-80 space-y-3">
              <div className="flex h-8 items-center gap-2 rounded-lg border border-input px-2.5 text-sm">
                <span className="text-muted-foreground">https://</span>
                <input placeholder="example.com" className="min-w-0 flex-1 bg-transparent outline-none" />
              </div>
              <div className="flex h-8 items-center gap-2 rounded-lg border border-input px-2.5 text-sm">
                <span className="text-muted-foreground">$</span>
                <input placeholder="0.00" className="min-w-0 flex-1 bg-transparent outline-none" />
                <span className="text-muted-foreground">USD</span>
              </div>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "InputGroup",
          rows: [
            ["Width", "float32", "0 (fills parent)"],
            ["Placeholder", "string", '""'],
            ["Start, End", "func()", "nil"],
            ["Disabled", "bool", "false"],
            ["Invalid", "bool", "false"],
          ],
        },
      ]}
      prev={{ title: "Input OTP", to: "/docs/components/input-otp" }}
      next={{ title: "Item", to: "/docs/components/item" }}
    />
  )
}