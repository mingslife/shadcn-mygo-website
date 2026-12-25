import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/inputotp/demos.go?raw"

const toc: TocItem[] = [
  ["about", "About"],
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["pattern", "Pattern"],
  ["separator", "Separator"],
  ["disabled", "Disabled"],
  ["controlled", "Controlled"],
  ["invalid", "Invalid"],
  ["four-digits", "Four Digits"],
  ["alphanumeric", "Alphanumeric"],
  ["form", "Form"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function InputOTPPage() {
  return (
    <DocsPage
      title="Input OTP"
      description="An accessible one-time password input with copy and paste support."
      toc={toc}
      prev={{ title: "Input Group", to: "/docs/components/input-group" }}
      next={{ title: "Item", to: "/docs/components/item" }}
    >
      <Example id="demo" demo="input-otp/demo" source={demoSrc} height={150} />

      <DocHeading id="about">About</DocHeading>
      <p>
        Inspired by <a href="https://github.com/guilhermerodz/input-otp">input-otp</a>, this MyGo implementation
        uses one native text input to edit the code displayed in the cells. It does not require the React package.
      </p>

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components/inputotp"`} />
      <CodeBlock
        lang="go"
        code={`code := ui.NewSignal("")
inputotp.Input(code, inputotp.Props{Separator: 3, Filter: inputotp.Digits})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>InputOTP</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`inputotp.Input
├── cells (Length)
├── Separator / Separators (group dashes)
└── Filter (the pattern)`}
      />

      <DocHeading id="pattern">Pattern</DocHeading>
      <p>
        Use <code>Filter</code> to define the accepted characters; <code>inputotp.Digits</code> keeps 0-9 only.
        A nil filter accepts ASCII letters and digits. A filtered paste discards rejected characters.
      </p>
      <Example
        id="pattern-example"
        demo="input-otp/pattern"
        source={demoSrc}
        height={180}
      />

      <DocHeading id="separator">Separator</DocHeading>
      <p>
        Use <code>Separators</code> to split the cells into groups with dashes.
      </p>
      <Example
        id="separator-example"
        demo="input-otp/separator"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to disable the input.
      </p>
      <Example
        id="disabled-example"
        demo="input-otp/disabled"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="controlled">Controlled</DocHeading>
      <p>
        The value lives in the caller's <code>*ui.Signal[string]</code>: read it to show what was entered, write it to set the
        code.
      </p>
      <Example
        id="controlled-example"
        demo="input-otp/controlled"
        source={demoSrc}
        height={190}
      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>
        Set <code>Invalid</code> to border the cells with the destructive color.
      </p>
      <Example
        id="invalid-example"
        demo="input-otp/invalid"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="four-digits">Four Digits</DocHeading>
      <p>
        Set <code>Length: 4</code> and <code>Filter: inputotp.Digits</code> for a four-digit PIN.
      </p>
      <Example
        id="four-digits-example"
        demo="input-otp/four-digits"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="alphanumeric">Alphanumeric</DocHeading>
      <p>
        Pass a <code>Filter</code> accepting letters and digits for alphanumeric codes.
      </p>
      <Example
        id="alphanumeric-example"
        demo="input-otp/alphanumeric"
        source={demoSrc}
        height={150}
      />

      <DocHeading id="form">Form</DocHeading>
      <p>A verification form inside a card, with larger cells. Connect the buttons to your own verification and resend actions.</p>
      <Example
        id="form-example"
        demo="input-otp/form"
        source={demoSrc}
        height={480}
        scroll
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the input in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="input-otp/rtl"
        source={demoSrc}
        height={260}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Input</h3>
      <p>
        <code>inputotp.Input(value, props)</code> edits the <code>*ui.Signal[string]</code>; the active cell rings
        and blinks a caret while focused. Length limits user edits in UTF-16 code units; caller-set values are not truncated.
        Separator positions are cell counts, and <code>Separators</code> takes precedence over <code>Separator</code>.
      </p>
      <ApiTable
        rows={[
          ["value", "*ui.Signal[string]", "—"],
          ["Length", "int", "6"],
          ["Separator", "int", "0"],
          ["Separators", "[]int", "nil"],
          ["CellWidth, CellHeight", "float32", "32"],
          ["FontSize", "float32", "14"],
          ["Disabled", "bool", "false"],
          ["Invalid", "bool", "false"],
          ["Filter", "func(rune) bool", "nil"],
          ["Title", "string", `"One-time code"`],
        ]}
      />
      <h3>Digits</h3>
      <p>
        <code>inputotp.Digits(r rune) bool</code> accepts 0-9 only, for <code>Filter</code>.
      </p>
      <ApiTable rows={[["r", "rune", "—"]]} />
    </DocsPage>
  )
}