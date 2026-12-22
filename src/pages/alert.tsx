import type * as React from "react"
import { AlertCircle, CheckCircle2, Info, TriangleAlert } from "lucide-react"
import { Button } from "@/components/ui/button"
import { CodeBlock } from "@/components/code-block"
import { ApiTable } from "@/components/component-page"
import { DocsPage, DocHeading, type TocItem } from "@/components/docs-page"
import { Example } from "@/components/example"
import { cn } from "@/lib/utils"
import demoSrc from "@catalog/alert/demos.go?raw"

const toc: TocItem[] = [
  ["installation", "Installation"],
  ["usage", "Usage"],
  ["composition", "Composition"],
  ["basic", "Basic"],
  ["destructive", "Destructive"],
  ["action", "Action"],
  ["custom-colors", "Custom Colors"],
  ["rtl", "RTL"],
  ["api-reference", "API Reference"],
]

export function AlertPage() {
  return (
    <DocsPage
      title="Alert"
      description="Displays a callout for user attention."
      toc={toc}
      prev={{ title: "Accordion", to: "/docs/components/accordion" }}
      next={{ title: "Alert Dialog", to: "/docs/components/alert-dialog" }}
    >
      <Example
        id="demo"
        demo="alert/demo"
        source={demoSrc}
        height={288}
        preview={
          <div className="grid w-[448px] items-start gap-4">
            <PreviewAlert
              icon={<CheckCircle2 />}
              title="Payment successful"
              description="Your payment of $29.99 has been processed. A receipt has been sent to your email address."
            />
            <PreviewAlert
              icon={<Info />}
              title="New feature available"
              description="We've added dark mode support. You can enable it in your account settings."
            />
          </div>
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
        code={`components.Alert(c, "Heads up!",
    "You can add components and dependencies to your app using the cli.",
    components.AlertProps{
        Icon: infoIcon,
        Action: func() {
            components.Button(c, "Enable", components.ButtonProps{Variant: components.ButtonOutline})
        },
    })`}
      />

      <DocHeading id="composition">Composition</DocHeading>
      <p>
        Use the following composition to build an <code>Alert</code>:
      </p>
      <CodeBlock
        lang="text"
        code={`components.Alert
├── Icon (Props.Icon)
├── Title
├── Description
└── Action (Props.Action)`}
      />

      <DocHeading id="basic">Basic</DocHeading>
      <p>A basic alert with an icon, title and description.</p>
      <Example
        id="basic-example"
        demo="alert/basic"
        source={demoSrc}
        height={200}
        preview={
          <PreviewAlert
            className="w-[448px]"
            icon={<CheckCircle2 />}
            title="Account updated successfully"
            description="Your profile information has been saved. Changes will be reflected immediately."
          />
        }
      />

      <DocHeading id="destructive">Destructive</DocHeading>
      <p>
        Use <code>Variant: components.AlertDestructive</code> to create a destructive alert.
      </p>
      <Example
        id="destructive-example"
        demo="alert/destructive"
        source={demoSrc}
        height={200}
        preview={
          <PreviewAlert
            className="w-[448px] text-destructive"
            icon={<AlertCircle />}
            title="Payment failed"
            description="Your payment could not be processed. Please check your payment method and try again."
            descriptionClassName="text-destructive/90"
          />
        }
      />

      <DocHeading id="action">Action</DocHeading>
      <p>
        Use <code>Props.Action</code> to add a button or other action element to the alert.
      </p>
      <Example
        id="action-example"
        demo="alert/action"
        source={demoSrc}
        height={200}
        preview={
          <PreviewAlert
            className="w-[448px]"
            title="Dark mode is now available"
            description="Enable it under your profile settings to get started."
            action={<Button size="xs">Enable</Button>}
          />
        }
      />

      <DocHeading id="custom-colors">Custom Colors</DocHeading>
      <p>
        Restyle the returned element — <code>Background</code>, <code>BorderColor</code>,{" "}
        <code>TextColor</code> — to give the alert colors of its own, as the docs&apos;
        amber classes.
      </p>
      <Example
        id="custom-colors-example"
        demo="alert/colors"
        source={demoSrc}
        height={200}
        preview={
          <PreviewAlert
            className="w-[448px] border-amber-200 bg-amber-50 text-amber-900 dark:border-amber-900 dark:bg-amber-950 dark:text-amber-50"
            icon={<TriangleAlert />}
            title="Your subscription will expire in 3 days."
            description="Renew now to avoid service interruption or upgrade to a paid plan to continue using the service."
            descriptionClassName="text-current/90"
          />
        }
      />

      <DocHeading id="rtl">RTL</DocHeading>
      <p>
        Wrap the alerts in <code>components.DirectionProvider</code> with{" "}
        <code>components.DirectionRightToLeft</code> to lay them out right to left.
      </p>
      <Example
        id="rtl-example"
        demo="alert/rtl"
        source={demoSrc}
        height={288}
        preview={
          <div dir="rtl" className="grid w-[448px] items-start gap-4">
            <PreviewAlert
              icon={<CheckCircle2 />}
              title="تم الدفع بنجاح"
              description="تمت معالجة دفعتك البالغة 29.99 دولارًا. تم إرسال إيصال إلى عنوان بريدك الإلكتروني."
            />
            <PreviewAlert
              icon={<Info />}
              title="ميزة جديدة متاحة"
              description="لقد أضفنا دعم الوضع الداكن. يمكنك تفعيله في إعدادات حسابك."
            />
          </div>
        }
      />

      <DocHeading id="api-reference">API Reference</DocHeading>
      <h3>Alert</h3>
      <p>The alert takes the title and description as arguments; the rest is props.</p>
      <ApiTable
        rows={[
          ["title", "string", '""'],
          ["description", "string", '""'],
          ["Variant", "Default | Destructive", "Default"],
          ["Icon", "*ui.SVG", "nil"],
          ["Action", "func()", "nil"],
        ]}
      />
      <h3>Action</h3>
      <p>
        The <code>Action</code> closure builds an element (like a button) positioned at the
        top-right corner of the alert.
      </p>
    </DocsPage>
  )
}

function PreviewAlert({
  icon,
  title,
  description,
  action,
  className,
  descriptionClassName,
}: {
  icon?: React.ReactNode
  title: string
  description: string
  action?: React.ReactNode
  className?: string
  descriptionClassName?: string
}) {
  return (
    <div
      className={cn(
        "relative grid gap-0.5 rounded-lg border bg-card px-2.5 py-2 text-left text-sm text-card-foreground",
        icon && "grid-cols-[auto_1fr] gap-x-2",
        action && "pr-18",
        className
      )}
    >
      {icon && (
        <span className="row-span-2 translate-y-0.5 [&_svg]:size-4 [&_svg]:text-current">
          {icon}
        </span>
      )}
      <div className="font-medium">{title}</div>
      <div className={cn("text-sm text-muted-foreground", descriptionClassName)}>
        {description}
      </div>
      {action && <div className="absolute top-2 right-2">{action}</div>}
    </div>
  )
}