# Changelog

Mdssg 的所有重要变更都记录在这里。

## 0.1.0 - 2026-12-08

### Added

#### Markdown 与内容

- 基于 AST 的 Markdown 解析器：block 容器递归解析，inline 使用 delimiter stack，不使用正则拼接
- ATX / Setext 标题、段落、引用、分割线、有序/无序/嵌套列表、任务列表、围栏/缩进代码块、GFM 表格、删除线
- 行内代码、代码块、链接、图片、引用式链接、自动链接、内联 HTML、转义、硬换行
- front matter：标题、日期、标签、草稿、摘要、slug、作者、自定义模板与任意扩展字段
- `content/` 支持任意层级子目录并保留嵌套 URL；`index.md` 表示它所在的目录
- 站点文档：`content/docs/` 覆盖入门、配置、写作、导航、主题、导出、Mermaid、部署与开发，并用 `side.md` 组织目录树

#### 站点与主题

- 静态站点生成：首页分页、`/posts/` 全站目录、文章页、标签云与标签页、按年归档、404
- 页内 TOC：根据 h2/h3 自动生成嵌套目录，宽屏吸附在正文右侧、移动端折叠
- 站点目录树：按 `content/` 目录层级生成左侧导航（`side.md` 可覆盖），当前文章与父级分组高亮
- 明暗主题：Auto / Light / Dark，跟随系统并记忆选择，浏览器地址栏颜色同步
- 响应式布局：流式字号、代码/表格/图表横向滚动、触控友好的主题切换
- 移动端适配：`viewport-fit=cover` 与 safe-area 内边距、约 44px 触控目标、窄屏精简 Home、目录树/TOC 限高滚动、16px 正文、Mermaid 宽图最小宽度、theme-color 跟随主题
- 移动端修复：网格子项设置 `min-width: 0`，长代码块和宽表格不再把整页撑出横向滚动
- 文章操作：Download PDF 与 Raw Markdown 折叠进 Export 菜单，点击外部或按 Esc 关闭
- 页脚优化：版权与明暗切换在手机上保持单行，窄屏隐藏「Built with」说明
- 页头/页脚 Markdown：根目录 `header.md` / `footer.md` 渲染后插入全站页面
- `/changelog/` 栏目：读取 `CHANGELOG.md` 生成页面并加入导航与 sitemap
- RSS 2.0、`sitemap.xml`、`robots.txt`
- 主题模板与静态资源可覆盖，项目 `static/` 最后复制；单文件即可微调内置主题

#### 语法高亮与代码

- 零依赖语法高亮：Go、JavaScript/TypeScript、Python、Bash、JSON、YAML/TOML、HTML/CSS、SQL、Rust、C/C++、Java、Diff；HTML 与 PDF 共用 token 颜色
- 代码复制：代码块右上角提供 Copy 按钮，复制纯文本并兼容旧浏览器

#### PDF 与 Agent 输出

- PDF 下载：纯 Go PDF 写入器、TrueType/TTC 字体解析与子集嵌入，文章页通过 Export 菜单下载；PDF 书签按标题层级嵌套
- PDF 排版：拉丁正文、代码和中文分别使用无衬线、等宽与 CJK 字体，按实际用字子集嵌入，避免中文字体渲染英文与代码
- 原始 Markdown 输出：文章和 Changelog 同时生成 `.md` 原文与 `/llms.txt` 索引，面向 agent / LLM

#### Mermaid

- Mermaid 图表：Go 构建期渲染冻结 11.17.2 语料的 30+ 图表类型为内联 SVG 与 PDF 矢量图，无 JS、无 CDN；官方语料 1665/1665
- Mermaid 语法净化：`accTitle` / `accDescr` 不再生成节点，`:::class` 样式从 class/state/ER/requirement/mindmap 标签移除，kanban 按缩进区分列/卡片，cynefin/eventmodeling 连接与 quadrant 轴端点、block 复合形状/多引用均进入场景模型
- Mermaid 语义修复：block 宽标签/嵌套、treemap 层级、C4 标签/边界、requirement 字段、venn union、mindmap 根标签、railroad/ZenUML 结构
- Mermaid 语义增强：block 多节点/columns、treeView 层级与元数据、packet 相对偏移、xychart 命名曲线、wardley evolve/note、eventmodeling data/帧连接、ishikawa 父子原因、gitGraph commit 标签、gantt until/after/milestone/excludes、flowchart 边 ID、sequence participant 元数据/形状、class 注解/链接、ER 属性注释列、class note/cssClass、ER subgraph 标题、gitGraph merge/cherry-pick/init 主分支、kanban 内联元数据、xychart 点标签/轴标题、wardley pipeline/带标签连线、block 圆角标签、C4 deployment 技术字段、flowchart 第二子图多行标签、wardley pipeline/annotations/accelerator/evolution/双向与反向连线/label 偏移/坐标轴语义/编号注解与 pipeline 演化连线、kanban 元数据内容、architecture junction、Math 文本、ZenUML 裸同步消息/方法调用/返回与命名实体解码、严格 Mermaid 构建诊断、ER subgraph 分组/嵌套、class 标签/命名空间别名、radar 轴别名、gitGraph 分支配置、ER 引号标签与跨类型引号清理
- Mermaid 诊断：非法 transition/edge/relation/class 返回带类型/行号/原因的 `DiagnosticError`，不再触发空节点递归
- Mermaid 兼容性：`mermaidcompat` 解析门禁 + `mermaidparity` 官方参考拓扑/几何报告（节点/边/标签/连接关系，flowchart/class/ER 连通性，Dagre 类型 5% 目标）

#### 构建与工具

- 开发服务器：监听内容、主题、静态资源、配置、页头/页脚与 `side.md`，自动重建并刷新浏览器
- 增量构建：`build -incremental` 跳过未变化的页面、PDF 和静态资源，并清理过期输出；`serve` 默认增量重建
- 并行渲染：`build -jobs N` 使用有界 worker pool 并行渲染页面，默认 `GOMAXPROCS`（最多 8），输出与串行构建一致
- 单二进制、零第三方 Go 依赖，工具链由 mise 固定

### Notes

- Mermaid 冻结在 11.17.2；Dagre 类型（flowchart / class / state / ER）以 5% 归一化几何误差为目标，已知偏差见 `MERMAID_COMPAT.md`
- 站点资源使用 `/static/...` 绝对路径，默认按域名根路径部署；子路径部署需要调整主题路径
- Markdown 中的原始 HTML 会按 CommonMark 原样输出；内容来源不可信时应在构建前净化
