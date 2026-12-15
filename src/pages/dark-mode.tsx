import { Contrast, Globe, Palette, SunMoon } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { LinkedCard } from "@/components/ui/linked-card"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"

const toc: TocItem[] = [
  ["system-appearance", "System Appearance"],
  ["force-a-theme", "Force a Theme"],
  ["theme-tokens", "Theme Tokens"],
  ["preview-embeds", "Preview & Embeds"],
]

const cards = [
  { title: "System Appearance", href: "#system-appearance", icon: SunMoon },
  { title: "Force a Theme", href: "#force-a-theme", icon: Contrast },
  { title: "Theme Tokens", href: "#theme-tokens", icon: Palette },
  { title: "Preview & Embeds", href: "#preview-embeds", icon: Globe },
]

export function DarkModePage() {
  return (
    <DocsPage
      title="Dark Mode"
      description="Adding dark mode to your app."
      toc={toc}
      prev={{ title: "Theming", to: "/docs/theming" }}
      next={{ title: "Components", to: "/docs/components" }}
    >
      <div className="mt-8 grid gap-4 sm:grid-cols-2 sm:gap-6">
        {cards.map(({ title, href, icon: Icon }) => (
          <LinkedCard key={title} href={href}>
            <Icon className="size-10" strokeWidth={1.5} />
            <p className="mt-2 font-medium">{title}</p>
          </LinkedCard>
        ))}
      </div>

      <DocHeading id="system-appearance">System Appearance</DocHeading>
      <p>
        shadcn-mygo follows the system appearance out of the box. Call{" "}
        <code>theme.Apply</code> at the top of your view: it reads the window&apos;s appearance from{" "}
        <code>c.Theme().Dark</code> and installs the matching light or dark theme, so every
        component drawn after it adapts on the next frame.
      </p>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/theme"
)

func view(c *ui.Context) {
    theme.Apply(c)
    // components draw with the light or dark tokens
}`}
      />
      <p>
        When the user switches the system between light and dark, MyGo redraws the window and{" "}
        <code>theme.Apply</code> picks the new appearance automatically — no listener is needed.
      </p>

      <DocHeading id="force-a-theme">Force a Theme</DocHeading>
      <p>
        To override the system appearance — for example with a setting saved in the app&apos;s
        preferences — use <code>mygo.Theme.SetSource</code>:
      </p>
      <CodeBlock
        lang="go"
        code={`mygo.Theme.SetSource(mygo.ThemeDark)   // or mygo.ThemeLight, mygo.ThemeSystem`}
      />
      <p>
        <code>mygo.Theme.SetSource</code> may be called before <code>App.Run</code>, so the app can
        start in the saved appearance. <code>theme.Apply</code> then picks up the forced value on
        the next frame.
      </p>

      <DocHeading id="theme-tokens">Theme Tokens</DocHeading>
      <p>
        Read the active tokens with <code>theme.TokensOf(c)</code>. The same values are available
        directly as <code>theme.Light()</code> and <code>theme.Dark()</code> for code that draws
        outside a view.
      </p>
      <CodeBlock
        lang="go"
        code={`tk := theme.TokensOf(c)
ui.Column(c).Fill().
    Background(tk.Background).
    Children(func() {
        ui.Text(c, "Hello").TextColor(tk.Foreground)
    })`}
      />
      <p>
        Tokens cover the same semantic colors as shadcn/ui: <code>Background</code>,{" "}
        <code>Foreground</code>, <code>Primary</code>, <code>Secondary</code>, <code>Muted</code>,{" "}
        <code>Accent</code>, <code>Destructive</code>, <code>Border</code>, <code>Input</code>,{" "}
        <code>Ring</code>, <code>Sidebar</code>, the five <code>Chart</code> colors and{" "}
        <code>Radius</code>. <code>theme.Over</code> composites a translucent token onto an opaque
        one, as CSS alpha compositing does.
      </p>

      <DocHeading id="preview-embeds">Preview &amp; Embeds</DocHeading>
      <p>
        In the browser, MyGo reads <code>prefers-color-scheme</code>. A page embedding an app in a
        frame can instead set the <code>data-mygo-theme</code> attribute on its root element to{" "}
        <code>dark</code> or <code>light</code>, which wins over the browser preference — the
        previews on this site mirror the docs page&apos;s theme toggle that way.
      </p>
      <CodeBlock
        lang="go"
        code={`// An HTML page embedding its view mirrors its own theme to the frame:
document.documentElement.dataset.mygoTheme = isDark ? "dark" : "light"`}
      />
      <p>
        For plain web pages, declare <code>color-scheme: light dark</code> in CSS so form controls
        and scrollbars follow the appearance too.
      </p>
    </DocsPage>
  )
}
