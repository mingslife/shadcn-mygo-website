import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/alert/demos.go?raw"

export function AlertPage() {
  return (
    <ComponentPage
      title="Alert"
      description="Displays a callout for important information."
      hero={{
        id: "demo",
        demo: "alert/demo",
        source: demoSrc,
        preview: (
          <div className="w-[420px] rounded-lg border px-4 py-3 text-sm">
            <p className="font-medium">Account updated</p>
            <p className="text-muted-foreground">Your profile has been updated successfully.</p>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Alert(c, "Account updated", "Your profile has been updated.", components.AlertProps{Icon: checkCircle})`}
      sections={[
        {
          id: "destructive",
          title: "Destructive",
          demo: "alert/destructive",
          source: demoSrc,
          preview: (
            <div className="w-[420px] rounded-lg border border-destructive/50 px-4 py-3 text-sm text-destructive">
              <p className="font-medium">Payment failed</p>
              <p className="text-destructive/90">Your payment could not be processed.</p>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Alert",
          rows: [
            ["Variant", "Default | Destructive", "Default"],
            ["Icon", "*ui.SVG", "nil"],
          ],
        },
      ]}
      prev={{ title: "Accordion", to: "/docs/components/accordion" }}
      next={{ title: "Alert Dialog", to: "/docs/components/alert-dialog" }}
    />
  )
}