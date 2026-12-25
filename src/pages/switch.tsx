import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/switchui/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["description", "Description"],
  ["choice-card", "Choice Card"],
  ["disabled", "Disabled"],
  ["invalid", "Invalid"],
  ["size", "Size"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function SwitchPage() {
  return (
    <DocsPage
      title="Switch"
      description="A control that allows the user to toggle between checked and not checked."
      toc={toc}
      prev={{ title: "Spinner", to: "/docs/components/spinner" }}
      next={{ title: "Table", to: "/docs/components/table" }}
    >
      <Example id="demo" demo="switch/demo" source={demoSrc} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
  "github.com/egoist/mygo/ui"
  "github.com/mingslife/shadcn-mygo/components"
)

// Keep airplane in application state.
airplane := ui.NewSignal(false)
components.Switch(airplane, components.SwitchProps{Title: "Airplane Mode"})`} />

      <DocHeading id="description">Description</DocHeading>
      <Example id="description-example" demo="switch/description" source={demoSrc} />

      <DocHeading id="choice-card">Choice Card</DocHeading>
      <p>Use a clickable card to group a switch with its label and description.</p>
      <Example id="choice-card-example" demo="switch/choice-card" source={demoSrc} height={360} />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Set <code>Disabled</code> to prevent changes to the switch.</p>
      <Example id="disabled-example" demo="switch/disabled" source={demoSrc} />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>Set <code>Invalid</code> when the switch value does not meet the field&apos;s validation requirements.</p>
      <Example id="invalid-example" demo="switch/invalid" source={demoSrc} />

      <DocHeading id="size">Size</DocHeading>
      <p>Use <code>SwitchSmall</code> or <code>SwitchDefault</code> to change the size.</p>
      <Example id="size-example" demo="switch/sizes" source={demoSrc} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="switch/rtl" source={demoSrc} height={320} scroll />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>Package <code>switchui</code> — <code>switch</code> is a Go keyword.</p>
      <ApiTable rows={[
        ["Size", "SwitchSize", "SwitchDefault"],
        ["Disabled", "bool", "false"],
        ["Invalid", "bool", "false"],
        ["Title", "string", '""'],
      ]} />
      <p>See <a href="https://base-ui.com/react/components/switch#api-reference">Base UI Switch</a> for the original React API.</p>
    </DocsPage>
  )
}