import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/selectui/demos.go?raw"

export function SelectPage() {
  return (
    <ComponentPage
      title="Select"
      description="Displays a list of options for the user to pick from, triggered by a button."
      hero={{
        id: "demo",
        demo: "select/demo",
        source: demoSrc,
        height: 280,
        // The popup may need to scroll even in this short preview.
        scroll: true,
        preview: (
          <button className="flex h-8 w-[200px] items-center justify-between rounded-lg border border-input px-2.5 text-sm text-muted-foreground">
            Select a fruit
            <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><path d="m6 9 6 6 6-6" /></svg>
          </button>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var fruit string
components.Select(c, &fruit, components.SelectProps{
    Options:     []string{"Apple", "Banana", "Grapes"},
    Placeholder: "Select a fruit",
})`}
      sections={[
        {
          id: "scrollable",
          title: "Scrollable",
          description: <>A long list of options scrolls within the popup.</>,
          demo: "select/scrollable",
          source: demoSrc,
          height: 280,
          // The popup's long list scrolls: keep the wheel in the demo.
          scroll: true,
          preview: (
            <button className="flex h-8 w-[200px] items-center justify-between rounded-lg border border-input px-2.5 text-sm text-muted-foreground">
              Select a timezone
              <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><path d="m6 9 6 6 6-6" /></svg>
            </button>
          ),
        },
      ]}
      api={[
        {
          name: "Select",
          description: <>Package <code>selectui</code> — <code>select</code> is a Go keyword. Arrows open and move among options; Enter chooses; Escape closes.</>,
          rows: [
            ["Options", "[]string", "—"],
            ["Placeholder", "string", '""'],
            ["Width", "float32", "0 (fit, min 160)"],
            ["Disabled", "bool", "false"],
            ["Title", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Scroll Area", to: "/docs/components/scroll-area" }}
      next={{ title: "Separator", to: "/docs/components/separator" }}
    />
  )
}