import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/field/demos.go?raw"

export function FieldPage() {
  return (
    <ComponentPage
      title="Field"
      description="Combine labels, controls and help text to compose accessible form fields."
      hero={{
        id: "demo",
        demo: "field/demo",
        source: demoSrc,
        height: 460,
        preview: (
          <div className="w-[360px] space-y-4">
            <div>
              <p className="text-base font-medium">Payment Details</p>
            </div>
            <div className="space-y-2">
              <p className="text-sm font-medium">Payment Method</p>
              <input placeholder="Visa ending in 1234" className="h-8 w-full rounded-lg border border-input px-2.5 text-sm outline-none" />
              <p className="text-[13px] text-muted-foreground">All transactions are secure and encrypted.</p>
            </div>
            <div className="space-y-2">
              <p className="text-sm font-medium">Name on Card *</p>
              <input placeholder="Evil Rabbit" className="h-8 w-full rounded-lg border border-input px-2.5 text-sm outline-none" />
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

components.Field(c, components.FieldProps{Label: "Email", Description: "We never share it."}, func() ui.Element {
    return components.Input(c, &email, components.InputProps{Placeholder: "m@example.com"})
})`}
      sections={[
        {
          id: "invalid",
          title: "Invalid",
          description: <>Set <code>Error</code> to show the message and color it destructively.</>,
          demo: "field/invalid",
          source: demoSrc,
          preview: (
            <div className="w-[320px] space-y-2">
              <p className="text-sm font-medium text-destructive">Username *</p>
              <input placeholder="shadcn" className="h-8 w-full rounded-lg border border-destructive px-2.5 text-sm ring-[3px] ring-destructive/20 outline-none" />
              <p className="text-[13px] text-destructive">This username is already taken.</p>
            </div>
          ),
        },
      ]}
      api={[
        {
          name: "Field",
          description: (
            <>
              The label is bound to the control the <code>control</code> closure returns, so clicking
              it focuses (or toggles) the control, as <code>label[for]</code>.
            </>
          ),
          rows: [
            ["Label", "string", '""'],
            ["Description", "string", '""'],
            ["Error", "string", '""'],
            ["Required", "bool", "false"],
            ["Disabled", "bool", "false"],
          ],
        },
        { name: "Set", rows: [["legend", "string", "—"], ["content", "func()", "—"]] },
      ]}
      prev={{ title: "Empty", to: "/docs/components/empty" }}
      next={{ title: "Hover Card", to: "/docs/components/hover-card" }}
    />
  )
}