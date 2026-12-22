import * as React from "react"
import { AppWindowIcon, CodeIcon } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/tabs/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["line", "Line"],
  ["vertical", "Vertical"],
  ["disabled", "Disabled"],
  ["icons", "Icons"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

// Keep the full Go file so copied examples include their imports and shared state.
// A demo still being implemented must not show the source of a different demo.
function exampleSource(name: string) {
  return demoSrc.includes(`func ${name}(`) ? demoSrc : undefined
}

type PreviewItem = {
  label: string
  description?: string
  content?: string
  disabled?: boolean
  icon?: React.ReactNode
}

const overview: PreviewItem[] = [
  {
    label: "Overview",
    description: "View your key metrics and recent project activity. Track progress across all your active projects.",
    content: "You have 12 active projects and 3 pending tasks.",
  },
  {
    label: "Analytics",
    description: "Track performance and user engagement metrics. Monitor trends and identify growth opportunities.",
    content: "Page views are up 25% compared to last month.",
  },
  {
    label: "Reports",
    description: "Generate and download your detailed reports. Export data in multiple formats for analysis.",
    content: "You have 5 reports ready and available to export.",
  },
  {
    label: "Settings",
    description: "Manage your account preferences and options. Customize your experience to fit your needs.",
    content: "Configure notifications, security, and themes.",
  },
]

const overviewRtl: PreviewItem[] = [
  { label: "نظرة عامة", description: "عرض مقاييسك الرئيسية وأنشطة المشروع الأخيرة. تتبع التقدم عبر جميع مشاريعك النشطة.", content: "لديك ١٢ مشروعًا نشطًا و٣ مهام معلقة." },
  { label: "التحليلات", description: "تتبع مقاييس الأداء ومشاركة المستخدمين. راقب الاتجاهات وحدد فرص النمو.", content: "زادت مشاهدات الصفحة بنسبة ٢٥٪ مقارنة بالشهر الماضي." },
  { label: "التقارير", description: "إنشاء وتنزيل تقاريرك التفصيلية. تصدير البيانات بتنسيقات متعددة للتحليل.", content: "لديك ٥ تقارير جاهزة ومتاحة للتصدير." },
  { label: "الإعدادات", description: "إدارة تفضيلات حسابك وخياراته. تخصيص تجربتك لتناسب احتياجاتك.", content: "تكوين الإشعارات والأمان والسمات." },
]

function TabsPreview({
  items,
  line = false,
  vertical = false,
  rtl = false,
  card = false,
}: {
  items: PreviewItem[]
  line?: boolean
  vertical?: boolean
  rtl?: boolean
  card?: boolean
}) {
  const [selected, setSelected] = React.useState(0)
  const current = items[selected]
  return (
    <div dir={rtl ? "rtl" : "ltr"} className={cn("min-w-0 max-w-full", card && "w-full max-w-[400px]")}>
      <div className={cn("flex", vertical ? "flex-col items-stretch" : "w-fit max-w-full overflow-x-auto", line ? "gap-1" : "gap-0.5 rounded-lg bg-muted p-[3px]")}>
        {items.map((item, index) => (
          <button
            key={item.label}
            type="button"
            disabled={item.disabled}
            aria-pressed={selected === index}
            onClick={() => setSelected(index)}
            className={cn(
              "inline-flex h-8 shrink-0 items-center justify-center gap-1.5 whitespace-nowrap px-3 text-sm font-medium disabled:cursor-not-allowed disabled:opacity-50 [&_svg]:size-4",
              line ? "border-b-2 border-transparent text-muted-foreground" : "rounded-md text-muted-foreground",
              selected === index && (line ? "border-foreground text-foreground" : "bg-background text-foreground shadow-sm")
            )}
          >
            {item.icon}{item.label}
          </button>
        ))}
      </div>
      {card && (
        <div className="mt-2 rounded-xl border bg-card p-6 text-card-foreground shadow-sm">
          <h3 className="text-base font-semibold leading-none">{current.label}</h3>
          <p className="mt-2 text-sm text-muted-foreground">{current.description}</p>
          <p className="mt-6 text-sm text-muted-foreground">{current.content}</p>
        </div>
      )}
    </div>
  )
}

export function TabsPage() {
  return (
    <DocsPage
      title="Tabs"
      description="A set of layered sections of content, known as tab panels, that are displayed one at a time."
      toc={toc}
      prev={{ title: "Table", to: "/docs/components/table" }}
      next={{ title: "Textarea", to: "/docs/components/textarea" }}
    >
      <Example id="demo" demo="tabs/demo" source={exampleSource("Demo")} height={384} preview={<TabsPreview items={overview} card />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components/tabs"`} />
      <CodeBlock lang="go" code={`selected := ui.NewSignal(0)

tabs.WithProps(selected, []tabs.Item{
    {Label: "Account"},
    {Label: "Password"},
}, tabs.Props{})
if selected.Get() == 0 {
    // Render the account panel.
} else {
    // Render the password panel.
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>The tab list updates the selected index; render the corresponding content panel separately.</p>
      <CodeBlock lang="text" code={`Tabs
├── Tab list
│   ├── Tab
│   └── Tab
└── Selected content panel`} />

      <DocHeading id="line">Line</DocHeading>
      <p>Set <code>Line: true</code> in <code>tabs.Props</code> for a line style.</p>
      <Example id="line-example" demo="tabs/line" source={exampleSource("Line")} preview={<TabsPreview items={overview.slice(0, 3)} line />} />

      <DocHeading id="vertical">Vertical</DocHeading>
      <p>Set <code>Vertical: true</code> in <code>tabs.Props</code> for a vertical list.</p>
      <Example id="vertical-example" demo="tabs/vertical" source={exampleSource("Vertical")} preview={<TabsPreview items={[{ label: "Account" }, { label: "Password" }, { label: "Notifications" }]} vertical />} />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Set <code>Disabled: true</code> on an individual <code>tabs.Item</code>.</p>
      <Example id="disabled-example" demo="tabs/disabled" source={exampleSource("Disabled")} preview={<TabsPreview items={[{ label: "Home" }, { label: "Disabled", disabled: true }]} />} />

      <DocHeading id="icons">Icons</DocHeading>
      <p>Set <code>Icon</code> on a <code>tabs.Item</code> to display an icon alongside its label.</p>
      <Example id="icons-example" demo="tabs/icons" source={exampleSource("Icons")} preview={<TabsPreview items={[{ label: "Preview", icon: <AppWindowIcon /> }, { label: "Code", icon: <CodeIcon /> }]} />} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use a right-to-left direction provider for RTL layouts.</p>
      <Example id="rtl-example" demo="tabs/rtl" source={exampleSource("RTL")} height={384} preview={<TabsPreview items={overviewRtl} rtl card />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>See the <a href="https://base-ui.com/react/components/tabs#api-reference">Base UI Tabs API reference</a> for the upstream component.</p>
      <h3>tabs.WithProps</h3>
      <p><code>tabs.WithProps(selected, items, props)</code> draws the tab list and updates the caller-owned selected
        signal.</p>
      <ApiTable rows={[
        ["selected", "*ui.Signal[int]", "—"],
        ["items", "[]tabs.Item", "—"],
        ["Label", "string", '""'],
        ["Disabled", "bool", "false"],
        ["Icon", "*ui.SVG", "nil"],
        ["Line", "bool", "false"],
        ["Vertical", "bool", "false"],
      ]} />
      <h3>components.Tabs</h3>
      <p>The existing <code>components.Tabs(selected, labels)</code> remains available for a simple list of labels. Arrows, Home and End move the choice while the list has keyboard focus.</p>
      <ApiTable rows={[
        ["selected", "*ui.Signal[int]", "—"],
        ["labels", "[]string", "—"],
      ]} />
    </DocsPage>
  )
}