import { ComponentPage } from "@/components/component-page"
import demoSrc from "@catalog/inputotp/demos.go?raw"

export function InputOTPPage() {
  return (
    <ComponentPage
      title="Input OTP"
      description="A one-time-code field of joined cells, with a caret and paste support."
      hero={{
        id: "demo",
        demo: "inputotp/demo",
        source: demoSrc,
        height: 180,
        preview: (
          <div className="flex items-center gap-2 text-sm">
            <div className="flex">
              {["1", "2", "3"].map((d, i) => (
                <span key={i} className="flex size-9 items-center justify-center border-y border-r first:rounded-l-md first:border-l">{d}</span>
              ))}
            </div>
            <span className="text-muted-foreground">−</span>
            <div className="flex">
              {[0, 1, 2].map((i) => (
                <span key={i} className="flex size-9 items-center justify-center border-y border-r last:rounded-r-md" />
              ))}
            </div>
          </div>
        ),
      }}
      usage={`import "github.com/mingslife/shadcn-mygo/components"

var code string
components.InputOTP(c, &code, components.InputOTPProps{
    Separator: 3,        // a dash after the third cell
    Filter: components.InputOTPDigits,  // keep digits only, even on paste
})`}
      sections={[
        {
          id: "invalid",
          title: "Invalid",
          description: <>Invalid borders the cells with the destructive color, as aria-invalid does.</>,
          demo: "inputotp/invalid",
          source: demoSrc,
          height: 140,
          preview: <div className="flex"><span className="size-9 rounded-l-md border border-destructive" /><span className="size-9 rounded-r-md border border-destructive" /></div>,
        },
      ]}
      api={[
        {
          name: "Input",
          description: (
            <>
              The cells over one hidden input: typing, pasting and editing work on the whole code;
              the active cell rings and blinks a caret. MaxLength caps the code at the cell count.
            </>
          ),
          rows: [
            ["value", "*string", "—"],
            ["Props.Length", "int", "6"],
            ["Props.Separator", "int", "0 (none)"],
            ["Props.Disabled", "bool", "false"],
            ["Props.Invalid", "bool", "false"],
            ["Props.Filter", "func(rune) bool", "nil"],
            ["Props.Title", "string", '"One-time code"'],
          ],
        },
        {
          name: "Digits",
          description: <>A Filter accepting 0-9 only, as the docs&apos; digits pattern.</>,
          rows: [["r", "rune", "—"]],
        },
      ]}
      prev={{ title: "Input", to: "/docs/components/input" }}
      next={{ title: "Input Group", to: "/docs/components/input-group" }}
    />
  )
}
