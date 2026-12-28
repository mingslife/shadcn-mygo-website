import { Link } from "react-router-dom"
import { CodeBlock } from "@/components/code-block"
import { Callout } from "@/components/ui/callout"
import { Button } from "@/components/ui/button"
import { LinkedCard } from "@/components/ui/linked-card"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"

const toc: TocItem[] = [
  ["use-go-modules", "Use Go Modules"],
  ["use-cli", "Use the CLI"],
  ["use-catalog", "Use the Catalog"],
  ["existing-project", "Existing Project"],
]

export function InstallationPage() {
  return (
    <DocsPage
      title="Installation"
      description="How to install dependencies and structure your app."
      toc={toc}
      prev={{ title: "Introduction", to: "/docs" }}
      next={{ title: "Theming", to: "/docs/theming" }}
    >
      <Callout className="mb-6 border-emerald-600 bg-emerald-100 dark:border-emerald-400 dark:bg-emerald-900">
        <p>
          <strong>Recommended for new projects:</strong> Use the{" "}
          <Link to="/docs/components">components catalog</Link> to preview every component and
          copy the Go code that draws it.
        </p>
      </Callout>

      <p>Choose the setup that matches your starting point.</p>

      <div className="mt-6 grid gap-4 sm:grid-cols-2 sm:gap-6 lg:grid-cols-4">
        <LinkedCard href="#use-go-modules" className="items-start gap-1 p-6 text-sm md:p-6">
          <div className="font-medium">Use Go Modules</div>
          <div className="leading-relaxed text-muted-foreground">
            Add shadcn-mygo to your app with one go get command.
          </div>
        </LinkedCard>
        <LinkedCard href="#use-cli" className="items-start gap-1 p-6 text-sm md:p-6">
          <div className="font-medium">Use the CLI</div>
          <div className="leading-relaxed text-muted-foreground">
            Copy individual components into your project with one command.
          </div>
        </LinkedCard>
        <LinkedCard href="#use-catalog" className="items-start gap-1 p-6 text-sm md:p-6">
          <div className="font-medium">Use the Catalog</div>
          <div className="leading-relaxed text-muted-foreground">
            Run any component demo natively from the terminal.
          </div>
        </LinkedCard>
        <LinkedCard href="#existing-project" className="items-start gap-1 p-6 text-sm md:p-6">
          <div className="font-medium">Existing Project</div>
          <div className="leading-relaxed text-muted-foreground">
            Add shadcn-mygo to an app you already created.
          </div>
        </LinkedCard>
      </div>

      <DocHeading id="use-go-modules">Use Go Modules</DocHeading>
      <p>Add shadcn-mygo to a MyGo app with a single command:</p>
      <CodeBlock lang="bash" code="go get github.com/mingslife/shadcn-mygo" />
      <p>
        Requires Go 1.27 or later. MyGo v1.0.0-beta.14 is pulled in as a dependency.
      </p>
      <p>
        Available for macOS, Linux, Windows, iOS, and Android, plus the web through
        WebAssembly.
      </p>

      <DocHeading id="use-cli">Use the CLI</DocHeading>
      <p>
        Instead of depending on the whole library, copy individual components into your project
        under <code>pkg/</code> and customize them freely:
      </p>
      <CodeBlock
        lang="bash"
        code={`go install github.com/mingslife/shadcn-mygo/cmd/shadcn-mygo@latest
shadcn-mygo add buttongroup`}
      />
      <p>
        Or run it without installing:
      </p>
      <CodeBlock
        lang="bash"
        code="go run github.com/mingslife/shadcn-mygo/cmd/shadcn-mygo@latest add buttongroup"
      />
      <p>
        Sources are downloaded from the repository&apos;s <code>main</code> branch, together with
        the packages they depend on:
      </p>
      <CodeBlock
        lang="text"
        code={`pkg/components/buttongroup/
pkg/components/button/          # pulled in as a dependency of buttongroup
pkg/theme/
pkg/viewport/`}
      />
      <p>
        Imports are rewritten to your module&apos;s <code>pkg/</code> path, and the copied files
        are plain Go source you can edit in place. Existing files are left untouched unless you
        confirm overwriting.
      </p>

      <DocHeading id="use-catalog">Use the Catalog</DocHeading>
      <p>
        Every component on this site is a runnable Go demo. Preview it in the browser, then copy
        the source into your app.
      </p>
      <Button asChild size="sm">
        <Link to="/docs/components" className="mt-6 no-underline!">
          Open the catalog
        </Link>
      </Button>
      <p>Run any demo natively from the terminal with the catalog module:</p>
      <CodeBlock lang="bash" code="cd catalog && go run . button/default" />
      <p>
        Supported demos: one folder per component, named <code>{"<component>/<demo>"}</code>.
      </p>

      <DocHeading id="existing-project">Existing Project</DocHeading>
      <p>
        Add shadcn-mygo to an app you already created: install the module, apply the theme once
        at the top of your view, then draw components inside it.
      </p>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components"
    "github.com/mingslife/shadcn-mygo/theme"
)

func view() {
    theme.Apply()
    components.Button("Button", components.ButtonProps{})
}`}
      />
      <p>
        The <code>components</code> package re-exports every component, so you can import
        everything from one path. If you prefer to pull in only what you use, import the
        individual component package instead — <code>button.Button</code> is the same function as{" "}
        <code>components.Button</code>, and <code>button.ButtonProps</code> is{" "}
        <code>components.ButtonProps</code>.
      </p>
      <CodeBlock
        lang="go"
        code={`import (
    "github.com/egoist/mygo/ui"
    "github.com/mingslife/shadcn-mygo/components/button"
    "github.com/mingslife/shadcn-mygo/theme"
)

func view() {
    theme.Apply()
    button.Button("Button", button.ButtonProps{})
}`}
      />
      <p>
        Each component page includes an <code>Installation</code> and <code>Usage</code> section
        with the exact imports and calls for that component.
      </p>
    </DocsPage>
  )
}
