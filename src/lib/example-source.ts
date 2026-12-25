const auditedPages = new Set([
  "Accordion", "Alert", "Alert Dialog", "Aspect Ratio", "Attachment", "Avatar",
  "Badge", "Breadcrumb", "Bubble", "Button", "Button Group", "Calendar", "Card",
  "Carousel", "Chart", "Checkbox", "Code Block", "Collapsible", "Combobox",
  "Command", "Context Menu", "Data Table", "Date Picker", "Dialog", "Direction",
  "Drawer", "Dropdown Menu", "Empty", "Field", "Hover Card", "Input", "Input Group", "Input OTP", "Item", "Kbd", "Label",
  "Marker", "Menubar", "Message", "Message Scroller",
  "Navigation Menu", "Pagination", "Popover", "Progress", "Questionnaire",
  "Radio Group", "Resizable", "Scroll Area", "Select", "Separator",
  "Sheet", "Sidebar", "Skeleton", "Slider", "Spinner", "Switch",
  "Table", "Tabs", "Textarea", "Toast", "Toggle", "Toggle Group", "Tooltip", "Trace", "Typography",
])

export function requiresExampleSource(page: string, demo?: string, original?: string): boolean {
  return auditedPages.has(page) && !!demo && !!original
}

export function resolveExampleSource(
  page: string,
  demo: string | undefined,
  original: string | undefined,
  examples: Readonly<Record<string, string>>,
): string | undefined {
  if (!requiresExampleSource(page, demo, original)) return original
  return examples[demo!]
}
