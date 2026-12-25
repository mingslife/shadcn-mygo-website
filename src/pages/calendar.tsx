import { CodeBlock } from "@/components/code-block"
import { Example } from "@/components/example"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import demoSrc from "@catalog/calendar/demos.go?raw"
import basicSrc from "@catalog/calendar/basic.go?raw"
import rangeSrc from "@catalog/calendar/range.go?raw"
import captionSrc from "@catalog/calendar/caption.go?raw"
import presetsSrc from "@catalog/calendar/presets.go?raw"
import timeSrc from "@catalog/calendar/time.go?raw"
import bookedSrc from "@catalog/calendar/booked.go?raw"
import customSrc from "@catalog/calendar/custom.go?raw"
import weekNumbersSrc from "@catalog/calendar/weeknumbers.go?raw"
import rtlSrc from "@catalog/calendar/rtl.go?raw"
import hijriSrc from "@catalog/calendar/hijri.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["about", "About"],
  ["date-picker", "Date Picker"],
  ["persian-hijri-jalali-calendar", "Persian / Hijri / Jalali Calendar"],
  ["selected-date-with-timezone", "Selected Date (With TimeZone)"],
  ["basic", "Basic"],
  ["range-calendar", "Range Calendar"],
  ["month-and-year-selector", "Month and Year Selector"],
  ["presets", "Presets"],
  ["date-and-time-picker", "Date and Time Picker"],
  ["booked-dates", "Booked dates"],
  ["custom-cell-size", "Custom Cell Size"],
  ["week-numbers", "Week Numbers"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
  ["changelog", "Changelog"],
]

