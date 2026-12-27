import { readFileSync } from "node:fs"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"
import * as ts from "typescript/unstable/ast"
import { API } from "typescript/unstable/sync"

const root = join(dirname(fileURLToPath(import.meta.url)), "..")
const pages = [
  "accordion", "alert", "alert-dialog", "aspect-ratio", "attachment", "avatar",
  "badge", "breadcrumb", "bubble", "button", "button-group", "calendar", "card",
  "carousel", "chart", "checkbox", "code-block", "collapsible", "combobox",
  "command", "context-menu", "data-table", "date-picker", "dialog", "direction",
  "drawer", "dropdown-menu", "empty", "field", "hover-card", "input", "input-group", "input-otp", "item", "kbd", "label",
  "marker", "menubar", "message", "message-scroller",
  "navigation-menu", "pagination", "popover", "progress", "questionnaire",
  "radio-group", "resizable", "scroll-area", "select", "separator",
  "sheet", "sidebar", "skeleton", "slider", "spinner", "switch",
  "table", "tabs", "textarea", "toast", "toggle", "toggle-group", "tooltip", "trace", "typography",
  "ai-elements/chat", "ai-elements/message", "ai-elements/model-selector",
  "ai-elements/prompt-input", "ai-elements/reasoning", "ai-elements/tool",
  "ai-elements/chain-of-thought", "ai-elements/plan", "ai-elements/queue",
  "ai-elements/task", "ai-elements/terminal", "ai-elements/stack-trace",
  "ai-elements/test-results", "ai-elements/subagent",
  "ai-elements/checkpoint", "ai-elements/confirmation", "ai-elements/context", "ai-elements/file-tree",
  "ai-elements/inline-citation", "ai-elements/sources", "ai-elements/suggestion",
]

function literal(node) {
  if (node && (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node))) return node.text
}

function unwrap(node) {
  while (node && (ts.isParenthesizedExpression(node) || ts.isAsExpression(node) || ts.isSatisfiesExpression(node))) node = node.expression
  return node
}

function attr(node, name) {
  return node.attributes.properties.find(p => ts.isJsxAttribute(p) && p.name.text === name)
}

function attrValue(attribute) {
  const value = attribute?.initializer
  if (!value) return undefined
  return ts.isJsxExpression(value) ? unwrap(value.expression) : value
}

function objectProperty(node, name) {
  return node.properties.find(p => ts.isPropertyAssignment(p) && p.name.getText() === name)
}

