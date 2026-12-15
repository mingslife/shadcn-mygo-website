import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/combobox/demos.go?raw"

export function ComboboxPage() {
  return (
    <ComponentPage
      title="Combobox"
      description="Autocomplete input with a list of suggestions."
      hero={{
        id: "demo",
        demo: "combobox/demo",
        source: demoSrc,
        height: 400,
        preview: (
          <div className="relative">
            <div className="flex h-8 w-56 items-center gap-1.5 rounded-lg border border-input px-2.5 text-sm">
              <span className="flex-1 text-muted-foreground">Select a framework</span>
              <svg viewBox="0 0 24 24" className="size-4 text-muted-foreground" fill="none" stroke="currentColor" strokeWidth="2"><path d="m6 9 6 6 6-6" /></svg>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open bool
var framework string
state := &components.ComboboxState{Highlighted: -1}
components.Combobox(c, &framework, &open, state, components.ComboboxProps{
    Options:     frameworks,
    Placeholder: "Select a framework",
})`}
      api={[
        {
          name: "Combobox",
          description: (
            <>
              A text field that filters its options as it is typed in, over a list below it.
              Pressing the field or the chevron opens the list; choosing an option writes it to{" "}
              <code>*selected</code> and closes it.
            </>
          ),
          rows: [
            ["Options", "[]string", "—"],
            ["Placeholder", "string", '""'],
            ["Empty", "string", '"No items found."'],
            ["Width", "float32", "224"],
            ["Title", "string", '""'],
          ],
        },
        {
          name: "State",
          description: <>Holds the field's text and the option under the highlight.</>,
          rows: [
            ["Query", "string", "—"],
            ["Highlighted", "int", "-1"],
          ],
        },
      ]}
      prev={{ title: "Collapsible", to: "/docs/components/collapsible" }}
      next={{ title: "Command", to: "/docs/components/command" }}
    />
  )
}