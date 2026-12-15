import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/switchui/demos.go?raw"

export function SwitchPage() {
  return (
    <ComponentPage
      title="Switch"
      description="A control that allows the user to toggle between on and off."
      hero={{
        id: "demo",
        demo: "switch/demo",
        source: demoSrc,
        preview: (
          <label className="flex items-center gap-2 text-sm font-medium">
            <span className="inline-flex h-[18.4px] w-8 items-center rounded-full bg-input p-[1.2px]">
              <span className="size-4 rounded-full bg-background shadow" />
            </span>
            Airplane Mode
          </label>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var airplane bool
components.Switch(c, &airplane, components.SwitchProps{Title: "Airplane Mode"})`}
      sections={[
        {
          id: "small",
          title: "Small",
          description: <>Use <code>Size: components.SwitchSmall</code> for a 24×14 track with a 12 thumb.</>,
          demo: "switch/small",
          source: demoSrc,
          preview: (
            <label className="flex items-center gap-2 text-sm font-medium">
              <span className="inline-flex h-[14px] w-6 items-center rounded-full bg-input p-[1px]">
                <span className="size-3 rounded-full bg-background shadow" />
              </span>
              Notifications
            </label>
          ),
        },
      ]}
      api={[
        {
          name: "Switch",
          description: <>Package <code>switchui</code> — <code>switch</code> is a Go keyword.</>,
          rows: [
            ["Size", "Default | Small", "Default"],
            ["Disabled", "bool", "false"],
            ["Title", "string", '""'],
          ],
        },
      ]}
      prev={{ title: "Spinner", to: "/docs/components/spinner" }}
      next={{ title: "Table", to: "/docs/components/table" }}
    />
  )
}