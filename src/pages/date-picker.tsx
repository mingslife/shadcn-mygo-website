import { useState } from "react"
import { CalendarIcon, ChevronDown } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { DocHeading, DocsPage, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/datepicker/demos.go?raw"
import rangeSrc from "@catalog/datepicker/range.go?raw"
import inputSrc from "@catalog/datepicker/input.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["range-picker", "Range Picker"],
  ["date-of-birth", "Date of Birth"],
  ["input", "Input"],
  ["time-picker", "Time Picker"],
  ["natural-language-picker", "Natural Language Picker"],
  ["rtl", "RTL"],
]

function Trigger({ rtl = false }: { rtl?: boolean }) {
  return (
    <button
      type="button"
      dir={rtl ? "rtl" : "ltr"}
      className="flex h-8 w-[212px] items-center justify-between rounded-lg border bg-background px-2.5 text-sm text-muted-foreground"
    >
      {rtl ? "اختر تاريخًا" : "Pick a date"}
      <ChevronDown className="size-4" />
    </button>
  )
}

function FieldPreview({ label, value, icon }: {
  label: string
  value: string
  icon?: "range" | "input" | "dropdown"
}) {
  return (
    <div className="flex flex-col gap-1.5 text-sm">
      <span className="font-medium">{label}</span>
      <div className="flex h-8 items-center gap-1.5 rounded-lg border bg-background px-2.5 whitespace-nowrap">
        {icon === "range" && <CalendarIcon className="size-4" />}
        {value}
        {icon === "input" && <CalendarIcon className="ms-auto size-4" />}
        {icon === "dropdown" && <ChevronDown className="ms-auto size-4" />}
      </div>
    </div>
  )
}

export function DatePickerPage() {
  const [today] = useState(() => new Date())
  const year = today.getFullYear()
  const scheduled = new Date(year, today.getMonth(), today.getDate() + 2)
  return (
    <DocsPage
      title="Date Picker"
      description="A date picker component with range and presets."
      toc={toc}
      prev={{ title: "Data Table", to: "/docs/components/data-table" }}
      next={{ title: "Dialog", to: "/docs/components/dialog" }}
    >
      <Example id="demo" demo="date-picker/demo" source={demoSrc} height={400} align="start" preview={<Trigger />} />

      <DocHeading id="installation">Installation</DocHeading>
      <p>
        The Date Picker combines <a href="/docs/components/popover#installation">Popover</a>{" "}
        and <a href="/docs/components/calendar#installation">Calendar</a>. Both are included in shadcn-mygo.
      </p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <p>
        Use <code>components.DatePicker</code> for a single date. Keep the selection and open
        state between frames. A zero <code>time.Time</code> shows the placeholder.
      </p>
      <CodeBlock
        lang="go"
        title="example/date_picker.go"
        lineNumbers
        code={`package example

import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

var (
    date = ui.NewSignal(time.Time{})
    open = ui.NewSignal(false)
)

func DatePickerDemo() {
    components.DatePicker(date, open, components.DatePickerProps{
        Placeholder: "Pick a date",
        Title:       "Date",
    })
}`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        For a custom trigger or a range, compose the parts directly. Pass the trigger
        to <code>Popover</code> and render <code>Calendar</code> inside its content.
      </p>
      <CodeBlock lang="text" code={`Popover
├── Button or InputGroup with a calendar button
└── Content
    └── Calendar`} />

      <DocHeading id="basic">Basic</DocHeading>
      <p>Pair a single-date picker with a <a href="/docs/components/field">Field</a> label.</p>
      <Example
        id="basic-example"
        demo="date-picker/basic"
        source={demoSrc}
        height={400}
        align="start"
        preview={<div className="w-44"><FieldPreview label="Date" value="Pick a date" /></div>}
      />

      <DocHeading id="range-picker">Range Picker</DocHeading>
      <p>
        Choose a start and end date with <code>CalendarRange</code>. The calendar shows
        two months side by side when there’s room.
      </p>
      <Example
        id="range-example"
        demo="date-picker/range"
        source={rangeSrc}
        height={470}
        align="start"
        preview={
          <div className="w-60">
            <FieldPreview label="Date Picker Range" value={`Jan 20, ${year} - Feb 09, ${year}`} icon="range" />
          </div>
        }
      />

      <DocHeading id="date-of-birth">Date of Birth</DocHeading>
      <p>
        Set <code>Caption</code> to <code>CalendarDropdown</code> to jump directly to a
        month and year before choosing a day.
      </p>
      <Example
        id="dob-example"
        demo="date-picker/dob"
        source={demoSrc}
        height={460}
        align="start"
        scroll
        preview={<div className="w-44"><FieldPreview label="Date of birth" value="Select date" /></div>}
      />

      <DocHeading id="input">Input</DocHeading>
      <p>
        Type a date such as <code>June 01, 2025</code> or <code>2025-06-01</code>.
        Press <kbd>↓</kbd> or click the calendar icon to pick a day from that month.
      </p>
      <Example
        id="input-example"
        demo="date-picker/input"
        source={inputSrc}
        height={400}
        align="start"
        preview={<div className="w-48"><FieldPreview label="Subscription Date" value="June 01, 2025" icon="input" /></div>}
      />

      <DocHeading id="time-picker">Time Picker</DocHeading>
      <p>
        Pair the date picker with <code>ui.TimeInput</code> for the time, stepping
        the hours and minutes in place of the docs’ native time input.
      </p>
      <Example
        id="time-example"
        demo="date-picker/time"
        source={demoSrc}
        height={460}
        align="start"
        scroll
        preview={
          <div className="grid w-full max-w-xs grid-cols-[1fr_5.625rem] gap-5">
            <FieldPreview label="Date" value="Select date" icon="dropdown" />
            <FieldPreview label="Time" value="10:30" />
          </div>
        }
      />

      <DocHeading id="natural-language-picker">Natural Language Picker</DocHeading>
      <p>
        This Go example recognizes <code>today</code>, <code>tomorrow</code>,{" "}
        <code>next week</code>, and phrases like <code>in 2 days</code> or{" "}
        <code>in 3 weeks</code>. You can also enter a date or choose one from the calendar.
      </p>
      <Example
        id="natural-language-example"
        demo="date-picker/natural-language"
        source={inputSrc}
        height={460}
        align="start"
        scroll
        preview={
          <div className="w-full max-w-xs space-y-1.5">
            <FieldPreview label="Schedule Date" value="In 2 days" icon="input" />
            <div className="px-1 text-sm text-muted-foreground">
              Your post will be published on{" "}
              <span className="font-medium">
                {scheduled.toLocaleDateString("en-US", { month: "long", day: "2-digit", year: "numeric" })}
              </span>
              .
            </div>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the trigger and popover in <a href="/docs/components/direction">DirectionProvider</a>{" "}
        and set <code>Locale: "ar"</code> for Arabic month and weekday names.
      </p>
      <Example id="rtl-example" demo="date-picker/rtl" source={demoSrc} height={440} align="start" preview={<Trigger rtl />} />
    </DocsPage>
  )
}