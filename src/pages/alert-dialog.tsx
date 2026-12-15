import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/alertdialog/demos.go?raw"

export function AlertDialogPage() {
  return (
    <ComponentPage
      title="Alert Dialog"
      description="A modal dialog that interrupts the user with important content and expects a response."
      hero={{
        id: "demo",
        demo: "alert-dialog/demo",
        source: demoSrc,
        height: 360,
        preview: <button className="h-9 rounded-md border bg-background px-4 text-sm font-medium">Show Dialog</button>,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.AlertDialog(c, &open,
    "Are you absolutely sure?",
    "This action cannot be undone.",
    func() { /* Cancel and Continue buttons; set open = false */ })`}
      api={[
        {
          name: "AlertDialog",
          description: <>Built on the Dialog; backdrop clicks and Escape close it.</>,
          rows: [
            ["open", "*bool", "—"],
            ["title, description", "string", "—"],
            ["actions", "func()", "—"],
          ],
        },
      ]}
      prev={{ title: "Alert", to: "/docs/components/alert" }}
      next={{ title: "Aspect Ratio", to: "/docs/components/aspect-ratio" }}
    />
  )
}