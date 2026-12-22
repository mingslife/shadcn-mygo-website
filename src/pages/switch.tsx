import * as React from "react"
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

function SwitchPreview({ label, small = false, disabled = false, invalid = false, initial = false }: {
  label: string
  small?: boolean
  disabled?: boolean
  invalid?: boolean
  initial?: boolean
}) {
  return (
    <span className={`relative inline-flex shrink-0 ${disabled ? "opacity-50" : ""}`}>
      <input type="checkbox" role="switch" aria-label={label} aria-invalid={invalid || undefined} disabled={disabled} defaultChecked={initial} className="peer sr-only" />
      <span className={`inline-flex items-center rounded-full border border-transparent bg-input peer-checked:bg-primary peer-checked:[&>span]:bg-primary-foreground peer-focus-visible:ring-[3px] peer-focus-visible:ring-ring/50 ${small ? "h-[14px] w-6 peer-checked:[&>span]:translate-x-[10px] rtl:peer-checked:[&>span]:-translate-x-[10px]" : "h-[18.4px] w-8 peer-checked:[&>span]:translate-x-[14px] rtl:peer-checked:[&>span]:-translate-x-[14px]"} ${invalid ? "border-destructive ring-[3px] ring-destructive/20" : ""}`}>
        <span className={`block rounded-full bg-background transition-transform dark:bg-foreground ${small ? "size-3" : "size-4"}`} />
      </span>
    </span>
  )
}

function DescriptionPreview({ invalid = false }: { invalid?: boolean }) {
  const title = invalid ? "Accept terms and conditions" : "Share across devices"
  const description = invalid ? "You must accept the terms and conditions to continue." : "Focus is shared across devices, and turns off when you leave the app."
  return (
    <label className="flex w-full max-w-sm items-start gap-2">
      <span className="flex flex-1 flex-col gap-0.5"><span className={`text-sm font-medium ${invalid ? "text-destructive" : ""}`}>{title}</span><span className="text-sm text-muted-foreground">{description}</span></span>
      <SwitchPreview label={title} invalid={invalid} />
    </label>
  )
}

function ChoicePreview() {
  return (
    <div className="flex w-full max-w-sm flex-col gap-5">
      {[
        ["Share across devices", "Focus is shared across devices, and turns off when you leave the app."],
        ["Enable notifications", "Receive notifications when focus mode is enabled or disabled."],
      ].map(([label, description], i) => (
        <label key={label} className="flex items-start gap-2 rounded-lg border p-2.5 has-[:checked]:border-primary/30 has-[:checked]:bg-primary/5">
          <span className="flex flex-1 flex-col gap-0.5"><span className="text-sm font-medium">{label}</span><span className="text-sm text-muted-foreground">{description}</span></span>
          <SwitchPreview label={label} initial={i === 1} />
        </label>
      ))}
    </div>
  )
}

function RTLPreview() {
  const [language, setLanguage] = React.useState("ar")
  const copy: Record<string, [string, string]> = {
    en: ["Share across devices", "Focus is shared across devices, and turns off when you leave the app."],
    ar: ["المشاركة عبر الأجهزة", "يتم مشاركة التركيز عبر الأجهزة، ويتم إيقاف تشغيله عند مغادرة التطبيق."],
    he: ["שיתוף בין מכשירים", "המיקוד משותף בין מכשירים, וכבה כשאתה עוזב את האפליקציה."],
  }
  const [title, description] = copy[language]
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(e) => setLanguage(e.target.value)} className="h-9 w-36 rounded-md border bg-background px-3 text-sm">
          <option value="en">English</option><option value="ar">Arabic (العربية)</option><option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div className="flex flex-1 items-center justify-center px-6">
        <label dir={language === "en" ? "ltr" : "rtl"} className="flex w-full max-w-sm items-start gap-2">
          <span className="flex flex-1 flex-col gap-0.5"><span className="text-sm font-medium">{title}</span><span className="text-sm text-muted-foreground">{description}</span></span>
          <SwitchPreview label={title} />
        </label>
      </div>
    </div>
  )
}

export function SwitchPage() {
  return (
    <DocsPage
      title="Switch"
      description="A control that allows the user to toggle between checked and not checked."
      toc={toc}
      prev={{ title: "Spinner", to: "/docs/components/spinner" }}
      next={{ title: "Table", to: "/docs/components/table" }}
    >
      <Example id="demo" demo="switch/demo" source={demoSrc} preview={<label className="flex items-center gap-2 text-sm font-medium"><SwitchPreview label="Airplane Mode" />Airplane Mode</label>} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"

// Keep airplane in application state.
airplane := ui.NewSignal(false)
components.Switch(airplane, components.SwitchProps{Title: "Airplane Mode"})`} />

      <DocHeading id="description">Description</DocHeading>
      <Example id="description-example" demo="switch/description" source={demoSrc} preview={<DescriptionPreview />} />

      <DocHeading id="choice-card">Choice Card</DocHeading>
      <p>Use a clickable card to group a switch with its label and description.</p>
      <Example id="choice-card-example" demo="switch/choice-card" source={demoSrc} height={360} preview={<ChoicePreview />} />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Set <code>Disabled</code> to prevent changes to the switch.</p>
      <Example id="disabled-example" demo="switch/disabled" source={demoSrc} preview={<label className="flex items-center gap-2 text-sm font-medium"><SwitchPreview label="Disabled" disabled /><span className="opacity-50">Disabled</span></label>} />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>Set <code>Invalid</code> when the switch value does not meet the field&apos;s validation requirements.</p>
      <Example id="invalid-example" demo="switch/invalid" source={demoSrc} preview={<DescriptionPreview invalid />} />

      <DocHeading id="size">Size</DocHeading>
      <p>Use <code>SwitchSmall</code> or <code>SwitchDefault</code> to change the size.</p>
      <Example id="size-example" demo="switch/sizes" source={demoSrc} preview={<div className="flex w-40 flex-col gap-4">{[true, false].map((small) => <label key={String(small)} className="flex items-center gap-2 text-sm font-medium"><SwitchPreview label={small ? "Small" : "Default"} small={small} />{small ? "Small" : "Default"}</label>)}</div>} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="switch/rtl" source={demoSrc} height={320} scroll preview={<RTLPreview />} />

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