function scanPage(page, required, program) {
  const path = join(root, "src/pages", `${page}.tsx`)
  const file = program.getSourceFile(path)
  if (!file || program.getSyntacticDiagnostics(path).length) throw new Error(`无法解析 ${page}.tsx`)
  const dynamicIds = []
  let dynamicDemo = false
  const add = id => {
    if (id !== "direction/demo") required.add(id)
  }
  function visit(node) {
    if ((ts.isJsxOpeningElement(node) || ts.isJsxSelfClosingElement(node))) {
      const tag = node.tagName.getText(file)
      if (tag === "Example") {
        const demo = attr(node, "demo")
        if (demo) {
          const value = attrValue(demo)
          const id = literal(value)
          if (id !== undefined) add(id)
          else if (
            ["field", "empty", "dropdown-menu", "questionnaire"].includes(page) &&
            ts.isTemplateExpression(value) &&
            value.head.text === `${page}/` &&
            value.templateSpans.length === 1 &&
            ts.isIdentifier(value.templateSpans[0].expression) &&
            value.templateSpans[0].expression.text === (page === "empty" ? "name" : "id") &&
            value.templateSpans[0].literal.text === ""
          ) dynamicDemo = true
          else if (
            page === "trace" && ts.isTemplateExpression(value) &&
            value.head.text === "trace/" && value.templateSpans.length === 1 &&
            ts.isPropertyAccessExpression(value.templateSpans[0].expression) &&
            value.templateSpans[0].expression.expression.getText(file) === "section" &&
            value.templateSpans[0].expression.name.text === "demo" &&
            value.templateSpans[0].literal.text === ""
          ) dynamicDemo = true
          else throw new Error(`${page}.tsx 存在未处理的动态 demo：${demo.getText(file)}`)
        }
      } else if (tag === "EmptyExample" && page === "empty") {
        const name = literal(attrValue(attr(node, "name")))
        if (name === undefined) throw new Error("empty.tsx 存在非字面量 EmptyExample name")
        dynamicIds.push(name)
      } else if (tag === "ComponentPage") {
        for (const prop of node.attributes.properties) {
          if (!ts.isJsxAttribute(prop) || !["hero", "sections"].includes(prop.name.text)) continue
          const expression = attrValue(prop)
          function collect(spec) {
            spec = unwrap(spec)
            if (ts.isArrayLiteralExpression(spec)) {
              for (const element of spec.elements) collect(element)
            } else if (ts.isObjectLiteralExpression(spec)) {
              const demo = objectProperty(spec, "demo")
              if (demo) {
                const id = literal(unwrap(demo.initializer))
                if (id === undefined) throw new Error(`${page}.tsx 存在非字面量 ComponentPage demo`)
                add(id)
              }
            } else throw new Error(`${page}.tsx 存在未处理的 ComponentPage ${prop.name.text}`)
          }
          collect(expression)
        }
      }
    }
    if (["field", "dropdown-menu", "questionnaire"].includes(page) && ts.isVariableDeclaration(node) && node.name.getText(file) === "examples") {
      const array = unwrap(node.initializer)
      if (!array || !ts.isArrayLiteralExpression(array)) throw new Error(`${page}.tsx 的 examples 不是静态数组`)
      for (const item of array.elements) {
        const entry = unwrap(item)
        const idNode = page === "field"
          ? (ts.isArrayLiteralExpression(entry) ? entry.elements[0] : undefined)
          : (ts.isObjectLiteralExpression(entry) ? objectProperty(entry, "id")?.initializer : undefined)
        const id = literal(idNode)
        if (id === undefined) throw new Error(`${page}.tsx 的动态示例 ID 不是字面量`)
        dynamicIds.push(id)
      }
    }
    if (page === "trace" && ts.isVariableDeclaration(node) && node.name.getText(file) === "sections") {
      const array = unwrap(node.initializer)
      if (!array || !ts.isArrayLiteralExpression(array)) throw new Error("trace.tsx 的 sections 不是静态数组")
      for (const item of array.elements) {
        const entry = unwrap(item)
        const id = ts.isObjectLiteralExpression(entry) ? literal(unwrap(objectProperty(entry, "demo")?.initializer)) : undefined
        if (id === undefined) throw new Error("trace.tsx 的动态示例 ID 不是字面量")
        dynamicIds.push(id)
      }
    }
    node.forEachChild(visit)
  }
  visit(file)
  if (["field", "empty", "dropdown-menu", "questionnaire", "trace"].includes(page)) {
    if (!dynamicDemo || !dynamicIds.length) throw new Error(`${page}.tsx 的动态示例结构已变化`)
    for (const id of dynamicIds) add(`${page}/${id}`)
  }
}

try {
  if (process.argv.length !== 3) throw new Error("用法：node scripts/check-example-coverage.mjs path/to/generated.json")
  const examples = JSON.parse(readFileSync(process.argv[2], "utf8"))
  if (!examples || typeof examples !== "object" || Array.isArray(examples)) throw new Error("JSON 顶层必须是 demo ID 到 Go 源码的对象")
  const required = new Set()
  const api = new API()
  try {
    const config = join(root, "tsconfig.app.json")
    const snapshot = api.updateSnapshot({ openProjects: [config] })
    const program = snapshot.getProject(config)?.program
    if (!program) throw new Error("无法加载 TypeScript 项目")
    for (const page of pages) scanPage(page, required, program)
  } finally {
    api.close()
  }
  const missing = [...required].filter(id => !Object.hasOwn(examples, id) || typeof examples[id] !== "string" || !examples[id].trim()).sort()
  if (missing.length) {
    console.error(`缺少或为空的 Go 源码（${missing.length}/${required.size}）：\n${missing.join("\n")}`)
    process.exitCode = 1
  } else {
    console.log(`覆盖检查通过：${pages.length} 个页面，${required.size} 个示例。`)
  }
} catch (error) {
  console.error(`覆盖检查失败：${error.message}`)
  process.exitCode = 1
}
