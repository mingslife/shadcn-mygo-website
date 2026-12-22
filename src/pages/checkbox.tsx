import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/checkbox/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["checked-state", "Checked State"],
  ["invalid-state", "Invalid State"],
  ["basic", "Basic"],
  ["description", "Description"],
  ["disabled", "Disabled"],
  ["group", "Group"],
  ["table", "Table"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Cb({ checked = false, disabled = false, invalid = false }: { checked?: boolean; disabled?: boolean; invalid?: boolean }) {
  return (
    <span
      className={`flex size-4 shrink-0 items-center justify-center rounded-[4px] border ${
        checked ? "border-primary bg-primary text-primary-foreground" : invalid ? "border-destructive" : "border-input"
      } ${disabled ? "opacity-50" : ""}`}
    >
      {checked && (
        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M20 6 9 17l-5-5" />
        </svg>
      )}
    </span>
  )
}

function HeroPreview({ rtl = false }: { rtl?: boolean }) {
  const t = rtl
    ? {
        terms: "قبول الشروط والأحكام",
        termsDesc: "بالنقر على هذا المربع، فإنك توافق على الشروط.",
        notify: "تفعيل الإشعارات",
        notifyDesc: "يمكنك تفعيل أو إلغاء تفعيل الإشعارات في أي وقت.",
      }
    : {
        terms: "Accept terms and conditions",
        termsDesc: "By clicking this checkbox, you agree to the terms.",
        notify: "Enable notifications",
        notifyDesc: "You can enable or disable notifications at any time.",
      }
  return (
    <div dir={rtl ? "rtl" : undefined} className="flex w-full max-w-sm flex-col gap-5 text-sm">
      <label className="flex items-center gap-2 font-medium">
        <Cb /> {t.terms}
      </label>
      <div className="flex items-start gap-2">
        <span className="mt-px"><Cb checked /></span>
        <div className="flex flex-col gap-0.5">
          <span className="font-medium leading-snug">{t.terms}</span>
          <span className="text-muted-foreground">{t.termsDesc}</span>
        </div>
      </div>
      <label className="flex items-center gap-2 font-medium opacity-50">
        <Cb disabled /> {t.notify}
      </label>
      <div className="flex items-start gap-2 rounded-lg border p-2.5">
        <span className="mt-px"><Cb /></span>
        <div className="flex flex-col gap-0.5">
          <span className="font-medium leading-snug">{t.notify}</span>
          <span className="text-muted-foreground">{t.notifyDesc}</span>
        </div>
      </div>
    </div>
  )
}

const people = [
  ["Sarah Chen", "sarah.chen@example.com", "Admin"],
  ["Marcus Rodriguez", "marcus.rodriguez@example.com", "User"],
  ["Priya Patel", "priya.patel@example.com", "User"],
  ["David Kim", "david.kim@example.com", "Editor"],
]

export function CheckboxPage() {
  return (
    <DocsPage
      title="Checkbox"
      description="A control that allows the user to toggle between checked and not checked."
      toc={toc}
      prev={{ title: "Chart", to: "/docs/components/chart" }}
      next={{ title: "Code Block", to: "/docs/components/code-block" }}
    >
      <Example
        id="demo"
        demo="checkbox/demo"
        source={demoSrc}
        height={320}
        preview={<HeroPreview />}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock
        lang="go"
        code={`import "github.com/mingslife/shadcn-mygo/components"`}
      />
      <CodeBlock
        lang="go"
        code={`accept := ui.NewSignal(false)
components.Checkbox(accept, components.CheckboxProps{})`}
      />

      <DocHeading id="checked-state">Checked State</DocHeading>
      <p>
        The checkbox binds to your <code>*ui.Signal[bool]</code>: the pointer is the controlled
        checkbox — read the signal to render the state, set it to change it.
      </p>
      <CodeBlock
        lang="go"
        code={`accept := ui.NewSignal(false)
components.Checkbox(accept, components.CheckboxProps{})
// Write to control the state from elsewhere.
accept.Set(true)`}
      />

      <DocHeading id="invalid-state">Invalid State</DocHeading>
      <p>
        Set <code>Invalid</code> to ring the box in the destructive color and red the
        label, as <code>aria-invalid</code> with <code>data-invalid</code> on the field.
      </p>
      <Example
        id="invalid-example"
        demo="checkbox/invalid"
        source={demoSrc}
        height={150}
        preview={
          <label className="flex w-56 items-center gap-2 text-sm font-medium text-destructive">
            <Cb invalid /> Accept terms and conditions
          </label>
        }
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>
        Pair the checkbox with a label using <code>components.CheckboxWithLabel</code>;
        clicking the label toggles the box, as <code>Field</code> and <code>FieldLabel</code>.
      </p>
      <Example
        id="basic-example"
        demo="checkbox/basic"
        source={demoSrc}
        height={150}
        preview={
          <label className="flex w-56 items-center gap-2 text-sm font-medium">
            <Cb /> Accept terms and conditions
          </label>
        }
      />

      <DocHeading id="description">Description</DocHeading>
      <p>
        Use <code>components.CheckboxWith</code> with a <code>Description</code> for
        helper text under the label.
      </p>
      <Example
        id="description-example"
        demo="checkbox/description"
        source={demoSrc}
        height={190}
        preview={
          <div className="flex w-72 items-start gap-2 text-sm">
            <span className="mt-px"><Cb checked /></span>
            <div className="flex flex-col gap-0.5">
              <span className="font-medium leading-snug">Accept terms and conditions</span>
              <span className="text-muted-foreground">
                By clicking this checkbox, you agree to the terms and conditions.
              </span>
            </div>
          </div>
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>
        Set <code>Disabled</code> to fade the field and prevent interaction.
      </p>
      <Example
        id="disabled-example"
        demo="checkbox/disabled"
        source={demoSrc}
        height={150}
        preview={
          <label className="flex w-56 items-center gap-2 text-sm font-medium opacity-50">
            <Cb disabled /> Enable notifications
          </label>
        }
      />

      <DocHeading id="group">Group</DocHeading>
      <p>Use multiple fields to create a checkbox list.</p>
      <Example
        id="group-example"
        demo="checkbox/group"
        source={demoSrc}
        height={280}
        preview={
          <div className="flex w-80 flex-col gap-4 text-sm">
            <span className="font-medium">Show these items on the desktop:</span>
            <span className="text-muted-foreground">
              Select the items you want to show on the desktop.
            </span>
            <div className="flex flex-col gap-3">
              <label className="flex items-center gap-2"><Cb checked /> Hard disks</label>
              <label className="flex items-center gap-2"><Cb checked /> External disks</label>
              <label className="flex items-center gap-2"><Cb /> CDs, DVDs, and iPods</label>
              <label className="flex items-center gap-2"><Cb /> Connected servers</label>
            </div>
          </div>
        }
      />

      <DocHeading id="table">Table</DocHeading>
      <Example
        id="table-example"
        demo="checkbox/table"
        source={demoSrc}
        height={320}
        preview={
          <div className="absolute inset-0 overflow-auto bg-background p-8">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b">
                <th className="w-12 px-2 py-2.5"><Cb /></th>
                <th className="px-2 text-left font-medium">Name</th>
                <th className="px-2 text-left font-medium">Email</th>
                <th className="px-2 text-left font-medium">Role</th>
              </tr>
            </thead>
            <tbody>
              {people.map(([name, email, role], i) => (
                <tr key={name} className={`border-b ${i === 0 ? "bg-muted" : "hover:bg-muted/50"}`}>
                  <td className="px-2 py-2"><Cb checked={i === 0} /></td>
                  <td className="px-2 font-medium">{name}</td>
                  <td className="px-2">{email}</td>
                  <td className="px-2">{role}</td>
                </tr>
              ))}
            </tbody>
          </table>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the fields in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code>; the boxes lead from the right.
      </p>
      <Example
        id="rtl-example"
        demo="checkbox/rtl"
        source={demoSrc}
        height={320}
        preview={<HeroPreview rtl />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Checkbox</h3>
      <p>
        The 16×16 box bound to your <code>*ui.Signal[bool]</code>; a click flips it.
      </p>
      <ApiTable
        rows={[
          ["checked", "*ui.Signal[bool]", "—"],
          ["Disabled", "bool", "false"],
          ["Invalid", "bool", "false"],
          ["Title", "string", '""'],
        ]}
      />
      <h3>CheckboxWithLabel / CheckboxWith</h3>
      <p>
        The box beside a clickable label; <code>CheckboxWith</code> adds a description,
        normal-weight labels and the clickable card frame.
      </p>
      <ApiTable
        rows={[
          ["Label", "string", '""'],
          ["Description", "string", '""'],
          ["Normal", "bool", "false"],
          ["Card", "bool", "false"],
        ]}
      />
    </DocsPage>
  )
}
