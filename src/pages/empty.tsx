import { useState, type ReactNode } from "react"
import { ArrowUpLeft, ArrowUpRight, Bell, Cloud, FolderCode, Plus, RefreshCcw, Search } from "lucide-react"
import { Link } from "react-router-dom"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocHeading, DocsPage, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import demoSrc from "@catalog/empty/demos.go?raw"
import variantsSrc from "@catalog/empty/variants.go?raw"
import shadcn from "@catalog/avatar/avatars/shadcn.jpg"
import maxleiter from "@catalog/avatar/avatars/maxleiter.png"
import evilrabbit from "@catalog/avatar/avatars/evilrabbit.png"

const api = [
  ["Empty", "EmptyRoot(content)", "Wraps the empty state. Use the returned element to set its layout, border, or background.", [["content", "func()", "required"]]],
  ["EmptyHeader", "EmptyHeader(content)", "Groups the media, title, and description.", [["content", "func()", "required"]]],
  ["EmptyMedia", "EmptyMedia(variant, content)", "Use EmptyMediaDefault for an image or avatar, or EmptyMediaIcon for an icon on a muted tile.", [["variant", "EmptyMediaVariant", "required"], ["content", "func()", "required"]]],
  ["EmptyTitle", "EmptyTitle(text)", "Displays the title of the empty state.", [["text", "string", "required"]]],
  ["EmptyDescription", "EmptyDescription(text)", "Displays supporting text in a muted color.", [["text", "string", "required"]]],
  ["EmptyContent", "EmptyContent(content)", "Groups actions, inputs, and links below the header.", [["content", "func()", "required"]]],
] as const

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["outline", "Outline"],
  ["background", "Background"],
  ["avatar", "Avatar"],
  ["avatar-group", "Avatar Group"],
  ["input-group", "InputGroup"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function EmptyPage() {
  return (
    <DocsPage
      title="Empty"
      description="Use the Empty component to display an empty state."
      toc={toc}
      prev={{ title: "Dropdown Menu", to: "/docs/components/dropdown-menu" }}
      next={{ title: "Field", to: "/docs/components/field" }}
    >
      <Example id="demo" demo="empty/demo" source={demoSrc} height={384} preview={<div className="absolute inset-0 flex"><ProjectPreview language="en" /></div>} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func NoData(icon *ui.SVG) {
    components.EmptyRoot(func() {
        components.EmptyHeader(func() {
            components.EmptyMedia(components.EmptyMediaIcon, func() {
                ui.Icon(icon)
            })
            components.EmptyTitle("No data")
            components.EmptyDescription("No data found")
        })
        components.EmptyContent(func() {
            components.Button("Add data", components.ButtonProps{})
        })
    })
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use the following composition to build an empty state:</p>
      <CodeBlock lang="text" code={`EmptyRoot
├── EmptyHeader
│   ├── EmptyMedia
│   ├── EmptyTitle
│   └── EmptyDescription
└── EmptyContent`} />

      <DocHeading id="outline">Outline</DocHeading>
      <p>Add a dashed border to <code>EmptyRoot</code> to create an outline empty state.</p>
      <EmptyExample name="outline">
        <div className="absolute inset-0 p-6 md:p-10">
          <EmptyPreview className="h-full rounded-xl border border-dashed" media={<MediaIcon><Cloud /></MediaIcon>} title="Cloud Storage Empty" description="Upload files to your cloud storage to access them anywhere.">
            <Button size="sm" variant="outline">Upload Files</Button>
          </EmptyPreview>
        </div>
      </EmptyExample>

      <DocHeading id="background">Background</DocHeading>
      <p>Set a background on <code>EmptyRoot</code> to distinguish it from the surrounding surface.</p>
      <EmptyExample name="background">
        <EmptyPreview className="absolute inset-0 bg-muted/30" media={<MediaIcon><Bell /></MediaIcon>} title="No Notifications" description={<span className="block max-w-xs">You&apos;re all caught up. New notifications will appear here.</span>}>
          <Button variant="outline"><RefreshCcw />Refresh</Button>
        </EmptyPreview>
      </EmptyExample>

      <DocHeading id="avatar">Avatar</DocHeading>
      <p>Use <code>EmptyMedia</code> to display an avatar in the empty state.</p>
      <EmptyExample name="avatar">
        <EmptyPreview className="absolute inset-0" media={<Portrait src={shadcn} />} title="User Offline" description="This user is currently offline. You can leave a message to notify them or try again later.">
          <Button size="sm">Leave Message</Button>
        </EmptyPreview>
      </EmptyExample>

      <DocHeading id="avatar-group">Avatar Group</DocHeading>
      <p>Use <code>EmptyMedia</code> to display an avatar group in the empty state.</p>
      <EmptyExample name="avatar-group">
        <EmptyPreview className="absolute inset-0" media={<div className="flex -space-x-2">{[shadcn, maxleiter, evilrabbit].map(src => <Portrait key={src} src={src} ring />)}</div>} title="No Team Members" description="Invite your team to collaborate on this project.">
          <Button size="sm"><Plus />Invite Members</Button>
        </EmptyPreview>
      </EmptyExample>

      <DocHeading id="input-group">InputGroup</DocHeading>
      <p>You can add an <code>InputGroup</code> to <code>EmptyContent</code>.</p>
      <EmptyExample name="input-group">
        <EmptyPreview className="absolute inset-0" title="404 - Not Found" description="The page you're looking for doesn't exist. Try searching for what you need below.">
          <div className="flex h-8 w-full items-center gap-2 rounded-lg border px-2.5 text-muted-foreground sm:w-3/4">
            <Search className="size-4 shrink-0" />
            <input aria-label="Search pages" className="min-w-0 flex-1 text-foreground outline-none" placeholder="Try searching for pages..." />
            <kbd className="rounded-sm bg-muted px-1">/</kbd>
          </div>
          <p className="text-muted-foreground">Need help? <a href="#" onClick={event => event.preventDefault()} className="underline underline-offset-4">Contact support</a></p>
        </EmptyPreview>
      </EmptyExample>

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Use the <Link to="/docs/components/direction">Direction</Link> provider to render an empty state in a right-to-left language.</p>
      <Example id="example-rtl" demo="empty/rtl" source={demoSrc} height={440} preview={<RTLPreview />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>Each function returns a <code>ui.Element</code> for further styling. Arguments shown below must be supplied.</p>
      {api.map(([label, signature, description, rows]) => (
        <section key={label}>
          <h3 id={`api-${label.toLowerCase()}`} className="scroll-m-24">{label}</h3>
          <p>{description}</p>
          <p><code>{signature}</code></p>
          <ApiTable rows={rows.map(([name, type, defaultValue]) => [name, type, defaultValue])} />
        </section>
      ))}
      <h3 className="scroll-m-24">EmptyProps</h3>
      <p>The original <code>Empty(props, content)</code> helper remains available for simple states. Its content callback may be nil.</p>
      <ApiTable rows={[
        ["Icon", "*ui.SVG", "nil"],
        ["Title", "string", '""'],
        ["Description", "string", '""'],
      ]} />
    </DocsPage>
  )
}

function EmptyExample({ name, children }: { name: string; children: ReactNode }) {
  return <Example id={`example-${name}`} demo={`empty/${name}`} source={variantsSrc} height={384} preview={children} />
}

function MediaIcon({ children }: { children: ReactNode }) {
  return <div className="grid size-8 place-items-center rounded-lg bg-muted [&_svg]:size-4">{children}</div>
}

function Portrait({ src, ring = false }: { src: string; ring?: boolean }) {
  return <img src={src} alt="" className={`size-12 rounded-full object-cover grayscale ${ring ? "ring-2 ring-background" : ""}`} />
}

function EmptyPreview({ title, description, media, children, footer, className }: {
  title: string; description: ReactNode; media?: ReactNode; children: ReactNode; footer?: ReactNode; className?: string
}) {
  return (
    <div className={`flex flex-col items-center justify-center gap-4 p-6 text-center text-sm ${className ?? ""}`}>
      <div className="flex w-full max-w-sm flex-col items-center gap-2">
        {media && <div className="mb-2">{media}</div>}
        <p className="font-medium tracking-tight">{title}</p>
        <p className="leading-relaxed text-muted-foreground">{description}</p>
      </div>
      <div className="flex w-full max-w-sm flex-col items-center gap-2.5">{children}</div>
      {footer}
    </div>
  )
}

const projects = {
  en: ["No Projects Yet", "You haven't created any projects yet. Get started by creating your first project.", "Create Project", "Import Project", "Learn More"],
  ar: ["لا توجد مشاريع بعد", "لم تقم بإنشاء أي مشاريع بعد. ابدأ بإنشاء مشروعك الأول.", "إنشاء مشروع", "استيراد مشروع", "تعرف على المزيد"],
  he: ["אין פרויקטים עדיין", "עדיין לא יצרת פרויקטים. התחל על ידי יצירת הפרויקט הראשון שלך.", "צור פרויקט", "ייבא פרויקט", "למד עוד"],
}

function ProjectPreview({ language }: { language: keyof typeof projects }) {
  const [title, description, create, importProject, learn] = projects[language]
  const Arrow = language === "en" ? ArrowUpRight : ArrowUpLeft
  return (
    <div className="flex flex-1 items-center justify-center self-stretch" dir={language === "en" ? "ltr" : "rtl"} lang={language}>
      <EmptyPreview className="w-full" media={<MediaIcon><FolderCode /></MediaIcon>} title={title} description={description}
        footer={<Button size="sm" variant="link" className="text-muted-foreground">{learn}<Arrow /></Button>}>
        <div className="flex flex-wrap justify-center gap-2">
          <Button>{create}</Button>
          <Button variant="outline">{importProject}</Button>
        </div>
      </EmptyPreview>
    </div>
  )
}

function RTLPreview() {
  const [language, setLanguage] = useState<keyof typeof projects>("ar")
  return (
    <div className="absolute inset-0 flex flex-col text-sm">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" className="h-8 w-36 rounded-lg border bg-background px-2" value={language} onChange={(event) => setLanguage(event.target.value as keyof typeof projects)}>
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <ProjectPreview language={language} />
    </div>
  )
}