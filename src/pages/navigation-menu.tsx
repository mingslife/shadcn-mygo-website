import { useEffect, useLayoutEffect, useRef, useState } from "react"
import { CircleAlert, CircleCheck, CircleDashed } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/navigationmenu/demos.go?raw"
import rtlSrc from "@catalog/navigationmenu/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["link-component", "Link Component"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function MenuPreview({ rtl = false }: { rtl?: boolean }) {
  const [language, setLanguage] = useState<"en" | "ar" | "he">(rtl ? "ar" : "en")
  const [open, setOpen] = useState<number | null>(null)
  const navRef = useRef<HTMLElement>(null)
  const previewRef = useRef<HTMLDivElement>(null)
  const popupRef = useRef<HTMLDivElement>(null)
  const closeTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const cancelClose = () => {
    if (closeTimer.current !== null) clearTimeout(closeTimer.current)
    closeTimer.current = null
  }
  useEffect(() => () => cancelClose(), [])
  useEffect(() => {
    if (open === null) return
    const dismiss = (event: PointerEvent) => {
      if (!navRef.current?.contains(event.target as Node)) setOpen(null)
    }
    document.addEventListener("pointerdown", dismiss)
    return () => document.removeEventListener("pointerdown", dismiss)
  }, [open])
  useLayoutEffect(() => {
    if (open === null) return
    const fit = () => {
      if (open === 1 && window.innerWidth < 768) {
        setOpen(null)
        return
      }
      const preview = previewRef.current
      const popup = popupRef.current
      if (!preview || !popup) return
      const frame = preview.getBoundingClientRect()
      popup.style.transform = ""
      popup.style.maxWidth = `${Math.max(0, frame.width - 8)}px`
      const bounds = popup.getBoundingClientRect()
      const shift = bounds.left < frame.left + 4 ? frame.left + 4 - bounds.left
        : bounds.right > frame.right - 4 ? frame.right - 4 - bounds.right : 0
      popup.style.transform = `translateX(${shift}px)`
      popup.style.maxHeight = `${Math.max(0, frame.bottom - bounds.top - 4)}px`
    }
    fit()
    const observer = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(fit)
    if (previewRef.current) observer?.observe(previewRef.current)
    window.addEventListener("resize", fit)
    return () => { observer?.disconnect(); window.removeEventListener("resize", fit) }
  }, [open, language])
  const icons = [CircleAlert, CircleDashed, CircleCheck]
  const content = {
    en: {
      labels: ["Getting started", "Components", "With Icon", "Docs"],
      panels: [
        [["Introduction", "Re-usable components built with Tailwind CSS.", "/docs"], ["Installation", "How to install dependencies and structure your app.", "/docs/installation"], ["Typography", "Styles for headings, paragraphs, lists...etc", "/docs/primitives/typography"]],
        [["Alert Dialog", "A modal dialog that interrupts the user with important content and expects a response.", "/docs/primitives/alert-dialog"], ["Hover Card", "For sighted users to preview content available behind a link.", "/docs/primitives/hover-card"], ["Progress", "Displays an indicator showing the completion progress of a task, typically displayed as a progress bar.", "/docs/primitives/progress"], ["Scroll-area", "Visually or semantically separates content.", "/docs/primitives/scroll-area"], ["Tabs", "A set of layered sections of content—known as tab panels—that are displayed one at a time.", "/docs/primitives/tabs"], ["Tooltip", "A popup that displays information related to an element when the element receives keyboard focus or the mouse hovers over it.", "/docs/primitives/tooltip"]],
        [["Backlog", "", "#"], ["To Do", "", "#"], ["Done", "", "#"]],
      ],
    },
    ar: {
      labels: ["البدء", "المكونات", "مع أيقونة", "الوثائق"],
      panels: [
        [["مقدمة", "مكونات قابلة لإعادة الاستخدام مبنية باستخدام Tailwind CSS.", "/docs"], ["التثبيت", "كيفية تثبيت التبعيات وتنظيم تطبيقك.", "/docs/installation"], ["الطباعة", "أنماط للعناوين والفقرات والقوائم...إلخ", "/docs/primitives/typography"]],
        [["حوار التنبيه", "حوار نافذة يقطع المستخدم بمحتوى مهم ويتوقع استجابة.", "/docs/primitives/alert-dialog"], ["بطاقة التحويم", "للمستخدمين المبصرين لمعاينة المحتوى المتاح خلف الرابط.", "/docs/primitives/hover-card"], ["التقدم", "يعرض مؤشرًا يوضح تقدم إتمام المهمة، عادةً يتم عرضه كشريط تقدم.", "/docs/primitives/progress"], ["منطقة التمرير", "يفصل المحتوى بصريًا أو دلاليًا.", "/docs/primitives/scroll-area"], ["التبويبات", "مجموعة من أقسام المحتوى المتعددة الطبقات—المعروفة بألواح التبويب—التي يتم عرضها واحدة في كل مرة.", "/docs/primitives/tabs"], ["تلميح", "نافذة منبثقة تعرض معلومات متعلقة بعنصر عندما يتلقى العنصر التركيز على لوحة المفاتيح أو عند تحويم الماوس فوقه.", "/docs/primitives/tooltip"]],
        [["قائمة الانتظار", "", "#"], ["المهام", "", "#"], ["منجز", "", "#"]],
      ],
    },
    he: {
      labels: ["התחלה", "רכיבים", "עם אייקון", "תיעוד"],
      panels: [
        [["הקדמה", "רכיבים לשימוש חוזר שנבנו עם Tailwind CSS.", "/docs"], ["התקנה", "כיצד להתקין תלויות ולבנות את האפליקציה שלך.", "/docs/installation"], ["טיפוגרפיה", "סגנונות לכותרות, פסקאות, רשימות...וכו'", "/docs/primitives/typography"]],
        [["דיאלוג התראה", "דיאלוג מודאלי שמפריע למשתמש עם תוכן חשוב ומצפה לתגובה.", "/docs/primitives/alert-dialog"], ["כרטיס ריחוף", "למשתמשים רואים כדי להציג תצוגה מקדימה של תוכן זמין מאחורי קישור.", "/docs/primitives/hover-card"], ["התקדמות", "מציג אינדיקטור המציג את התקדמות ההשלמה של משימה, בדרך כלל מוצג כסרגל התקדמות.", "/docs/primitives/progress"], ["אזור גלילה", "מפריד תוכן חזותית או סמנטית.", "/docs/primitives/scroll-area"], ["כרטיסיות", "קבוצה של חלקי תוכן מרובדים—המכונים לוחות כרטיסיות—המוצגים אחד בכל פעם.", "/docs/primitives/tabs"], ["טולטיפ", "חלון קופץ המציג מידע הקשור לאלמנט כאשר האלמנט מקבל מיקוד מקלדת או כאשר העכבר מרחף מעליו.", "/docs/primitives/tooltip"]],
        [["רשימת המתנה", "", "#"], ["לעשות", "", "#"], ["הושלם", "", "#"]],
      ],
    },
  }[language]
  return (
    <div ref={previewRef} className="absolute inset-5 flex flex-col" onKeyDown={(event) => { if (event.key === "Escape") setOpen(null) }}>
      {rtl && <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(event) => { setLanguage(event.target.value as "en" | "ar" | "he"); setOpen(null) }} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm">
          <option value="en">English</option><option value="ar">Arabic (العربية)</option><option value="he">Hebrew (עברית)</option>
        </select>
      </div>}
      <div className="flex flex-1 items-center justify-center">
        <nav ref={navRef} aria-label="Main" dir={language === "en" ? "ltr" : "rtl"} onPointerEnter={cancelClose} onPointerLeave={(event) => {
          if (event.pointerType === "touch") return
          cancelClose()
          closeTimer.current = setTimeout(() => setOpen(null), 150)
        }} onBlur={(event) => { if (!event.currentTarget.contains(event.relatedTarget)) setOpen(null) }} className="flex items-center text-sm">
          {content.labels.map((label, index) => index === 3 ? (
            <a key={label} href="https://ui.shadcn.com/docs" className="flex h-9 items-center rounded-lg px-2.5 py-1.5 font-medium hover:bg-muted">{label}</a>
          ) : (
            <div key={label} className={`relative ${index === 1 ? "hidden md:block" : ""}`}>
              <button type="button" aria-expanded={open === index} onClick={() => setOpen(open === index ? null : index)} onPointerEnter={(event) => { if (event.pointerType !== "touch") setOpen(index) }} className={`flex h-9 items-center gap-1 rounded-lg px-2.5 py-1.5 font-medium hover:bg-muted ${open === index ? "bg-muted/50" : ""}`}>
                {label}<svg aria-hidden="true" viewBox="0 0 24 24" className={`size-3 transition-transform duration-300 ${open === index ? "rotate-180" : ""}`} fill="none" stroke="currentColor" strokeWidth="2"><path d="m6 9 6 6 6-6" /></svg>
              </button>
              {open === index && <div ref={popupRef} className={`absolute top-full z-10 mt-2 w-max overflow-auto rounded-lg bg-popover p-1 text-popover-foreground shadow-sm ring-1 ring-foreground/10 ${language === "en" ? "left-0" : "right-0"}`}>
                <div className={`max-w-full ${index === 0 ? "w-96" : index === 1 ? "grid w-[500px] grid-cols-2 gap-2 lg:w-[600px]" : "w-[200px]"}`}>
                  {content.panels[index].map(([title, description, href], itemIndex) => {
                    const Icon = icons[itemIndex]
                    return <a key={title} href={href === "#" ? "#" : `https://ui.shadcn.com${href}`} onClick={(event) => { if (href === "#") event.preventDefault(); setOpen(null) }} className="flex items-center gap-2 rounded-md p-2 hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50">
                      {index === 2 && <Icon aria-hidden="true" className="size-4 shrink-0" />}
                      <span className="min-w-0"><span className="block font-medium leading-none">{title}</span>{description && <span className="mt-1 line-clamp-2 block text-muted-foreground">{description}</span>}</span>
                    </a>
                  })}
                </div>
              </div>}
            </div>
          ))}
        </nav>
      </div>
    </div>
  )
}

