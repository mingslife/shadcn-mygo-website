import { useState } from "react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import demoSrc from "@catalog/menubar/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["checkbox", "Checkbox"],
  ["radio", "Radio"],
  ["submenu", "Submenu"],
  ["with-icons", "With Icons"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

function Bar({ titles }: { titles: string[] }) {
  return (
    <div className="flex h-8 w-72 items-center gap-0.5 rounded-lg border p-[3px] text-sm">
      {titles.map((m) => (
        <span key={m} className="rounded-sm px-1.5 py-0.5 font-medium">
          {m}
        </span>
      ))}
    </div>
  )
}

function RTLPreview() {
  const [language, setLanguage] = useState<"en" | "ar" | "he">("ar")
  const titles = {
    en: ["File", "Edit", "View", "Profiles"],
    ar: ["ملف", "تعديل", "عرض", "الملفات الشخصية"],
    he: ["קובץ", "ערוך", "תצוגה", "פרופילים"],
  }[language]
  return (
    <div className="absolute inset-5 flex flex-col">
      <div className="flex h-16 shrink-0 items-center border-b px-4">
        <select aria-label="Language" value={language} onChange={(event) => setLanguage(event.target.value as "en" | "ar" | "he")} className="h-8 w-36 rounded-lg border bg-background px-2 text-sm">
          <option value="en">English</option>
          <option value="ar">Arabic (العربية)</option>
          <option value="he">Hebrew (עברית)</option>
        </select>
      </div>
      <div className="flex flex-1 items-center justify-center pb-[240px]" dir={language === "en" ? "ltr" : "rtl"}>
        <Bar titles={titles} />
      </div>
    </div>
  )
}

export function MenubarPage() {
  return (
    <DocsPage
      title="Menubar"
      description="A visually persistent menu common in desktop applications that provides quick access to a consistent set of commands."
      toc={toc}
      prev={{ title: "Marker", to: "/docs/components/marker" }}
      next={{ title: "Message", to: "/docs/components/message" }}
    >
      <Example
        id="demo"
        demo="menubar/demo"
        source={demoSrc}
        height={420}
        scroll
        preview={<Bar titles={["File", "Edit", "View", "Profiles"]} />}
      />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)`} />
      <CodeBlock
        lang="go"
        code={`// Keep signals outside the render function so menu state persists.
var file, edit = ui.NewSignal(false), ui.NewSignal(false)

func ExampleMenubar() {
    components.Menubar([]components.MenubarMenu{
        {Title: "File", Open: file, Content: func() {
            components.MenubarItem("New Tab", components.MenubarItemProps{Shortcut: "⌘T"}).
                OnClick(func() { file.Set(false) })
            components.MenubarItem("New Window", components.MenubarItemProps{Shortcut: "⌘N"}).
                OnClick(func() { file.Set(false) })
            components.MenubarSeparator()
            components.MenubarItem("Share", components.MenubarItemProps{}).
                OnClick(func() { file.Set(false) })
            components.MenubarItem("Print", components.MenubarItemProps{Shortcut: "⌘P"}).
                OnClick(func() { file.Set(false) })
        }},
        {Title: "Edit", Open: edit, Content: func() {
            components.MenubarItem("Undo", components.MenubarItemProps{Shortcut: "⌘Z"}).
                OnClick(func() { edit.Set(false) })
        }},
    })
}`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Menubar</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Menubar ([]MenubarMenu)
├── MenubarMenu
│   ├── Title (the trigger)
│   └── Content (the panel)
│       ├── components.MenubarLabel
│       ├── components.MenubarItem
│       ├── components.MenubarSeparator
│       ├── components.MenubarCheckItem
│       ├── components.MenubarRadioItem
│       └── components.MenubarSubMenu
│           └── components.MenubarItem
└── MenubarMenu
    ├── Title
    └── Content
        └── components.MenubarItem`}
      />

      <DocHeading id="checkbox">Checkbox</DocHeading>
      <p>
        Use <code>MenubarCheckItem</code> for toggling options; the check sits before the label.
      </p>
      <Example
        id="checkbox-example"
        demo="menubar/checkbox"
        source={demoSrc}
        height={340}
        scroll
        preview={<Bar titles={["View", "Format"]} />}
      />

      <DocHeading id="radio">Radio</DocHeading>
      <p>
        Use <code>MenubarRadioItem</code> for exclusive choices; the caller owns the selected value.
      </p>
      <Example
        id="radio-example"
        demo="menubar/radio"
        source={demoSrc}
        height={340}
        scroll
        preview={<Bar titles={["Profiles", "Theme"]} />}
      />

      <DocHeading id="submenu">Submenu</DocHeading>
      <p>
        Use <code>MenubarSubMenu</code> for nested menus that open to the side on hover or click.
      </p>
      <Example
        id="submenu-example"
        demo="menubar/submenu"
        source={demoSrc}
        height={380}
        scroll
        preview={<Bar titles={["File", "Edit"]} />}
      />

      <DocHeading id="with-icons">With Icons</DocHeading>
      <p>
        Set <code>Icon</code> on <code>MenubarItemProps</code> to add icons to menu items.
      </p>
      <Example
        id="icons-example"
        demo="menubar/icons"
        source={demoSrc}
        height={320}
        scroll
        preview={<Bar titles={["File", "More"]} />}
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the bar in <code>DirectionProvider</code> with <code>DirectionRightToLeft</code> for RTL support; submenus
        open to the left.
      </p>
      <Example
        id="rtl-example"
        demo="menubar/rtl"
        source={demoSrc}
        height={420}
        scroll
        preview={<RTLPreview />}
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Menubar</h3>
      <p>
        <code>Menubar(menus []MenubarMenu) ui.Element</code> draws the bar; opening one menu closes the others, and
        while one is open the pointer switches menus as it crosses the titles.
      </p>
      <ApiTable
        rows={[
          ["Menu.Title", "string", "—"],
          ["Menu.Open", "*ui.Signal[bool]", "—"],
          ["Menu.Content", "func()", "—"],
          ["Menu.Width", "float32", "0 (fits, min 144)"],
        ]}
      />
      <h3>MenubarItem</h3>
      <p>
        <code>MenubarItem(label, MenubarItemProps) ui.Element</code> draws an action row; attach{" "}
        <code>OnClick</code> to the returned element to handle the click.
      </p>
      <ApiTable
        rows={[
          ["Icon", "*ui.SVG", "nil"],
          ["Shortcut", "string", `""`],
          ["Destructive", "bool", "false"],
          ["Disabled", "bool", "false"],
          ["Inset", "bool", "false"],
        ]}
      />
      <h3>MenubarCheckItem / MenubarRadioItem</h3>
      <p>
        <code>MenubarCheckItem(label, checked)</code> toggles; <code>MenubarRadioItem(label, selected, props)</code>{" "}
        picks exclusively. Their indicator sits before the label.
      </p>
      <h3>MenubarSubMenu / MenubarLabel / MenubarSeparator</h3>
      <p>
        <code>MenubarSubMenu(label, open *ui.Signal[bool], content)</code> opens a nested panel; <code>MenubarLabel(text)</code>{" "}
        heads a group; <code>MenubarSeparator()</code> rules between groups.
      </p>
    </DocsPage>
  )
}