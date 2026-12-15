import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/input/demos.go?raw"

export function InputPage() {
  return (
    <ComponentPage
      title="Input"
      description="A single-line text field bound to the caller's string."
      hero={{
        id: "demo",
        demo: "input/demo",
        source: demoSrc,
        preview: <input placeholder="Email" className="h-8 w-64 rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none placeholder:text-muted-foreground" />,
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var email string
components.Input(c, &email, components.InputProps{Placeholder: "Email"})`}
      sections={[
        {
          id: "disabled",
          title: "Disabled",
          demo: "input/disabled",
          source: demoSrc,
          preview: <input disabled placeholder="Email" className="h-8 w-64 rounded-lg border border-input bg-transparent px-2.5 text-sm opacity-50" />,
        },
        {
          id: "invalid",
          title: "Invalid",
          description: <>Set <code>Invalid</code> to ring the field with the destructive color.</>,
          demo: "input/invalid",
          source: demoSrc,
          preview: <input placeholder="Email" className="h-8 w-64 rounded-lg border border-destructive bg-transparent px-2.5 text-sm ring-[3px] ring-destructive/20 outline-none" />,
        },
      ]}
      api={[
        {
          name: "Input",
          rows: [
            ["Placeholder", "string", '""'],
            ["Disabled", "bool", "false"],
            ["Invalid", "bool", "false"],
          ],
        },
      ]}
      prev={{ title: "Hover Card", to: "/docs/components/hover-card" }}
      next={{ title: "Input OTP", to: "/docs/components/input-otp" }}
    />
  )
}