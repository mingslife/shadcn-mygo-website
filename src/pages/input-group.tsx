import { useState } from "react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/inputgroup/demos.go?raw"

function exampleSource(name: string) {
  const start = demoSrc.indexOf(`func ${name}(`)
  const end = demoSrc.indexOf("\nfunc ", start + 1)
  return start < 0 ? demoSrc : `// Excerpt from catalog/inputgroup/demos.go\n${demoSrc.slice(start, end < 0 ? undefined : end).trim()}`
}

function RTLPreview() {
  const [language, setLanguage] = useState<"en" | "ar" | "he">("ar")
  const labels = {
    en: ["Search...", "12 results", "Searching...", "Saving changes...", "Saving...", "Textarea", "Write a comment...", "0/280", "Post", "Footer positioned below the textarea."],
    ar: ["بحث...", "١٢ نتيجة", "جاري البحث...", "جاري حفظ التغييرات...", "جاري الحفظ...", "منطقة النص", "اكتب تعليقًا...", "٠/٢٨٠", "نشر", "تذييل موضع أسفل منطقة النص."],
    he: ["חפש...", "12 תוצאות", "מחפש...", "שומר שינויים...", "שומר...", "אזור טקסט", "כתוב תגובה...", "0/280", "פרסם", "כותרת תחתונה ממוקמת מתחת לאזור הטקסט."],
  }[language]
  return (
    <div className="absolute inset-0 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(event) => setLanguage(event.target.value as "en" | "ar" | "he")} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm">
          <option value="en">English</option><option value="ar">Arabic (العربية)</option><option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div dir={language === "en" ? "ltr" : "rtl"} className="flex flex-1 items-center justify-center px-5">
        <div className="flex w-full max-w-sm flex-col gap-6">
          <div className={`${groupCls} max-w-xs`}><span className="ps-2.5"><SearchGlyph /></span><input placeholder={labels[0]} className={`${fieldCls} px-1.5`} /><span className="pe-2.5 text-muted-foreground">{labels[1]}</span></div>
          <div className={groupCls}><input placeholder={labels[2]} className={fieldCls} /><span className="pe-2.5 text-muted-foreground">◌</span></div>
          <div className={groupCls}><input placeholder={labels[3]} className={fieldCls} /><span className="pe-2.5 text-muted-foreground">{labels[4]} ◌</span></div>
          <FieldShell label={labels[5]} description={labels[9]}>
            <div className="w-full rounded-lg border border-input text-sm">
              <textarea placeholder={labels[6]} className="min-h-16 w-full resize-none bg-transparent px-2.5 py-2 outline-none placeholder:text-muted-foreground" />
              <div className="flex items-center px-3 py-2"><span className="text-muted-foreground">{labels[7]}</span><button className="ms-auto h-7 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">{labels[8]}</button></div>
            </div>
          </FieldShell>
        </div>
      </div>
    </div>
  )
}

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["align", "Align"],
  ["icon", "Icon"],
  ["text", "Text"],
  ["button", "Button"],
  ["kbd", "Kbd"],
  ["dropdown", "Dropdown"],
  ["spinner", "Spinner"],
  ["textarea", "Textarea"],
  ["custom-input", "Custom Input"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

const groupCls = "flex h-8 w-full items-center rounded-lg border border-input text-sm"
const fieldCls = "min-w-0 grow bg-transparent px-2.5 outline-none placeholder:text-muted-foreground"

function SearchGlyph() {
  return (
    <svg className="size-4 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.3-4.3" />
    </svg>
  )
}

function FieldShell({ label, description, children }: { label: string; description: string; children: React.ReactNode }) {
  return (
    <div className="flex w-full max-w-sm flex-col gap-1.5">
      <span className="text-sm font-medium">{label}</span>
      {children}
      <span className="text-[13px] text-muted-foreground">{description}</span>
    </div>
  )
}

export function InputGroupPage() {
  return (
    <DocsPage
      title="Input Group"
      description="Add addons, buttons, and helper content to inputs."
      toc={toc}
      prev={{ title: "Input", to: "/docs/components/input" }}
      next={{ title: "Input OTP", to: "/docs/components/input-otp" }}
    >
      <Example
        id="demo"
        demo="input-group/demo"
        source={exampleSource("Demo")}
        height={416}
        preview={
          <div className={`${groupCls} max-w-xs`}>
            <span className="ps-2.5"><SearchGlyph /></span>
            <input placeholder="Search..." className={`${fieldCls} px-1.5`} />
            <span className="pe-2.5 text-muted-foreground">12 results</span>
          </div>
        }
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`query := ui.NewSignal("")
components.InputGroup(query, components.InputGroupProps{
    Placeholder: "Search...",
    Start:       func() { components.InputGroupIcon(searchIcon) },
})`}
      />
      <p>To bind a <code>Field</code> label and description, return the actual control, not the group shell:</p>
      <CodeBlock lang="go" code={`components.Field(components.FieldProps{Label: "Search"}, func() ui.Element {
    var control ui.Element
    components.InputGroup(query, components.InputGroupProps{
        Control: &control, Placeholder: "Search...",
    })
    return control
})`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>InputGroup</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.InputGroup
├── field (single-line, or Textarea: true)
├── Start / End         (inline addons)
├── BlockStart / BlockEnd (header / footer addons)
├── components.InputGroupText / InputGroupIcon
└── components.Button (inside an addon)`}
      />

      <DocHeading id="align">Align</DocHeading>
      <p>
        Use the <code>Start</code>, <code>End</code>, <code>BlockStart</code> and <code>BlockEnd</code> props to position
        addons relative to the field, as the web component's <code>align</code>. MyGo builds these in visual
        order, so an interactive <code>Start</code> addon is reached before the field by Tab. Unlike the
        web component, clicking non-interactive addon content does not focus the field.
      </p>

      <h3>inline-start</h3>
      <p>
        <code>Start</code> positions the addon at the start of the input.
      </p>
      <Example
        id="inline-start-example"
        demo="input-group/inline-start"
        source={exampleSource("InlineStart")}
        height={192}
        preview={
          <FieldShell label="Input" description="Icon positioned at the start.">
            <div className={groupCls}>
              <span className="ps-2.5"><SearchGlyph /></span>
              <input placeholder="Search..." className={`${fieldCls} px-1.5`} />
            </div>
          </FieldShell>
        }
      />

      <h3>inline-end</h3>
      <p>
        <code>End</code> positions the addon at the end of the input.
      </p>
      <Example
        id="inline-end-example"
        demo="input-group/inline-end"
        source={exampleSource("InlineEnd")}
        height={192}
        preview={
          <FieldShell label="Input" description="Icon positioned at the end.">
            <div className={groupCls}>
              <input type="password" placeholder="Enter password" className={fieldCls} />
              <span className="pe-2.5 text-muted-foreground">◌</span>
            </div>
          </FieldShell>
        }
      />

      <h3>block-start</h3>
      <p>
        <code>BlockStart</code> positions a header above the field.
      </p>
      <Example
        id="block-start-example"
        demo="input-group/block-start"
        source={exampleSource("BlockStart")}
        height={384}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-4">
            <FieldShell label="Input" description="Header positioned above the input.">
              <div className="w-full rounded-lg border border-input text-sm">
                <div className="px-3 py-2 text-muted-foreground">Full Name</div>
                <input placeholder="Enter your name" className="h-8 w-full bg-transparent px-2.5 outline-none placeholder:text-muted-foreground" />
              </div>
            </FieldShell>
            <FieldShell label="Textarea" description="Header positioned above the textarea.">
              <div className="w-full rounded-lg border border-input text-sm">
                <div className="flex items-center gap-2 px-3 py-2 font-mono text-muted-foreground">▧ script.js <span className="ms-auto">⧉</span></div>
                <textarea placeholder="console.log('Hello, world!');" className="min-h-16 w-full resize-none bg-transparent px-2.5 py-2 font-mono outline-none placeholder:text-muted-foreground" />
              </div>
            </FieldShell>
          </div>
        }
      />

      <h3>block-end</h3>
      <p>
        <code>BlockEnd</code> positions a footer below the field.
      </p>
      <Example
        id="block-end-example"
        demo="input-group/block-end"
        source={exampleSource("BlockEnd")}
        height={420}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-4">
            <FieldShell label="Input" description="Footer positioned below the input.">
              <div className="w-full rounded-lg border border-input text-sm">
                <input placeholder="Enter amount" className="h-8 w-full bg-transparent px-2.5 outline-none placeholder:text-muted-foreground" />
                <div className="px-3 py-2 text-muted-foreground">USD</div>
              </div>
            </FieldShell>
            <FieldShell label="Textarea" description="Footer positioned below the textarea.">
              <div className="w-full rounded-lg border border-input text-sm">
                <textarea placeholder="Write a comment..." className="min-h-16 w-full resize-none bg-transparent px-2.5 py-2 outline-none placeholder:text-muted-foreground" />
                <div className="flex items-center px-3 py-2">
                  <span className="text-muted-foreground">0/280</span>
                  <button className="ms-auto h-7 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">Post</button>
                </div>
              </div>
            </FieldShell>
          </div>
        }
      />

      <DocHeading id="icon">Icon</DocHeading>
      <p>
        Use <code>InputGroupIcon</code> inside <code>Start</code> or <code>End</code> to add icons.
      </p>
      <Example
        id="icon-example"
        demo="input-group/icon"
        source={exampleSource("Icon")}
        height={320}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-6">
            <div className={groupCls}><span className="ps-2.5"><SearchGlyph /></span><input placeholder="Search..." className={`${fieldCls} px-1.5`} /></div>
            <div className={groupCls}><span className="ps-2.5 text-muted-foreground">✉</span><input placeholder="Enter your email" className={`${fieldCls} px-1.5`} /></div>
            <div className={groupCls}><span className="ps-2.5 text-muted-foreground">▭</span><input placeholder="Card number" className={`${fieldCls} px-1.5`} /><span className="pe-2.5 text-muted-foreground">✓</span></div>
            <div className={groupCls}><input placeholder="Card number" className={fieldCls} /><span className="pe-2.5 text-muted-foreground">☆ ⓘ</span></div>
          </div>
        }
      />

      <DocHeading id="text">Text</DocHeading>
      <p>
        Use <code>InputGroupText</code> to add text alongside the field.
      </p>
      <Example
        id="text-example"
        demo="input-group/text"
        source={exampleSource("Text")}
        height={320}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-6">
            <div className={groupCls}><span className="ps-2.5 text-muted-foreground">$</span><input placeholder="0.00" className={`${fieldCls} px-1.5`} /><span className="pe-2.5 text-muted-foreground">USD</span></div>
            <div className={groupCls}><span className="ps-2.5 text-muted-foreground">https://</span><input placeholder="example.com" className={`${fieldCls} px-1.5`} /><span className="pe-2.5 text-muted-foreground">.com</span></div>
            <div className={groupCls}><input placeholder="Enter your username" className={fieldCls} /><span className="pe-2.5 text-muted-foreground">@company.com</span></div>
            <div className="w-full rounded-lg border border-input text-sm">
              <textarea placeholder="Enter your message" className="min-h-16 w-full resize-none bg-transparent px-2.5 py-2 outline-none placeholder:text-muted-foreground" />
              <div className="px-3 py-2 text-xs text-muted-foreground">120 characters left</div>
            </div>
          </div>
        }
      />

      <DocHeading id="button">Button</DocHeading>
      <p>
        Place a <code>Button</code> inside an addon for copy, favorite or search actions.
      </p>
      <Example
        id="button-example"
        demo="input-group/button"
        source={exampleSource("Button")}
        height={288}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-6">
            <div className={groupCls}><input readOnly placeholder="https://x.com/shadcn" className={fieldCls} /><span className="pe-2 text-muted-foreground">⧉</span></div>
            <div className="flex h-8 w-full items-center rounded-full border border-input text-sm"><span className="ps-2.5 text-muted-foreground">ⓘ</span><span className="ps-1.5 font-medium text-muted-foreground">https://</span><input className={`${fieldCls} px-1.5`} /><span className="pe-2.5 text-muted-foreground">☆</span></div>
            <div className={groupCls}><input placeholder="Type to search..." className={fieldCls} /><button className="me-1 h-6 rounded-[7px] bg-secondary px-1.5 text-sm font-medium text-secondary-foreground">Search</button></div>
          </div>
        }
      />

      <DocHeading id="kbd">Kbd</DocHeading>
      <p>
        Use <code>Kbd</code> inside an addon to show keyboard shortcuts.
      </p>
      <Example
        id="kbd-example"
        demo="input-group/kbd"
        source={exampleSource("Kbd")}
        height={160}
        preview={
          <div className={`${groupCls} max-w-sm`}>
            <span className="ps-2.5"><SearchGlyph /></span>
            <input placeholder="Search..." className={`${fieldCls} px-1.5`} />
            <kbd className="me-2 rounded bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">⌘K</kbd>
          </div>
        }
      />

      <DocHeading id="dropdown">Dropdown</DocHeading>
      <p>
        Use <code>DropdownMenu</code> with a button addon for overflow menus.
      </p>
      <Example
        id="dropdown-example"
        demo="input-group/dropdown"
        source={exampleSource("Dropdown")}
        height={224}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-4">
            <div className={groupCls}><input placeholder="Enter file name" className={fieldCls} /><span className="pe-2.5 text-muted-foreground">⋯</span></div>
            <div className={groupCls}><input placeholder="Enter search query" className={fieldCls} /><span className="pe-2.5 text-xs text-muted-foreground">Search In... ▾</span></div>
          </div>
        }
      />

      <DocHeading id="spinner">Spinner</DocHeading>
      <p>
        Use <code>Spinner</code> inside an addon to show loading states.
      </p>
      <Example
        id="spinner-example"
        demo="input-group/spinner"
        source={exampleSource("Spinner")}
        height={320}
        scroll
        preview={
          <div className="flex w-full max-w-sm flex-col gap-4">
            <div className={groupCls}><input placeholder="Searching..." className={fieldCls} /><span className="pe-2.5 text-muted-foreground">◌</span></div>
            <div className={groupCls}><span className="ps-2.5 text-muted-foreground">◌</span><input placeholder="Processing..." className={`${fieldCls} px-1.5`} /></div>
            <div className={groupCls}><input placeholder="Saving changes..." className={fieldCls} /><span className="pe-2.5 text-muted-foreground">Saving... ◌</span></div>
            <div className={groupCls}><span className="ps-2.5 text-muted-foreground">◌</span><input placeholder="Refreshing data..." className={`${fieldCls} px-1.5`} /><span className="pe-2.5 text-muted-foreground">Please wait...</span></div>
          </div>
        }
      />

      <DocHeading id="textarea">Textarea</DocHeading>
      <p>
        Set <code>Textarea</code> to swap the field for a growing multi-line one; pair it with{" "}
        <code>BlockStart</code> and <code>BlockEnd</code> for headers and footers.
      </p>
      <Example
        id="textarea-example"
        demo="input-group/textarea"
        source={exampleSource("Textarea")}
        height={384}
        scroll
        preview={
          <div className="w-full max-w-md rounded-lg border border-input text-sm">
            <div className="flex items-center gap-2 border-b border-input px-3 py-2 font-mono font-medium text-muted-foreground">
              ▣ script.js <span className="ms-auto">↻ ⧉</span>
            </div>
            <textarea placeholder="console.log('Hello, world!');" className="min-h-[200px] w-full resize-none bg-transparent px-2.5 py-2 font-mono outline-none placeholder:text-muted-foreground" />
            <div className="flex items-center border-t border-input px-3 py-2">
              <span className="text-muted-foreground">Line 1, Column 1</span>
              <button className="ms-auto h-7 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">Run ⏎</button>
            </div>
          </div>
        }
      />

      <DocHeading id="custom-input">Custom Input</DocHeading>
      <p>
        Use <code>inputgroup.Custom</code> to supply a control. Return the focusable element from the callback;
        give it a transparent background, no border and no own focus ring. The group uses that element's
        focus state. Set <code>Textarea</code> for a multiline layout. Unlike the web API, no data slot is needed.
      </p>
      <Example
        id="custom-example"
        demo="input-group/custom"
        source={exampleSource("Custom")}
        height={224}
        preview={
          <div className="w-full max-w-sm rounded-lg border border-input text-sm">
            <textarea placeholder="Autoresize textarea..." className="min-h-16 w-full resize-y bg-transparent px-2.5 py-2 outline-none placeholder:text-muted-foreground" />
            <div className="flex px-3 py-2">
              <button className="ms-auto h-7 rounded-lg bg-primary px-3 text-sm font-medium text-primary-foreground">Submit</button>
            </div>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the groups in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support.
      </p>
      <Example
        id="rtl-example"
        demo="input-group/rtl"
        source={exampleSource("RTL")}
        height={480}
        scroll
        preview={<RTLPreview />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>InputGroup</h3>
      <p>
        <code>InputGroup(value *ui.Signal[string], p InputGroupProps) ui.Element</code> draws the bordered group around the
        field; the focus ring wraps the whole group.
      </p>
      <ApiTable
        rows={[
          ["value", "*ui.Signal[string]", "—"],
          ["Width", "float32", "0 (fills)"],
          ["Placeholder", "string", `""`],
          ["Start, End", "func()", "nil"],
          ["BlockStart, BlockEnd", "func()", "nil"],
          ["BlockStartBorder, BlockEndBorder", "bool", "false"],
          ["Textarea", "bool", "false"],
          ["MinHeight", "float32", "64"],
          ["Mono", "bool", "false"],
          ["Password", "bool", "false"],
          ["Radius", "float32", "theme"],
          ["Disabled", "bool (field and addons)", "false"],
          ["Invalid", "bool (including accessibility state)", "false"],
          ["Control", "*ui.Element (current-frame field)", "nil"],
        ]}
      />
      <h3>Custom control and time input</h3>
      <p>These are available from <code>github.com/mingslife/shadcn-mygo/components/inputgroup</code>.</p>
      <ApiTable
        rows={[
          ["Custom(p, control)", "Props, func() ui.Element", "—"],
          ["InputGroupTime(tm, p)", "*ui.Signal[time.Time], Props", "—"],
        ]}
      />
      <p>
        <code>Custom</code> uses the layout, disabled and invalid props; configure the supplied control itself
        for placeholder and other field-specific behavior. <code>InputGroupTime</code> edits hours and minutes,
        retaining the original seconds.
      </p>
      <h3>InputGroupText / InputGroupIcon</h3>
      <p>Muted addon content: 14px text or a 16px glyph.</p>
      <ApiTable
        rows={[
          ["InputGroupText(text)", "string", "—"],
          ["InputGroupIcon(svg)", "*ui.SVG", "—"],
        ]}
      />
    </DocsPage>
  )
}