import { useState } from "react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/input/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["basic", "Basic"],
  ["field", "Field"],
  ["field-group", "Field Group"],
  ["disabled", "Disabled"],
  ["invalid", "Invalid"],
  ["file", "File"],
  ["inline", "Inline"],
  ["grid", "Grid"],
  ["required", "Required"],
  ["badge", "Badge"],
  ["input-group", "Input Group"],
  ["button-group", "Button Group"],
  ["form", "Form"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

const inputCls =
  "h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-sm outline-none placeholder:text-muted-foreground"

function FieldPreview({
  label,
  placeholder,
  description,
  type = "text",
  disabled = false,
  invalid = false,
  required = false,
  wide = false,
}: {
  label: string
  placeholder: string
  description?: string
  type?: string
  disabled?: boolean
  invalid?: boolean
  required?: boolean
  wide?: boolean
}) {
  return (
    <div className={`flex w-full ${wide ? "" : "max-w-xs"} flex-col gap-2 ${disabled ? "opacity-50" : ""}`}>
      <span className={`text-sm font-medium leading-snug ${invalid ? "text-destructive" : ""}`}>
        {label}
        {required && <span className="text-destructive"> *</span>}
      </span>
      <input
        type={type}
        placeholder={placeholder}
        disabled={disabled}
        required={required}
        aria-invalid={invalid || undefined}
        className={`${inputCls} ${disabled ? "bg-input/50" : ""} ${invalid ? "border-destructive ring-[3px] ring-destructive/20" : ""}`}
      />
      {description && (
        <span className="text-sm text-muted-foreground">{description}</span>
      )}
    </div>
  )
}

function RTLPreview() {
  const [language, setLanguage] = useState<"ar" | "en" | "he">("ar")
  const [label, description] = {
    ar: ["مفتاح API", "مفتاح API الخاص بك مشفر ومخزن بأمان."],
    en: ["API Key", "Your API key is encrypted and stored securely."],
    he: ["מפתח API", "מפתח ה-API שלך מוצפן ונשמר בצורה מאובטחת."],
  }[language]
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(event) => setLanguage(event.target.value as "ar" | "en" | "he")} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm">
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div dir={language === "en" ? "ltr" : "rtl"} className="flex flex-1 items-center justify-center px-5">
        <FieldPreview label={label} type="password" placeholder="sk-..." description={description} />
      </div>
    </div>
  )
}

