import { ChevronRight } from "lucide-react"
import { Button } from "@/components/ui/button"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/card/login.go?raw"
import smallSrc from "@catalog/card/small.go?raw"
import spacingSrc from "@catalog/card/spacing.go?raw"
import edgeSrc from "@catalog/card/edge.go?raw"
import imageSrc from "@catalog/card/image.go?raw"
import rtlSrc from "@catalog/card/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["size", "Size"],
  ["spacing", "Spacing"],
  ["image", "Image"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function CardPage() {
  return (
    <DocsPage
      title="Card"
      description="Displays a card with header, content, and footer."
      toc={toc}
      prev={{ title: "Calendar", to: "/docs/components/calendar" }}
      next={{ title: "Carousel", to: "/docs/components/carousel" }}
    >
      <Example
        id="demo"
        demo="card/demo"
        source={demoSrc}
        height={480}
        preview={<LoginCard />}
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
        code={`components.Card(func() {
    components.CardHeaderAction("Card Title", "Card Description", func() {
        components.Button("Card Action", components.ButtonProps{Variant: components.ButtonLink})
    })
    components.CardContent(func() { /* Card Content */ })
    components.CardFooter(func() { /* Card Footer */ })
})`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build a <code>Card</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Card
├── CardHeader (CardHeaderAction for the action)
│   ├── Title
│   ├── Description
│   └── Action (factory closure)
├── CardContent
└── CardFooter`}
      />

      <DocHeading id="size">Size</DocHeading>
      <p>
        Use <code>Small: true</code> in <code>components.CardProps</code> to set the size of
        the card to small. The small size variant uses smaller spacing.
      </p>
      <Example
        id="size-example"
        demo="card/small"
        source={smallSrc}
        height={384}
        preview={
          <div className="w-80 rounded-xl border bg-card py-3 text-sm ring-1 ring-foreground/10">
            <div className="space-y-1 px-3">
              <p className="text-base font-medium">Scheduled reports</p>
              <p className="text-sm text-muted-foreground">Weekly snapshots. No more manual exports.</p>
            </div>
            <ul className="mt-3 grid gap-2 px-3 py-2 text-sm">
              {[
                "Choose a schedule (daily, or weekly).",
                "Send to channels or specific teammates.",
                "Include charts, tables, and key metrics.",
              ].map((line) => (
                <li key={line} className="flex gap-2">
                  <ChevronRight className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                  <span>{line}</span>
                </li>
              ))}
            </ul>
            <div className="mt-3 flex flex-col gap-2 border-t bg-muted/50 p-3">
              <Button size="sm" className="w-full">Set up scheduled reports</Button>
              <Button variant="outline" size="sm" className="w-full">See what&apos;s new</Button>
            </div>
          </div>
        }
      />

      <DocHeading id="spacing">Spacing</DocHeading>
      <p>
        In addition to <code>Small</code>, set <code>Spacing</code> in{" "}
        <code>components.CardProps</code> to control the gap between sections and the inset
        of card parts, as the <code>--card-spacing</code> variable.
      </p>
      <Example
        id="spacing-example"
        demo="card/spacing"
        source={spacingSrc}
        height={544}
        preview={
          <div className="grid w-96 gap-4">
            <div className="flex w-fit justify-center gap-1 justify-self-center rounded-lg bg-muted p-1">
              {["16px", "20px", "24px", "32px"].map((label, i) => (
                <span
                  key={label}
                  className={cn(
                    "rounded-md px-2 py-1 text-sm font-medium text-muted-foreground",
                    i === 0 && "bg-background text-foreground shadow-sm"
                  )}
                >
                  {label}
                </span>
              ))}
            </div>
            <LoginCard />
          </div>
        }
      />
      <p>
        Use <code>components.CardContentEdge</code> to make content go edge to edge while the
        other parts keep the card inset, as negative margins with{" "}
        <code>-mx-(--card-spacing)</code>.
      </p>
      <Example
        id="spacing-edge-example"
        demo="card/edge-to-edge"
        source={edgeSrc}
        height={384}
        scroll
        preview={
          <div className="w-96 rounded-xl border bg-card py-4 text-sm ring-1 ring-foreground/10">
            <div className="space-y-1 px-4">
              <p className="text-base font-medium">Terms of Service</p>
              <p className="text-sm text-muted-foreground">Review the terms before accepting the agreement.</p>
            </div>
            <div className="mt-4 max-h-48 space-y-4 overflow-y-scroll border-t bg-muted/50 px-4 py-4 text-sm leading-relaxed">
              <p>These terms govern your use of the workspace, including access to shared documents, project files, and collaboration tools.</p>
              <p>You are responsible for the content you upload and for ensuring that your team has the appropriate permissions to view or edit it.</p>
              <p>We may update features or limits as the service evolves. When those changes materially affect your workflow, we will notify your workspace administrators.</p>
              <p>By continuing, you agree to keep your account credentials secure and to follow your organization&apos;s acceptable use policies.</p>
            </div>
            <div className="mt-4 flex justify-end gap-2 border-t bg-muted/50 p-4">
              <Button variant="outline">Decline</Button>
              <Button>Accept</Button>
            </div>
          </div>
        }
      />

      <DocHeading id="image">Image</DocHeading>
      <p>Add an image before the card header to create a card with an image.</p>
      <Example
        id="image-example"
        demo="card/image"
        source={imageSrc}
        height={512}
        preview={
          <div className="w-96 overflow-hidden rounded-xl border bg-card text-sm ring-1 ring-foreground/10">
            <div className="relative aspect-video w-full overflow-hidden">
              <img
                src="https://avatar.vercel.sh/shadcn1"
                alt="Event cover"
                className="size-full object-cover grayscale brightness-60 dark:brightness-40"
              />
              <div className="absolute inset-0 bg-black/35" />
            </div>
            <div className="mt-4 space-y-1 px-4">
              <div className="flex items-start">
                <p className="text-base font-medium">Design systems meetup</p>
                <span className="ml-auto inline-flex h-5 items-center rounded-full bg-secondary px-2 text-xs font-medium text-secondary-foreground">Featured</span>
              </div>
              <p className="text-sm text-muted-foreground">
                A practical talk on component APIs, accessibility, and shipping faster.
              </p>
            </div>
            <div className="mt-4 border-t bg-muted/50 p-4">
              <Button className="w-full">View Event</Button>
            </div>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the card in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to lay it out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="card/rtl"
        source={rtlSrc}
        height={480}
        preview={
          <div dir="rtl">
            <LoginCard rtl />
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Card</h3>
      <p>
        The root container; compose Header / Content / Footer inside the content closure.{" "}
        <code>CardWith</code> takes <code>components.CardProps</code>:
      </p>
      <ApiTable
        rows={[
          ["Small", "bool", "false"],
          ["Spacing", "float32", "0 (16, or 12 when Small)"],
        ]}
      />
      <h3>CardHeader / CardHeaderAction</h3>
      <p>The title, description and an optional action at the header&apos;s trailing edge.</p>
      <ApiTable
        rows={[
          ["title", "string", '""'],
          ["description", "string", '""'],
          ["action", "func()", "nil"],
        ]}
      />
      <h3>CardContent / CardContentEdge</h3>
      <p>
        The main body, inset to the card spacing; <code>CardContentEdge</code> drops the
        horizontal inset for edge-to-edge content.
      </p>
      <ApiTable rows={[["content", "func()", "—"]]} />
      <h3>CardFooter</h3>
      <p>
        Actions and secondary content at the bottom, muted and top-bordered; pass it last and
        drop the card&apos;s bottom padding with <code>CardWithFooter</code>.
      </p>
      <ApiTable rows={[["content", "func()", "—"]]} />
    </DocsPage>
  )
}

function LoginCard({ rtl = false }: { rtl?: boolean }) {
  const t = rtl
    ? {
        title: "تسجيل الدخول إلى حسابك",
        description: "أدخل بريدك الإلكتروني أدناه لتسجيل الدخول إلى حسابك",
        signUp: "إنشاء حساب",
        email: "البريد الإلكتروني",
        password: "كلمة المرور",
        forgot: "نسيت كلمة المرور؟",
        login: "تسجيل الدخول",
        google: "تسجيل الدخول باستخدام Google",
      }
    : {
        title: "Login to your account",
        description: "Enter your email below to login to your account",
        signUp: "Sign Up",
        email: "Email",
        password: "Password",
        forgot: "Forgot your password?",
        login: "Login",
        google: "Login with Google",
      }
  return (
    <div className="w-96 rounded-xl border bg-card py-4 text-sm ring-1 ring-foreground/10">
      <div className="space-y-1 px-4">
        <div className="flex items-center">
          <p className="text-base font-medium">{t.title}</p>
          <button className="ms-auto text-sm font-medium text-primary underline-offset-4 hover:underline">{t.signUp}</button>
        </div>
        <p className="text-sm text-muted-foreground">{t.description}</p>
      </div>
      <div className="mt-4 space-y-6 px-4">
        <div className="space-y-2">
          <p className="text-sm font-medium">{t.email}</p>
          <input placeholder="m@example.com" className="h-8 w-full rounded-lg border border-input px-2.5 outline-none" />
        </div>
        <div className="space-y-2">
          <div className="flex items-center">
            <p className="text-sm font-medium">{t.password}</p>
            <a href="#" className="ms-auto text-sm underline-offset-4 hover:underline">{t.forgot}</a>
          </div>
          <input type="password" className="h-8 w-full rounded-lg border border-input px-2.5 outline-none" />
        </div>
      </div>
      <div className="mt-4 flex flex-col gap-2 border-t bg-muted/50 p-4">
        <Button className="w-full">{t.login}</Button>
        <Button variant="outline" className="w-full">{t.google}</Button>
      </div>
    </div>
  )
}