import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/dialog/demos.go?raw"

export function DialogPage() {
  return (
    <ComponentPage
      title="Dialog"
      description="A window overlaid on the primary window, rendering content underneath inert."
      hero={{
        id: "demo",
        demo: "dialog/demo",
        source: demoSrc,
        height: 480,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Edit Profile</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var open bool
components.Dialog(c, &open, components.DialogProps{Title: "Edit profile"}, func() {
    components.DialogHeader(c, "Edit profile", "Make changes to your profile here.")
    // fields...
    components.DialogFooter(c, func() { /* actions; set open = false to close */ })
})`}
      api={[
        {
          name: "Dialog",
          description: <>Clicking the backdrop or pressing Escape sets <code>*open</code> to false.</>,
          rows: [
            ["Width", "float32", "448"],
            ["Title", "string", '""'],
          ],
        },
        { name: "Header", rows: [["title", "string", '""'], ["description", "string", '""']] },
      ]}
      prev={{ title: "Date Picker", to: "/docs/components/date-picker" }}
      next={{ title: "Drawer", to: "/docs/components/drawer" }}
    />
  )
}