import { useEffect, useState } from "react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/progress/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["label", "Label"],
  ["controlled", "Controlled"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Bar({ value, className }: { value: number; className?: string }) {
  return (
    <div className={`h-1 w-full overflow-hidden rounded-full bg-muted ${className ?? ""}`}>
      <div className="h-full bg-primary transition-all" style={{ width: `${value}%` }} />
    </div>
  )
}

function DemoPreview() {
  const [value, setValue] = useState(13)
  useEffect(() => {
    const timer = setTimeout(() => setValue(66), 500)
    return () => clearTimeout(timer)
  }, [])
  return <div className="w-[60%]"><Bar value={value} /></div>
}

function ControlledPreview() {
  const [value, setValue] = useState(50)
  return (
    <div className="flex w-full max-w-sm flex-col gap-4">
      <Bar value={value} />
      <input aria-label="Progress" type="range" min={0} max={100} step={1} value={value} onChange={(event) => setValue(Number(event.target.value))} className="w-full accent-primary" />
    </div>
  )
}

function RTLPreview() {
  const [language, setLanguage] = useState<"en" | "ar" | "he">("ar")
  const label = { en: "Upload progress", ar: "تقدم الرفع", he: "התקדמות העלאה" }[language]
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(event) => setLanguage(event.target.value as "en" | "ar" | "he")} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm">
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div className="flex flex-1 items-center justify-center px-10">
        <div dir={language === "en" ? "ltr" : "rtl"} className="flex w-full max-w-sm flex-col gap-3">
          <div className="flex items-center text-sm">
            <span className="font-medium">{label}</span>
            <span className="ms-auto text-muted-foreground tabular-nums">{language === "ar" ? "٥٦%" : "56%"}</span>
          </div>
          <Bar value={56} />
        </div>
      </div>
    </div>
  )
}

export function ProgressPage() {
  return (
    <DocsPage
      title="Progress"
      description="Displays an indicator showing the completion progress of a task, typically displayed as a progress bar."
      toc={toc}
      prev={{ title: "Popover", to: "/docs/components/popover" }}
      next={{ title: "Questionnaire", to: "/docs/components/questionnaire" }}
    >
      <Example
        id="demo"
        demo="progress/demo"
        source={demoSrc}
        preview={<DemoPreview />}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock lang="go" code={`components.Progress(33).Style(s.Width(384))`} />

      <DocHeading id="composition">Composition</DocHeading>
      <h3>With label and value</h3>
      <p>
        Use <code>Label</code> and <code>ShowValue</code> to add a label and value display above the bar.
      </p>
      <CodeBlock
        lang="go"
        code={`components.ProgressWith(56, components.ProgressProps{
    Label:     "Upload progress",
    ShowValue: true,
}).Style(s.Width(384))`}
      />
      <CodeBlock
        lang="text"
        code={`components.Progress / ProgressWith
├── Label   (Props.Label)
├── Value   (Props.ShowValue / ValueText)
└── Track
    └── Indicator`}
      />

      <DocHeading id="label">Label</DocHeading>
      <p>
        Use <code>Label</code> and <code>ShowValue</code> to add a label and value display.
      </p>
      <Example
        id="label-example"
        demo="progress/label"
        source={demoSrc}
        preview={
          <div className="flex w-full max-w-sm flex-col gap-3">
            <div className="flex items-center text-sm">
              <span className="font-medium">Upload progress</span>
              <span className="ms-auto text-muted-foreground tabular-nums">56%</span>
            </div>
            <Bar value={56} />
          </div>
        }
      />

      <DocHeading id="controlled">Controlled</DocHeading>
      <p>A progress bar that can be controlled by a slider.</p>
      <Example
        id="controlled-example"
        demo="progress/controlled"
        source={demoSrc}
        preview={<ControlledPreview />}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the progress in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support. The
        bar fills from the right, and the label row flips sides.
      </p>
      <Example
        id="rtl-example"
        demo="progress/rtl"
        source={demoSrc}
        preview={<RTLPreview />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Progress</h3>
      <p>
        <code>Progress(value float64) ui.Element</code> draws the bar at <code>value</code> percent.
        Width comes from the caller (<code>s.Fill</code> or <code>s.Width</code>); the track is 4 DIPs tall
        and reports its range to assistive technology.
      </p>
      <ApiTable
        rows={[
          ["value", "float64 (0..100)", "—"],
        ]}
      />
      <h3>ProgressWith</h3>
      <p>
        <code>ProgressWith(value, ProgressProps) ui.Element</code> draws the bar with a label row above it: the label
        at the start and the percentage at the end.
      </p>
      <ApiTable
        rows={[
          ["value", "float64 (0..100)", "—"],
          ["Label", "string", `""`],
          ["ShowValue", "bool", "false"],
          ["ValueText", "string", `""`],
        ]}
      />
    </DocsPage>
  )
}
