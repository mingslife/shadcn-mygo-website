import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/command/demos.go?raw"

export function CommandPage() {
  return (
    <ComponentPage
      title="Command"
      description="Fast, composable command menu for the keyboard, in a dialog or a popover."
      hero={{
        id: "demo",
        demo: "command/demo",
        source: demoSrc,
        height: 380,
        preview: (
          <div className="w-[380px] overflow-hidden rounded-xl border shadow-md">
            <div className="flex items-center gap-2 border-b px-3 py-2 text-sm text-muted-foreground">
              <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2"><circle cx="11" cy="11" r="8" /><path d="m21 21-4.3-4.3" /></svg>
              Type a command or search...
            </div>
            <div className="p-1 text-sm">
              <p className="px-2 py-1.5 text-xs font-medium text-muted-foreground">Suggestions</p>
              <p className="rounded-md px-2 py-1.5">Calendar</p>
              <p className="rounded-md px-2 py-1.5">Search Emoji</p>
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

state := &components.CommandState{Highlighted: -1, Chosen: -1}
components.Command(c, state, components.CommandProps{Placeholder: "Type a command..."}, func() {
    components.CommandGroup(c, "Suggestions", func() {
        components.CommandItem(c, state, 0, "Calendar", calendarIcon)
    })
})`}
      api={[
        {
          name: "State",
          description: (
            <>
              The palette owns its query and highlight: <code>Chosen</code> is the item clicked this
              frame, -1 for none.
            </>
          ),
          rows: [
            ["Query", "string", '""'],
            ["Highlighted", "int", "-1"],
            ["Chosen", "int", "-1"],
          ],
        },
      ]}
      prev={{ title: "Combobox", to: "/docs/components/combobox" }}
      next={{ title: "Context Menu", to: "/docs/components/context-menu" }}
    />
  )
}