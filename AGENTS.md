# AGENTS.md — shadcn-mygo-website

文档站：Vite + React 19 + Tailwind v4 + react-router，pnpm 管理。组件本体在兄弟目录 `../shadcn-mygo`（纯 UI 库，Go）；demo 在本目录 `catalog/`（独立 Go module，replace 指向本地库），经 `@catalog` 别名以 `?raw` 导入源码、经 `pnpm build:wasm` 编译 WASM。原生预览：`cd catalog && go run . button/default`。

## 页面组织（必须遵守）

- **一个组件页一个文件**：`src/pages/<slug>.tsx`，slug 与路由 `/docs/components/<slug>` 一致（如 `button.tsx`、`button-group.tsx`、`input.tsx`）。参照 `button.tsx` / `button-group.tsx` 的写法。
- **禁止把多个组件页放进同一个文件**（不要 p0.tsx、batch.tsx 之类的聚合文件），也不要按优先级/批次分组。
- 页面导出一个 `XxxPage` 组件；简单页面用 `ComponentPage`（`src/components/component-page.tsx`）的声明式 spec，复杂交互页面可自己写布局（如 button.tsx）。
- 新页面须在 `src/main.tsx` 的 `pages` map 注册。
- Go demo 源码 import 命名为 `demoSrc`（多文件时用语义名），只 import 本页用到的文件，路径用 `@catalog/<组件>/...`。

## 界面（完全对齐 ui.shadcn.com 新版）

- 骨架：`DocsLayout`（header + 288px 网格侧栏）→ `DocsPage`（640px 正文列 + 右侧 TOC + 底部 pager）→ `typeset` prose 层（`src/typeset.css`）。标题用 `DocHeading`（hover 出 #），正文 h2/h3/p/code 样式交给 `.typeset`，不要手写排版 className。
- Example 是 rounded-2xl 卡片：上部 WASM/React 预览，下部 3 行代码渐隐 + View Code 按钮（点开显示完整 shiki 代码，max-h-72）。没有 Preview/Code tab。
- 代码高亮：shiki core（`src/lib/highlight.ts`，github-light/dark 双主题，go/bash/tsx/text），外观在 index.css 的 `[data-rehype-pretty-code-figure]` 层。
- 字体 Geist / Geist Mono（@fontsource-variable）；tokens、radius 倍率、scroll-fade utility 均照抄官网 globals.css。
- Button 是 nova style（rounded-lg、h-8 默认、border-transparent），改样式时对照 `../ui/apps/v4/registry/styles/style-nova.css`。

## 其他约定

- 共享 UI 放 `src/components/`，shadcn React 回落组件放 `src/components/ui/`。
- 每个 Example：`demo`（WASM demo 名）+ `source`（Go 源码 ?raw）+ `preview`（React 回落，WASM 未构建时显示）。
- 轮子在 demo 上默认交给页面滚动；demo 自身内容要滚动（Scroll Area、Select 的列表）时给该 Example 加 `scroll: true`，否则触控板/滚轮会被页面吃掉。
- 改 Go demo 后需 `pnpm build:wasm` 才能在 Preview 生效；Code 标签由 Vite 热更新。
- 样式用 shadcn 语义 token（bg-primary、text-muted-foreground 等），不要硬编码颜色；明暗主题经 `.dark` class，iframe 自动镜像。
- 提交前：`pnpm exec tsc -b`、`pnpm build`（含 WASM）须通过。
- 实现新组件后同步勾选 `../docs/shadcn-mygo-components.md`。

## Commit Log 规范

提交信息使用 `type: 描述` 的形式，**描述必须使用英文**（如 `func: add badge component`），`type` 取下列值之一：

- **func**：function，小功能。**注意**：feat 改成 func 了，避免大家按 feature 这个大粒度来提交，期望是按小功能点分批提交，另外避免跟 feature 分支规范混淆。
- **fix**：bug 修复，包括编码过程中的逻辑修复，不特指线上 bug 修复。
- **refactor**：重构代码，非 bug 修复和性能优化，包括编码过程中的代码结构调整，不特指重构项目。
- **impr**：improvement，小的代码设计改进。
- **perf**：性能优化。
- **apm**：仅监控打点、异常日志处理相关。
- **chore**：无关紧要的改动，例如删除用不到的注释、调整日志内容等。
- **mod**：仅 `go.mod` / `go.sum` 依赖与版本变化。
- **conf**：仅配置变化，如 `.env`、`.yaml`、`.toml` 等配置文件。
- **docs**：仅文档变更。
- **style**：代码格式调整，如 import 清理、`gofmt` 格式化。
- **test**：单测和自动化 case 相关。
- **typo**：修复小的拼写错误。
- **wip**：work in progress，少用，用于开发中的不完整提交，新工程开始时偶尔使用。