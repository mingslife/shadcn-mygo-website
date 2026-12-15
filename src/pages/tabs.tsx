import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/tabs/demos.go?raw"

export function TabsPage() {
  return (
    <ComponentPage
      title="Tabs"
      description="A set of layered sections of content, displayed one at a time."
      hero={{
        id: "demo",
        demo: "tabs/demo",
        source: demoSrc,
        height: 260,
        preview: (
          <div className="w-[360px] space-y-4">
            <div className="flex h-9 w-fit gap-0.5 rounded-lg bg-muted p-[3px]">
              <span className="rounded-md bg-background px-3 py-1 text-sm font-medium shadow-sm">Account</span>
              <span className="rounded-md px-3 py-1 text-sm font-medium text-muted-foreground">Password</span>
            </div>
            <p className="text-sm text-muted-foreground">Make changes to your account here.</p>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var selected int
components.Tabs(c, &selected, []string{"Account", "Password"})
if selected == 0 { /* account panel */ }`}
      api={[
        {
          name: "Tabs",
          description: <>Arrows, Home and End move the choice while the list has keyboard focus.</>,
          rows: [
            ["selected", "*int", "—"],
            ["labels", "[]string", "—"],
          ],
        },
      ]}
      prev={{ title: "Table", to: "/docs/components/table" }}
      next={{ title: "Textarea", to: "/docs/components/textarea" }}
    />
  )
}