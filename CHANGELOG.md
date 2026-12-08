# Changelog

Mdssg 的所有重要变更都记录在这里。

## 0.1.0 - 2026-12-08

### Added

- 基于 AST 的 Markdown 解析器：block 容器递归解析，inline 使用 delimiter stack，无正则拼接
- ATX / Setext 标题、段落、引用、分割线、嵌套列表、任务列表、GFM 表格、删除线
- 行内代码、代码块、链接、图片、引用式链接、自动链接、内联 HTML、硬换行
- 静态站点生成：首页分页、`/posts/` 目录、文章页、标签页、归档页、404；content 支持任意层级子目录并保留嵌套 URL
- front matter：标题、日期、标签、草稿、摘要、slug、作者、自定义模板
- 页内 TOC：自动生成嵌套目录，宽屏侧栏、移动端折叠
- 站点目录树：按 `content/` 目录层级生成左侧导航（`side.md` 可覆盖），宽屏三栏、窄屏折叠
- 明暗主题：Auto / Light / Dark，跟随系统并记忆选择
- 零依赖语法高亮：Go、JavaScript/TypeScript、Python、Bash、JSON、YAML/TOML、HTML/CSS、SQL、Rust、C/C++、Java、Diff；HTML 与 PDF 共用 token 颜色
- 代码复制：代码块右上角提供 Copy 按钮，复制纯文本并兼容旧浏览器
- Mermaid 图表：Go 构建期渲染冻结 11.17.2 语料的 30+ 图表类型为内联 SVG 与 PDF 矢量图，无 JS、无 CDN；官方语料 1665/1665
- Mermaid 兼容性：`mermaidcompat` 解析门禁 + `mermaidparity` 官方参考拓扑/几何报告（节点/边/标签/连接关系，flowchart/class/ER 连通性，Dagre 类型 5% 目标）
- Mermaid 语法净化：`accTitle`/`accDescr` 不再生成节点，`:::class` 样式从 class/state/ER/requirement/mindmap 标签移除，kanban 按缩进区分列/卡片，cynefin/eventmodeling 连接与 quadrant 轴端点、block 复合形状/多引用均进入场景模型
- Mermaid 语义修复：block 宽标签/嵌套、treemap 层级、C4 标签/边界、requirement 字段、venn union、mindmap 根标签、railroad/ZenUML 结构
- Mermaid 诊断：非法 transition/edge/relation/class 返回带类型/行号/原因的 `DiagnosticError`，不再触发空节点递归
- 响应式布局：流式字号、代码/表格/图表横向滚动、触控友好的主题切换
- `/changelog/` 栏目：读取本文件生成页面并加入导航与 sitemap
- PDF 下载：纯 Go PDF 写入器、TrueType/TTC 字体解析与子集嵌入，文章页提供下载按钮；PDF 书签按标题层级嵌套
- 原始 Markdown 输出：文章和 Changelog 同时生成 `.md` 原文与 `/llms.txt` 索引，面向 agent / LLM
- 页头/页脚 Markdown：根目录 `header.md` / `footer.md` 渲染后插入全站页面
- RSS 2.0、`sitemap.xml`、`robots.txt`
- 开发服务器：文件监听自动重建、浏览器自动刷新
- 增量构建：`build -incremental` 跳过未变化的页面、PDF 和静态资源，并清理过期输出；`serve` 默认增量重建
- 并行渲染：`build -jobs N` 使用有界 worker pool 并行渲染页面，默认 `GOMAXPROCS`（最多 8），输出与串行构建一致
- Mermaid 语义增强：block 多节点/columns、treeView 层级与元数据、packet 相对偏移、xychart 命名曲线、wardley evolve/note、eventmodeling data/帧连接、ishikawa 父子原因、gitGraph commit 标签、gantt until/after/milestone/excludes
- 主题模板与静态资源可覆盖，静态资源构建时复制
- 单二进制、零第三方 Go 依赖，工具链由 mise 固定
