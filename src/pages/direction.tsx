import { useState } from "react"
import { CircleAlert } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { Button } from "@/components/ui/button"
import locales from "@catalog/card/login-locales.json"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["usedirection", "useDirection"],
]

export function DirectionPage() {
  return (
    <DocsPage
      title="Direction"
      description="A provider component that sets the text direction for your application."
      toc={toc}
      prev={{ title: "Dialog", to: "/docs/components/dialog" }}
      next={{ title: "Drawer", to: "/docs/components/drawer" }}
    >
      <p>
        Use <code>DirectionProvider</code> to set the direction (<code>ltr</code> or{" "}
        <code>rtl</code>) for your application or a subtree. This is essential for supporting
        right-to-left languages like Arabic, Hebrew, and Persian.
      </p>
      <p>
        The preview starts in RTL mode. Use the language selector to switch languages.
        For more examples, look for the RTL section on component pages.
      </p>
      <Example id="demo" demo="direction/demo" height={500} preview={<LoginPreview />} />

      <DocHeading id="installation">Installation</DocHeading>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />

      <DocHeading id="usage">Usage</DocHeading>
      <CodeBlock lang="go" code={`import "github.com/mingslife/shadcn-mygo/components"`} />
      <CodeBlock
        lang="go"
        code={`components.DirectionProvider(components.DirectionRightToLeft, func() {
    // Build your application content here.
})`}
      />

      <DocHeading id="usedirection">useDirection</DocHeading>
      <p>
        In MyGo, <code>components.DirectionOf()</code> returns the current direction,
        inherited from the nearest provider or the window. Use <code>components.DirectionRTL()</code>{" "}
        when you only need to know whether it is right to left.
      </p>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
)

func currentDirection() {
    direction := "ltr"
    if components.DirectionOf() == components.DirectionRightToLeft {
        direction = "rtl"
    }
    ui.Text("Current direction: " + direction)
}`}
      />
    </DocsPage>
  )
}

function LoginPreview() {
  const [language, setLanguage] = useState<keyof typeof locales>("ar")
  const t = locales[language]
  const inputStyle = "h-8 w-full rounded-lg border border-input bg-transparent px-2.5"
  return (
    <div className="absolute inset-0 flex flex-col text-sm">
      <div className="flex h-16 shrink-0 items-center border-b px-4" dir="ltr">
        <select
          aria-label="Language"
          className="h-7 w-36 rounded-lg border bg-background px-2.5 text-sm"
          value={language}
          onChange={(event) => setLanguage(event.target.value as keyof typeof locales)}
        >
          {Object.entries(locales).map(([code, locale]) => (
            <option key={code} value={code}>{locale.label}</option>
          ))}
        </select>
        <button
          type="button"
          aria-label="Toggle"
          className="ml-auto flex size-7 items-center justify-center rounded-lg text-foreground hover:bg-muted"
        >
          <CircleAlert className="size-4" />
        </button>
      </div>
      <div className="flex flex-1 items-center justify-center px-5">
        <div dir={t.dir} lang={language} className="grid w-full max-w-sm gap-4 overflow-hidden rounded-xl border bg-card pt-4 text-card-foreground">
          <div className="grid gap-1 px-4">
            <div className="flex items-center justify-between gap-2">
              <span className="text-base font-medium">{t.title}</span>
              <Button variant="link">{t.signUp}</Button>
            </div>
            <p className="text-muted-foreground">{t.description}</p>
          </div>
          <div className="grid gap-6 px-4">
            <div className="grid gap-2">
              <label htmlFor="direction-email" className="font-medium">{t.email}</label>
              <input id="direction-email" type="email" placeholder="m@example.com" className={inputStyle} />
            </div>
            <div className="grid gap-2">
              <div className="flex items-center justify-between gap-2">
                <label htmlFor="direction-password" className="font-medium">{t.password}</label>
                <Button variant="link" className="h-auto p-0 font-normal">{t.forgotPassword}</Button>
              </div>
              <input id="direction-password" type="password" className={inputStyle} />
            </div>
          </div>
          <div className="grid gap-2 border-t bg-muted/50 p-4">
            <Button className="w-full">{t.login}</Button>
            <Button className="w-full" variant="outline">{t.loginWithGoogle}</Button>
          </div>
        </div>
      </div>
    </div>
  )
}