export function CalendarPage() {
  return (
    <DocsPage
      title="Calendar"
      description="A date field component that allows users to enter and edit dates."
      toc={toc}
      prev={{ title: "Button Group", to: "/docs/components/button-group" }}
      next={{ title: "Card", to: "/docs/components/card" }}
    >
      <Example id="demo" demo="calendar/demo" source={demoSrc} height={440} scroll />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import (
    "time"

    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func view() {
    date := ui.NewSignal(time.Now())
    now := date.Peek()
    month := ui.NewSignal(time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local))
    components.Calendar(date, components.CalendarProps{
        Title: "Date", Bordered: true, Month: month,
    })
}`}
      />

      <DocHeading id="about">About</DocHeading>
      <p>
        The <code>Calendar</code> component draws the shadcn month grid from MyGo primitives:
        ghost day buttons on a square cell, range bands behind them, week numbers and dropdown
        captions — the same layout React DayPicker produces on the web.
      </p>

      <DocHeading id="date-picker">Date Picker</DocHeading>
      <p>
        You can use the <code>Calendar</code> component to build a date picker. See the{" "}
        <a href="/docs/components/date-picker">Date Picker</a> page for more information.
      </p>

      <DocHeading id="persian-hijri-jalali-calendar">Persian / Hijri / Jalali Calendar</DocHeading>
      <p>
        To use the Persian calendar, set <code>Locale: "fa"</code>: months become Jalali months,
        numerals become Persian digits and weeks start on Saturday, right to left.
      </p>
      <CodeBlock
        lang="diff"
        code={`- components.Calendar(date, components.CalendarProps{})
+ components.Calendar(date, components.CalendarProps{Locale: "fa"})`}
      />
      <Example
        id="hijri"
        demo="calendar/hijri"
        source={hijriSrc}
        height={400}
      />

      <DocHeading id="selected-date-with-timezone">Selected Date (With TimeZone)</DocHeading>
      <p>
        The Calendar component works on <code>time.Time</code> values, so dates are displayed and
        selected in the location the time carries.
      </p>
      <CodeBlock
        lang="go"
        code={`func CalendarWithTimezone(date *ui.Signal[time.Time]) {
    loc, err := time.LoadLocation("Asia/Shanghai")
    if err == nil {
        date.Set(date.Peek().In(loc))
    }
    components.Calendar(date, components.CalendarProps{Title: "Date"})
}`}
      />
      <p>
        <strong>Note:</strong> If you notice a selected date offset (for example, selecting the
        20th highlights the 19th), make sure the time carries the user&apos;s local location.
      </p>

      <DocHeading id="basic">Basic</DocHeading>
      <Example id="basic" demo="calendar/basic" source={basicSrc} height={400} />

      <DocHeading id="range-calendar">Range Calendar</DocHeading>
      <Example id="range" demo="calendar/range" source={rangeSrc} height={400} />

      <DocHeading id="month-and-year-selector">Month and Year Selector</DocHeading>
      <p>
        Set <code>Caption: components.CalendarDropdown</code> to replace the month label with
        month and year dropdowns; pass a <code>Dropdowns</code> state to hold their open signals.
      </p>
      <Example id="caption" demo="calendar/caption" source={captionSrc} height={400} scroll />

      <DocHeading id="presets">Presets</DocHeading>
      <Example id="presets" demo="calendar/presets" source={presetsSrc} height={560} />

      <DocHeading id="date-and-time-picker">Date and Time Picker</DocHeading>
      <Example id="time" demo="calendar/time" source={timeSrc} height={520} />

      <DocHeading id="booked-dates">Booked dates</DocHeading>
      <Example id="booked" demo="calendar/booked" source={bookedSrc} height={400} />

      <DocHeading id="custom-cell-size">Custom Cell Size</DocHeading>
      <Example id="custom" demo="calendar/custom" source={customSrc} height={560} scroll />
      <p>
        You can customize the size of calendar cells with <code>CellSize</code>, and add a second
        line under each day with <code>DaySub</code>:
      </p>
      <CodeBlock
        lang="go"
        code={`components.Calendar(date, components.CalendarProps{
    Bordered: true, CellSize: 48, // --cell-size: --spacing(12)
    DaySub: func(d time.Time) string {
        if d.Weekday() == time.Sunday || d.Weekday() == time.Saturday {
            return "$120"
        }
        return "$100"
    },
})`}
      />

      <DocHeading id="week-numbers">Week Numbers</DocHeading>
      <p>
        Use <code>ShowWeekNumber</code> to show week numbers.
      </p>
      <Example
        id="week-numbers"
        demo="calendar/week-numbers"
        source={weekNumbersSrc}
        height={384}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        To enable RTL support in shadcn-mygo, wrap the calendar in a{" "}
        <code>direction.Provider</code> going right to left.
      </p>
      <p>
        See also the <a href="#persian-hijri-jalali-calendar">Hijri Guide</a> for enabling the
        Persian / Hijri / Jalali calendar.
      </p>
      <Example id="rtl" demo="calendar/rtl" source={rtlSrc} height={384} scroll />
      <p>
        When using RTL, pass the Arabic locale so month and weekday names read right to left:
      </p>
      <CodeBlock
        lang="go"
        code={`direction.Provider(direction.RightToLeft, func() {
    components.Calendar(date, components.CalendarProps{
        Bordered: true, Locale: "ar", Month: month,
        Caption: components.CalendarDropdown, Dropdowns: drop,
    })
})`}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Calendar</h3>
      <p>
        The month grid choosing the <code>date</code> signal in <code>Single</code> mode, or the span behind{" "}
        <code>RangeStart</code>/<code>RangeEnd</code> signals in <code>Range</code> mode. State lives
        in the caller&apos;s <code>ui.Signal</code> values; <code>Month</code> holds the displayed month so the
        arrows and dropdowns can navigate.
      </p>
      <ApiTable
        rows={[
          ["Mode", "Single | Range", "Single"],
          ["Month", "*ui.Signal[time.Time]", "nil (selected day's month, or today)"],
          ["RangeStart / RangeEnd", "*ui.Signal[time.Time]", "nil"],
          ["NumberOfMonths", "int", "1"],
          ["Caption", "Label | Dropdown", "Label"],
          ["Dropdowns", "*DropdownState", "nil"],
          ["ShowWeekNumber", "bool", "false"],
          ["FixedWeeks", "bool", "false"],
          ["CellSize", "float32", "28"],
          ["Padding", "float32", "8"],
          ["Flush", "bool", "false"],
          ["Bordered", "bool", "false"],
          ["Locale", `"en" | "ar" | "fa"`, `"en"`],
          ["Disabled / Strike", "func(time.Time) bool", "nil"],
          ["DaySub", "func(time.Time) string", "nil"],
          ["LongMonths", "bool", "false"],
          ["OnSelect / OnRange / OnMonth", "callbacks", "nil"],
        ]}
      />

      <DocHeading id="changelog">Changelog</DocHeading>
      <h3>RTL Support</h3>
      <p>
        The calendar now lays out right to left inside a <code>direction.Provider</code>: the
        chevrons mirror, range bands round on the reading side, and the Arabic and Persian
        locales bring their own month and weekday names.
      </p>
    </DocsPage>
  )
}