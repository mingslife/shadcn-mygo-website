import * as React from "react"
import { ChevronDown } from "lucide-react"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/accordion/demos.go?raw"
import basicSrc from "@catalog/accordion/basic.go?raw"
import multipleSrc from "@catalog/accordion/multiple.go?raw"
import disabledSrc from "@catalog/accordion/disabled.go?raw"
import bordersSrc from "@catalog/accordion/borders.go?raw"
import cardSrc from "@catalog/accordion/card.go?raw"
import rtlSrc from "@catalog/accordion/rtl.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["multiple", "Multiple"],
  ["disabled", "Disabled"],
  ["borders", "Borders"],
  ["card", "Card"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function AccordionPage() {
  return (
    <DocsPage
      title="Accordion"
      description="A vertically stacked set of interactive headings that each reveal a section of content."
      toc={toc}
      prev={{ title: "Index", to: "/docs/components" }}
      next={{ title: "Alert", to: "/docs/components/alert" }}
    >
      <Example
        id="demo"
        demo="accordion/demo"
        source={demoSrc}
        height={320}
        preview={
          <PreviewAccordion
            className="w-[512px]"
            items={[
              {
                title: "What are your shipping options?",
                content:
                  "We offer standard (5-7 days), express (2-3 days), and overnight shipping. Free shipping on international orders.",
              },
              { title: "What is your return policy?" },
              { title: "How can I contact customer support?" },
            ]}
          />
        }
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
        code={`shipping, returns := ui.NewSignal(true), ui.NewSignal(false)
components.Accordion([]components.AccordionItem{
    {Title: "What are your shipping options?", Open: shipping},
    {Title: "What is your return policy?", Open: returns},
}, func(i int) { /* panel of section i */ })`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>Accordion</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Accordion
├── AccordionItem (Title, Open, Disabled)
│   ├── Trigger
│   └── Panel (content func)
└── AccordionItem (Title, Open, Disabled)
    ├── Trigger
    └── Panel (content func)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>
        A basic accordion that shows one item at a time. The first item is open by default.
      </p>
      <Example
        id="basic-example"
        demo="accordion/basic"
        source={basicSrc}
        height={320}
        align="start"
        preview={
          <PreviewAccordion
            className="w-[512px]"
            items={[
              {
                title: "How do I reset my password?",
                content:
                  "Click on 'Forgot Password' on the login page, enter your email address, and we'll send you a link to reset your password. The link will expire in 24 hours.",
              },
              { title: "Can I change my subscription plan?" },
              { title: "What payment methods do you accept?" },
            ]}
          />
        }
      />

      <DocHeading id="multiple">Multiple</DocHeading>
      <p>
        Each item owns its <code>Open</code> signal, so multiple items can be open at the same
        time.
      </p>
      <Example
        id="multiple-example"
        demo="accordion/multiple"
        source={multipleSrc}
        height={420}
        align="start"
        preview={
          <PreviewAccordion
            className="w-[512px]"
            items={[
              {
                title: "Notification Settings",
                content:
                  "Manage how you receive notifications. You can enable email alerts for updates or push notifications for mobile devices.",
              },
              {
                title: "Privacy & Security",
                content:
                  "Control your privacy settings and security preferences. Enable two-factor authentication, manage connected devices, review active sessions, and configure data sharing preferences. You can also download your data or delete your account.",
              },
              { title: "Billing & Subscription" },
            ]}
          />
        }
      />

      <DocHeading id="disabled">Disabled</DocHeading>
      <p>Prevent an individual item from opening.</p>
      <Example
        id="disabled-example"
        demo="accordion/disabled"
        source={disabledSrc}
        height={320}
        align="start"
        preview={
          <div className="w-[512px] text-sm">
            <PreviewItem title="Can I access my account history?" />
            <div className="flex items-center gap-2 border-b py-2.5 opacity-50">
              <span className="flex-1 font-medium">Premium feature information</span>
              <ChevronDown className="size-4 shrink-0 text-muted-foreground" />
            </div>
            <PreviewItem title="How do I update my email address?" className="border-b-0" />
          </div>
        }
      />

      <DocHeading id="borders">Borders</DocHeading>
      <p>
        Wrap the <code>Accordion</code> in a bordered, rounded container to add borders to the
        items.
      </p>
      <Example
        id="borders-example"
        demo="accordion/borders"
        source={bordersSrc}
        height={320}
        align="start"
        preview={
          <PreviewAccordion
            className="w-[512px] rounded-lg border px-4"
            items={[
              {
                title: "How does billing work?",
                content:
                  "We offer monthly and annual subscription plans. Billing is charged at the beginning of each cycle, and you can cancel anytime. All plans include automatic backups, 24/7 support, and unlimited team members.",
              },
              { title: "Is my data secure?" },
              { title: "What integrations do you support?" },
            ]}
          />
        }
      />

      <DocHeading id="card">Card</DocHeading>
      <p>
        Wrap the <code>Accordion</code> in a <code>Card</code> component.
      </p>
      <Example
        id="card-example"
        demo="accordion/card"
        source={cardSrc}
        height={435}
        align="start"
        preview={
          <div className="w-[384px] rounded-xl border bg-card py-4 text-sm ring-1 ring-foreground/10">
            <div className="space-y-1 px-4">
              <p className="text-base font-medium">Subscription & Billing</p>
              <p className="text-sm text-muted-foreground">
                Common questions about your account, plans, payments and cancellations.
              </p>
            </div>
            <div className="mt-4 px-4">
              <PreviewAccordion
                items={[
                  {
                    title: "What subscription plans do you offer?",
                    content:
                      "We offer three subscription tiers: Starter ($9/month), Professional ($29/month), and Enterprise ($99/month). Each plan includes increasing storage limits, API access, priority support, and team collaboration features.",
                  },
                  { title: "How does billing work?" },
                  { title: "How do I cancel my subscription?" },
                ]}
              />
            </div>
          </div>
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the <code>Accordion</code> in{" "}
        <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to lay it out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="accordion/rtl"
        source={rtlSrc}
        height={320}
        align="start"
        preview={
          <div dir="rtl" className="w-[448px]">
            <PreviewAccordion
              items={[
                {
                  title: "كيف يمكنني إعادة تعيين كلمة المرور؟",
                  content:
                    "انقر على 'نسيت كلمة المرور' في صفحة تسجيل الدخول، أدخل عنوان بريدك الإلكتروني، وسنرسل لك رابطًا لإعادة تعيين كلمة المرور. سينتهي صلاحية الرابط خلال 24 ساعة.",
                },
                { title: "هل يمكنني تغيير خطة الاشتراك الخاصة بي؟" },
                { title: "ما هي طرق الدفع التي تقبلونها؟" },
              ]}
            />
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <p>
        Each <code>Item</code> owns its <code>Open</code> signal, so several sections may open at
        once (shadcn&apos;s <code>type=&quot;multiple&quot;</code>);{" "}
        <code>components.AccordionSingle</code> keeps one section open at a time, closing the
        others as one opens.
      </p>
      <ApiTable
        rows={[
          ["items", "[]Item", "—"],
          ["content", "func(i int)", "—"],
        ]}
      />
      <h3>Item</h3>
      <p>
        Set <code>Disabled: true</code> to keep a section inert: its trigger takes no input or
        focus, reads as disabled to assistive technology, and dims.
      </p>
      <ApiTable
        rows={[
          ["Title", "string", '—'],
          ["Open", "*ui.Signal[bool]", "—"],
          ["Disabled", "bool", "false"],
        ]}
      />
    </DocsPage>
  )
}

type PreviewItemSpec = { title: string; content?: string }

function PreviewAccordion({
  items,
  className,
}: {
  items: PreviewItemSpec[]
  className?: string
}) {
  return (
    <div className={cn("text-sm", className)}>
      {items.map((item, i) => (
        <PreviewItem
          key={item.title}
          title={item.title}
          open={i === 0}
          className={i === items.length - 1 ? "border-b-0" : undefined}
        >
          {item.content}
        </PreviewItem>
      ))}
    </div>
  )
}

function PreviewItem({
  title,
  open = false,
  className,
  children,
}: {
  title: string
  open?: boolean
  className?: string
  children?: React.ReactNode
}) {
  return (
    <div className={cn("border-b", className)}>
      <div className="flex items-center gap-2 py-2.5">
        <span className="flex-1 font-medium">{title}</span>
        <ChevronDown
          className={cn(
            "size-4 shrink-0 text-muted-foreground transition-transform",
            open && "rotate-180"
          )}
        />
      </div>
      {open && children && <div className="pb-2.5 text-sm">{children}</div>}
    </div>
  )
}