export function NavigationMenuPage() {
  return (
    <DocsPage
      title="Navigation Menu"
      description="A collection of links for navigating websites."
      toc={toc}
      prev={{ title: "Message Scroller", to: "/docs/components/message-scroller" }}
      next={{ title: "Pagination", to: "/docs/components/pagination" }}
    >
      <Example id="demo" demo="navigation-menu/demo" source={demoSrc} height={384} scroll preview={<MenuPreview />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

var open = ui.NewSignal(false)

func ExampleNavigationMenu() {
    components.NavigationMenu([]components.NavigationMenuItem{
        {Label: "Getting started", Open: open, Panel: func() {
            components.NavigationMenuLink(nil, "Introduction", "Learn more.").
                OnClick(func() { open.Set(false) })
        }},
        {Label: "Docs", OnClick: func() { /* navigate */ }},
    })
}`} />

      <DocHeading id="composition">Composition</DocHeading>
      <p>Use menu items with a panel for grouped links, or without one for a direct link:</p>
      <CodeBlock lang="text" code={`NavigationMenu
├── NavigationMenuItem (with Panel and Open)
│   └── Panel
│       ├── NavigationMenuLink
│       └── NavigationMenuLink
└── NavigationMenuItem (direct link)`} />

      <DocHeading id="link-component">Link Component</DocHeading>
      <p>
        A direct menu item runs its <code>OnClick</code> callback when clicked. A panel link reports
        its click; handle navigation using your application&apos;s router.
      </p>
      <CodeBlock lang="go" code={`components.NavigationMenu([]components.NavigationMenuItem{
    {Label: "Docs", OnClick: func() {
        // Navigate to the documentation.
    }},
})`} />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>Wrap the menu in <code>DirectionProvider</code> for right-to-left layouts.</p>
      <Example id="rtl-example" demo="navigation-menu/rtl" source={rtlSrc} height={384} scroll preview={<MenuPreview rtl />} />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>NavigationMenuItem</h3>
      <ApiTable rows={[
        ["Label", "string", '""'],
        ["Open", "*ui.Signal[bool]", "nil"],
        ["Panel", "func()", "nil"],
        ["Active", "bool", "false"],
        ["OnClick", "func()", "nil"],
      ]} />
      <h3>NavigationMenuLink</h3>
      <ApiTable rows={[
        ["icon", "*ui.SVG", "nil"],
        ["title, description", "string", "—"],
      ]} />
      <h3>NavigationMenuColumn</h3>
      <ApiTable rows={[
        ["title", "string", "—"],
        ["content", "func()", "—"],
      ]} />
    </DocsPage>
  )
}