export function InputPage() {
  return (
    <DocsPage
      title="Input"
      description="A text input component for forms and user data entry with built-in styling and accessibility features."
      toc={toc}
      prev={{ title: "Hover Card", to: "/docs/components/hover-card" }}
      next={{ title: "Input Group", to: "/docs/components/input-group" }}
    >
      <Example
        id="demo"
        demo="input/demo"
        source={demoSrc}
        height={200}
        preview={
          <FieldPreview
            label="API Key"
            type="password"
            placeholder="sk-..."
            description="Your API key is encrypted and stored securely."
          />
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components/input"
)`} />
      <CodeBlock
        lang="go"
        code={`value := ui.NewSignal("")
input.Input(value, input.Props{})`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <Example
        id="basic-example"
        demo="input/basic"
        source={demoSrc}
        height={140}
        preview={<input placeholder="Enter text" className={`${inputCls} max-w-xs`} />}
      />

      <DocHeading id="field">Field</DocHeading>
      <p>
        Use <code>Field</code> with <code>Label</code> and <code>Description</code> to create an input with a label and
        description.
      </p>
      <Example
        id="field-example"
        demo="input/field"
        source={demoSrc}
        height={200}
        preview={
          <FieldPreview
            label="Username"
            placeholder="Enter your username"
            description="Choose a unique username for your account."
          />
        }
      />

      <DocHeading id="field-group">Field Group</DocHeading>
      <p>
        Use <code>FieldGroup</code> to show multiple <code>Field</code> blocks and to build forms.
      </p>
      <Example
        id="fieldgroup-example"
        demo="input/fieldgroup"
        source={demoSrc}
        height={320}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-5">
            <FieldPreview label="Name" placeholder="Jordan Lee" />
            <FieldPreview label="Email" type="email" placeholder="name@example.com" description="We'll send updates to this address." />
            <div className="flex gap-2">
              <button className="h-8 rounded-lg border border-input px-3 text-sm font-medium">Reset</button>
              <button className="h-8 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">Submit</button>
            </div>
          </div>
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to disable the input, and on the <code>Field</code> to fade its label and description.
      </p>
      <Example
        id="disabled-example"
        demo="input/disabled"
        source={demoSrc}
        height={200}
        preview={
          <FieldPreview label="Email" type="email" placeholder="Email" description="This field is currently disabled." disabled />
        }
      />

      <DocHeading id="invalid">Invalid</DocHeading>
      <p>
        Set <code>Invalid</code> to mark the input as invalid. Use a destructive-colored label and a description
        to match the invalid field example.
      </p>
      <Example
        id="invalid-example"
        demo="input/invalid"
        source={demoSrc}
        height={200}
        preview={
          <FieldPreview label="Invalid Input" placeholder="Error" description="This field contains validation errors." invalid />
        }
      />

      <DocHeading id="file">File</DocHeading>
      <p>
        Set <code>File</code> to draw a file chooser. Attach <code>OnClick</code> to the returned element
        and update the signal after selection; native apps can use <code>mygo.Dialog.Open</code>.
        The web preview does not open a file dialog.
      </p>
      <Example
        id="file-example"
        demo="input/file"
        source={demoSrc}
        height={200}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <span className="text-sm font-medium">Picture</span>
            <div className="flex h-8 items-center gap-2 rounded-lg border border-input py-0.5 pe-2.5 ps-1 text-[13px]">
              <span className="flex h-6 items-center rounded-md border border-input bg-muted/50 px-2">Choose File</span>
              <span className="text-muted-foreground">No file chosen</span>
            </div>
            <span className="text-sm text-muted-foreground">Select a picture to upload.</span>
          </div>
        }
      />

      <DocHeading id="inline">Inline</DocHeading>
      <p>
        Use a horizontal row to create an inline input. Pair with <code>Button</code> to create a search input with a
        button.
      </p>
      <Example
        id="inline-example"
        demo="input/inline"
        source={demoSrc}
        height={140}
        preview={
          <div className="flex w-full max-w-xs gap-2">
            <input type="search" placeholder="Search..." className={inputCls} />
            <button className="h-8 shrink-0 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">Search</button>
          </div>
        }
      />

      <DocHeading id="grid">Grid</DocHeading>
      <p>Use a grid layout to place multiple inputs side by side.</p>
      <Example
        id="grid-example"
        demo="input/grid"
        source={demoSrc}
        height={180}
        preview={
          <div className="grid w-full max-w-sm grid-cols-2 gap-5">
            <FieldPreview label="First Name" placeholder="Jordan" />
            <FieldPreview label="Last Name" placeholder="Lee" />
          </div>
        }
      />

      <DocHeading id="required">Required</DocHeading>
      <p>
        Set <code>Required</code> on the <code>Field</code> to mark the label. This is visual only; validate the value
        yourself.
      </p>
      <Example
        id="required-example"
        demo="input/required"
        source={demoSrc}
        height={200}
        preview={
          <FieldPreview label="Required Field" placeholder="This field is required" description="This field must be filled out." required />
        }
      />

      <DocHeading id="badge">Badge</DocHeading>
      <p>
        Use <code>Badge</code> in the label to highlight a recommended field.
      </p>
      <Example
        id="badge-example"
        demo="input/badge"
        source={demoSrc}
        height={170}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <span className="flex items-center text-sm font-medium">
              Webhook URL
              <span className="ms-auto rounded-full bg-secondary px-2 py-0.5 text-xs font-medium text-secondary-foreground">Beta</span>
            </span>
            <input type="url" placeholder="https://api.example.com/webhook" className={inputCls} />
          </div>
        }
      />

      <DocHeading id="input-group">Input Group</DocHeading>
      <p>
        To add icons, text, or buttons inside an input, use <code>InputGroup</code>. See the{" "}
        <a href="/docs/components/input-group">Input Group</a> component for more examples.
      </p>
      <Example
        id="input-group-example"
        demo="input/input-group"
        source={demoSrc}
        height={180}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <span className="text-sm font-medium">Website URL</span>
            <div className="flex h-8 items-center rounded-lg border border-input text-sm">
              <span className="ps-2.5 text-muted-foreground">https://</span>
              <input placeholder="example.com" className="min-w-0 grow bg-transparent px-1.5 outline-none placeholder:text-muted-foreground" />
              <span className="pe-2.5 text-muted-foreground">ⓘ</span>
            </div>
          </div>
        }
      />

      <DocHeading id="button-group">Button Group</DocHeading>
      <p>
        To add buttons to an input, use <code>ButtonGroup</code>. See the{" "}
        <a href="/docs/components/button-group">Button Group</a> component for more examples.
      </p>
      <Example
        id="button-group-example"
        demo="input/button-group"
        source={demoSrc}
        height={180}
        preview={
          <div className="flex w-full max-w-xs flex-col gap-2">
            <span className="text-sm font-medium">Search</span>
            <div className="flex">
              <input placeholder="Type to search..." className="h-8 grow rounded-s-lg border border-input px-2.5 text-sm outline-none placeholder:text-muted-foreground" />
              <button className="h-8 rounded-e-lg border border-s-0 border-input px-3 text-sm font-medium">Search</button>
            </div>
          </div>
        }
      />

      <DocHeading id="form">Form</DocHeading>
      <p>A full form example with multiple inputs, a select, and buttons. Submit checks that Name is present; Cancel resets the values.</p>
      <Example
        id="form-example"
        demo="input/form"
        source={demoSrc}
        height={560}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-5">
            <FieldPreview label="Name" placeholder="Evil Rabbit" wide />
            <FieldPreview label="Email" type="email" placeholder="john@example.com" description="We'll never share your email with anyone." wide />
            <div className="grid grid-cols-2 gap-4">
              <FieldPreview label="Phone" type="tel" placeholder="+1 (555) 123-4567" />
              <div className="flex flex-col gap-1.5">
                <span className="text-sm font-medium">Country</span>
                <div className="flex h-8 items-center justify-between rounded-lg border border-input px-2.5 text-sm">
                  United States <span className="text-muted-foreground">▾</span>
                </div>
              </div>
            </div>
            <FieldPreview label="Address" placeholder="123 Main St" wide />
            <div className="flex gap-2">
              <button className="h-8 rounded-lg border border-input px-3 text-sm font-medium">Cancel</button>
              <button className="h-8 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">Submit</button>
            </div>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the field in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL layout.
        The live example also switches between Arabic, English, and Hebrew.
      </p>
      <Example
        id="rtl-example"
        demo="input/rtl"
        source={demoSrc}
        height={260}
        preview={<RTLPreview />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Input</h3>
      <p>
        <code>input.Input(value, p) ui.Element</code> edits the caller-owned string. Use the returned element
        to inspect focus, changes, or file-button clicks. <code>Invalid</code> exposes invalid state as well as styling;
        input types such as email, URL, and search are plain text and require application validation.
      </p>
      <ApiTable
        rows={[
          ["value", "*ui.Signal[string]", "—"],
          ["Placeholder", "string", `""`],
          ["Disabled", "bool", "false"],
          ["Invalid", "bool", "false"],
          ["Password", "bool", "false"],
          ["File", "bool", "false"],
        ]}
      />
    </DocsPage>
  )
}