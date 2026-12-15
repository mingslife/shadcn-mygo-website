import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/checkbox/demos.go?raw"

export function CheckboxPage() {
  return (
    <ComponentPage
      title="Checkbox"
      description="A control that allows the user to toggle between checked and not checked."
      hero={{
        id: "demo",
        demo: "checkbox/demo",
        source: demoSrc,
        preview: (
          <label className="flex items-center gap-2 text-sm font-medium">
            <input type="checkbox" className="size-4 accent-[oklch(0.205_0_0)]" /> Accept terms and conditions
          </label>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var accept bool
components.Checkbox(c, &accept, components.CheckboxProps{Title: "Accept terms"})`}
      sections={[
        {
          id: "disabled",
          title: "Disabled",
          demo: "checkbox/disabled",
          source: demoSrc,
          preview: (
            <label className="flex items-center gap-2 text-sm font-medium opacity-50">
              <input type="checkbox" defaultChecked disabled className="size-4" /> Accept terms and conditions
            </label>
          ),
        },
      ]}
      api={[
        {
          name: "Checkbox",
          rows: [
            ["Disabled", "bool", "false"],
            ["Invalid", "bool", "false"],
            ["Title", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Chart", to: "/docs/components/chart" }}
      next={{ title: "Code Block", to: "/docs/components/code-block" }}
    />
  )
}