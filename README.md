# Mdssg

**Mdssg** 是一个**纯 Go、零第三方依赖**的 Markdown 静态站点生成器。Markdown 解析、HTML 渲染、站点构建、标签/归档/RSS/sitemap、本地预览服务器全部使用 Go 标准库实现。

## 特性

- **AST 解析**：block 容器递归解析，inline 使用 delimiter stack；不使用正则拼接 Markdown
- **Markdown**：ATX/Setext 标题、段落、引用、分割线、有序/无序/嵌套列表、任务列表、围栏/缩进代码块、GFM 表格、删除线、代码块高亮类名、链接/图片/引用式链接/自动链接、内联 HTML、转义、硬换行
- **Front matter**：标题、日期、标签、草稿、摘要、slug、作者、自定义模板、任意扩展字段
- **站点目录树**：文章页左侧按 `content/` 的真实目录层级生成导航树，当前文章与所属分组高亮；`side.md` 可选覆盖顺序与标题
- **页内 TOC**：根据文章 h2/h3 自动生成嵌套目录，宽屏时吸附在右侧，标题自带锚点
- **明暗主题**：默认跟随系统，也可在页脚切换 Auto / Light / Dark，选择保存在 localStorage
- **语法高亮**：内置零依赖高亮器，支持 Go、JavaScript/TypeScript、Python、Bash、JSON、YAML/TOML、HTML/XML、CSS、SQL、Rust、C/C++、Java、Diff 等；HTML 与 PDF 共用 token 颜色
- **代码复制**：每个代码块右上角提供 Copy 按钮，复制纯文本并兼容旧浏览器
- **Mermaid 图表**：构建时用 Go 将 30+ 种 Mermaid 图表（flowchart、sequence、class、state、ER、gantt、mindmap、C4 等）渲染为内联 SVG 与 PDF 矢量图，无 JS、无 CDN
- **站点功能**：首页分页、`/posts/` 全站文章目录、文章页、标签云与标签页、按年归档、404、RSS 2.0、sitemap.xml、robots.txt
- **页头/页脚 Markdown**：根目录 `header.md` / `footer.md` 渲染后插入全站页面顶部与底部
- **Changelog 栏目**：读取 `CHANGELOG.md` 生成 `/changelog/` 页面，自动加入导航与 sitemap
- **PDF 下载**：纯 Go 生成文章/Changelog 的 PDF，内嵌字体子集，阅读页提供 Download PDF 按钮
- **原始 Markdown 输出**：每篇文章和 Changelog 同时输出 `.md` 原文与 `/llms.txt` 索引，面向 agent / LLM
- **响应式**：流式字号与间距、移动端折叠目录树/TOC、代码/表格/图表横向滚动、触控友好的主题切换
- **开发体验**：`serve` 监听内容/主题/静态资源变化自动重建，并注入浏览器自动刷新脚本
- **增量构建**：`build -incremental` 跳过未变化的页面、PDF 与静态资源，并清理过期输出；`serve` 默认增量重建
- **并行渲染**：页面模板由有界 worker pool 并行渲染（`build -jobs N`，默认 `GOMAXPROCS` 且最多 8），输出与串行构建一致
- **主题**：内置一套响应式明暗主题；可用 `themeDir` 覆盖模板与静态资源
- **零依赖**：`go.mod` 中没有 `require`，只用标准库和 `go:embed`

## 环境

工具链由 [mise](https://mise.jdx.dev/) 管理，版本固定在 `.mise.toml`：

```bash
mise install        # 安装 Go 1.27.4
mise run check      # go fmt + go vet + go test
mise run build      # 编译到 bin/mdssg
mise run build-site # 构建仓库文档站点到 public/
mise run serve      # 启动本地预览（默认 localhost:8080）
```

也可以直接用 `go run .` / `go build`。

## 快速开始

```bash
# 1. 新建一个站点（生成 site.json、content/、header.md、footer.md、static/、.gitignore）
go run . init my-site
cd my-site

# 2. 新建文章（默认 draft: true）
go run . new "我的第一篇文章"

# 3. 本地预览（修改文件后自动重建）
go run . serve

# 4. 生成静态站点到 public/
go run . build

# 包含草稿构建
go run . build -drafts

# 增量构建（只重渲染变化的部分）
go run . build -incremental
```

## 命令

| 命令 | 说明 |
| --- | --- |
| `mdssg init [dir] [-force]` | 初始化站点脚手架 |
| `mdssg new "标题" [-config site.json]` | 在内容目录创建草稿文章 |
| `mdssg build [-drafts] [-incremental] [-keep] [-o dir]` | 构建站点 |
| `mdssg serve [-addr localhost:8080] [-drafts]` | 构建、预览并监听变化 |
| `mdssg version` | 输出版本号 |

通用参数：`-c` / `-config` 指定配置文件，默认 `site.json`。

## 增量构建

`build` 默认清空输出目录后全量重建；加上 `-incremental` 会复用上一次的构建结果：

```bash
mdssg build -incremental
```

- `serve` 自动使用增量构建：保存文件后只重渲染受影响的页面
- 构建清单保存在项目根目录的 `.mdssg-cache.json`（脚手架 `.gitignore` 已忽略）
- 页面指纹覆盖文章内容、front matter、模板、站点配置以及前后篇/标签/归档等列表数据，只有真正变化的输出才会重写
- PDF 按文章内容、字体和站点元信息单独缓存，未改动的文章不会重新排版
- 删除文章、标签或静态资源后，下一次增量构建会清理遗留的 HTML、PDF 和资源文件
- `-incremental` 隐含 `-keep`；删除 `.mdssg-cache.json` 或执行一次全量构建即可重置缓存

示例输出（只改了一篇文章）：

```text
built 4 post(s), 8 page(s), 1 PDF(s), 1 Markdown file(s), 11 cached in 83ms -> public
```

## 配置

`site.json`（相对于配置文件所在目录解析路径）：

```json
{
  "title": "My Site",
  "description": "站点描述",
  "baseURL": "https://example.com",
  "author": "Your Name",
  "language": "zh-CN",
  "contentDir": "content",
  "outputDir": "public",
  "staticDir": "static",
  "themeDir": "",
  "perPage": 10,
  "timezone": "Asia/Shanghai",
  "pdf": true,
  "markdown": true,
  "headerFile": "header.md",
  "footerFile": "footer.md",
  "sideFile": "side.md"
}
```

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `title` / `description` / `author` | `""` | 站点元信息 |
| `baseURL` | `""` | 站点根地址，用于 canonical、RSS、sitemap；为空时跳过 sitemap |
| `language` | `en` | `<html lang>` 与 RSS language |
| `contentDir` | `content` | Markdown 内容目录 |
| `outputDir` | `public` | 输出目录，构建前会清空 |
| `staticDir` | `static` | 静态资源目录，内容复制到输出根目录 |
| `themeDir` | `""` | 自定义主题目录；为空使用内置主题 |
| `perPage` | `10` | 首页每页文章数 |
| `mermaid` | `true` | 是否在构建时渲染 `mermaid` 代码块 |
| `changelogFile` | `CHANGELOG.md` | Changelog 源文件；设为 `-` 关闭该栏目 |
| `headerFile` | `header.md` | 全站页头 Markdown；设为 `-` 关闭 |
| `footerFile` | `footer.md` | 全站页脚 Markdown；设为 `-` 关闭 |
| `sideFile` | `side.md` | 文章页目录树的自定义 Markdown；设为 `-` 时始终使用自动树 |
| `pdf` | `true` | 是否为文章和 Changelog 生成 PDF |
| `markdown` | `true` | 是否输出文章和 Changelog 的原始 Markdown 及 `/llms.txt` |
| `pdfFont` | 自动探测 | TTF/TTC 字体路径，建议使用包含中文的字体 |
| `timezone` | 本地时区 | 解析无时区日期的时区 |
| `extra` | `{}` | 模板中可通过 `.Site.Extra` 读取 |

列表排序规则：首页、`/posts/`、标签页和归档都按日期倒序；没有日期的文章排在最后；同日期按标题排序。

## Changelog 栏目

构建时会读取仓库根目录的 `CHANGELOG.md`（可用 `changelogFile` 修改），渲染到 `/changelog/`，并自动出现在导航和 sitemap 中。

- 文件不存在时不会生成栏目
- 设置 `"changelogFile": "-"` 可显式关闭
- 支持 front matter 覆盖标题与描述；正文开头的 H1 会被去掉，避免与页面标题重复
- 章节会生成页内 TOC，复用文章页布局

## 原始 Markdown 与 agent

构建时会为每篇文章和 Changelog 额外输出一份**原始 Markdown**（包含 front matter），供 agent / LLM 直接读取，无需解析 HTML：

- 文章：`/posts/<slug>.md`
- Changelog：`/changelog.md`
- 索引：`/llms.txt`，按 `llms.txt` 约定列出标题、摘要和 `.md` 链接

HTML 文章页会在 `<head>` 中输出 `<link rel="alternate" type="text/markdown">`，并在标题下方提供 **Raw Markdown** 按钮。设置 `"markdown": false` 可关闭这些输出与链接；增量构建会清理遗留的 `.md` 文件。

## 页头与页脚 Markdown

在站点根目录（与 `site.json` 同级）放置 `header.md` / `footer.md`，构建时会渲染成 HTML，插入到每个页面的 `<main>` 顶部和底部，列表页、文章页、标签页、归档页和 404 都会生效：

```text
my-site/
├── site.json
├── header.md      # 渲染在页面内容上方
├── footer.md      # 渲染在页面内容下方
└── content/
```

- 支持完整 Markdown 语法与行内 HTML，适合放公告、简介、备案号、友链等
- 文件不存在时静默跳过，不影响构建
- 可自定义路径或关闭（`-` / `none`）：

```json
{
  "headerFile": "partials/banner.md",
  "footerFile": "-"
}
```

- 内容变化会使全站页面在增量构建中重新生成

## 内容与 Front matter

文件放在 `content/` 下，支持 `.md` / `.markdown`，并支持任意层级子目录。目录会保留在 URL 中：

```text
content/
├── hello-world.md                 -> /posts/hello-world/
├── guides/
│   ├── index.md                   -> /posts/guides/
│   └── getting-started.md         -> /posts/guides/getting-started/
└── notes/
    └── deep/
        └── post.md                -> /posts/notes/deep/post/
```

`index.md` 表示它所在的目录；PDF 与原始 Markdown 也使用相同的嵌套路径。front matter 使用 `---` 包裹：

```markdown
---
title: 文章标题
date: 2026-12-08
tags: [go, markdown]
draft: false
description: 用于列表摘要与 meta description
slug: custom-slug
toc: false
author: 作者
template: post.html
---

正文……
```

- 日期支持 `2026-12-08`、`2026-12-08 15:04`、RFC3339 等格式
- 标签支持行内列表 `[a, b]` 或块列表：
  ```yaml
  tags:
    - go
    - markdown
  ```
- 文件名以 `YYYY-MM-DD-` 开头时，日期和 slug 会自动推导
- 未填写 `title` 时使用正文第一个标题；未填写 `description` 时自动截取正文纯文本
- `draft: true` 的文章默认不构建，`-drafts` 可包含
- `toc: false` 关闭该文章的页内目录（默认对 h2/h3 自动生成）
- slug 冲突会导致构建失败

## 输出结构

```text
public/
├── index.html            # 首页（分页在 page/N/）
├── page/2/index.html
├── posts/index.html      # 全站文章目录
├── posts/<slug>/index.html
├── posts/<slug>.md       # 原始 Markdown（面向 agent）
├── changelog/index.html  # Changelog 栏目
├── changelog.md          # Changelog 原始 Markdown
├── pdf/<slug>.pdf        # 文章 PDF
├── tags/index.html
├── tags/<tag>/index.html
├── archive/index.html
├── 404.html
├── feed.xml
├── llms.txt              # 全站 Markdown 索引
├── sitemap.xml
├── robots.txt
└── static/               # 主题资源
```

`static/` 项目目录中的文件会复制到输出根目录（可用于 favicon、图片、`CNAME` 等）。

## 站点目录树与页内目录

- 文章页左侧会自动生成站点目录树：按 `content/` 的真实目录层级分组，`content/guides/index.md` 的标题会作为该分组的名称；当前文章高亮，所属父级分组以路径色显示
- 目录树只包含已发布文章，草稿不会出现
- 宽屏（≥1280px）左侧目录树与右侧页内目录同时吸附；1100–1280px 目录树折叠到正文上方，页内目录仍吸附在右侧；窄屏下两者都是正文上方的折叠卡片
- 在站点根目录放置 `side.md` 可以覆盖自动树，用嵌套列表控制顺序、标题和外部链接；文件不存在或列表为空时回退到自动树：

```markdown
- [快速开始](/posts/guides/start/)
- 参考
  - [API](/posts/reference/api/)
  - [GitHub](https://github.com/example/repo)
```

- 侧栏中与当前页面匹配的链接会加上 `aria-current="page"`，父级分组标记为 trail
- 文章正文的 `h2` / `h3` 会自动生成嵌套页内目录；宽屏（≥1100px）时目录吸附在文章右侧，窄屏下显示为页面顶部的目录卡片
- 所有标题都会带上唯一 `id` 和悬停显示的 `#` 锚点，支持页内跳转和外部深链
- 单篇文章可在 front matter 中用 `toc: false` 关闭目录
- 页脚的 **Auto / Light / Dark** 切换会写入 `localStorage`；Auto 模式通过 `prefers-color-scheme` 自动跟随系统，并在系统主题变化时即时响应
- 主题变量集中在 `internal/site/theme/static/style.css` 的 `:root`、`:root[data-theme="dark"]` 和 `@media (prefers-color-scheme: dark)` 中

## 语法高亮

围栏代码块会按 info string 自动高亮，未知语言按纯文本转义输出：

````markdown
```go
fmt.Println("hello")
```
````

支持的语言（含常见别名）：`go`、`js`/`javascript`/`ts`/`typescript`、`py`/`python`、`sh`/`bash`/`shell`/`zsh`、`json`/`jsonc`、`yaml`/`yml`、`toml`/`ini`、`html`/`xml`/`svg`、`css`/`scss`/`less`、`sql`、`rust`、`c`/`cpp`、`java`、`diff`/`patch`。

网页与 PDF 共用同一个零依赖高亮器：HTML 使用 `tok-*` class，PDF 将同一批 token 直接绘制为对应颜色。

高亮使用 `tok-*` class（`tok-keyword`、`tok-string`、`tok-comment` 等），颜色通过 CSS 变量定制：

```css
:root {
  --tok-comment: #6a737d;
  --tok-keyword: #cf222e;
  --tok-string: #0a3069;
}
```

实现位于 `internal/highlight/`，按语言族使用手写词法扫描器，没有引入第三方高亮库。

## PDF 下载

构建时会为每篇文章和 Changelog 生成 `/pdf/<slug>.pdf`，文章页标题区域会出现 **Download PDF** 按钮。

- **纯 Go 实现**：自写 PDF 写入器、TrueType/TTC 解析、字体子集与 ToUnicode 映射，不依赖第三方 PDF 库，也不调用浏览器等外部工具
- 自动探测系统中的 CJK 字体（文泉驿、Noto CJK、PingFang、微软雅黑等）；也可以显式指定：

  ```json
  {
    "pdf": true,
    "pdfFont": "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc"
  }
  ```

- PDF 内嵌所用字形的子集，阅读端不需要安装字体；支持标题、正文、列表、代码块语法高亮、表格、页脚页码与按 h1/h2/h3 嵌套的 PDF 书签
- `"pdf": false` 关闭导出；找不到可用 TTF/TTC 字体时自动跳过，页面不会显示下载按钮
- 输出位置：`public/pdf/<slug>.pdf`

## Mermaid 图表

在文章中使用 `mermaid` 围栏代码块，构建时由 Go 渲染器解析并输出**内联 SVG**（网页）和 **PDF 矢量图形**，运行时不加载任何 JavaScript，也不依赖 CDN：

````markdown
```mermaid
graph TD
  A[Markdown] --> B[AST]
  B --> C[HTML]
```
````

更多类型示例：

```mermaid
sequenceDiagram
  participant U as User
  participant S as Server
  U->>S: GET /posts/
  S-->>U: HTML + inline SVG
```

```mermaid
classDiagram
  class Post {
    +string Title
    +Render() HTML
  }
  class Site {
    +Build() error
  }
  Site "1" --> "*" Post: contains
```

```mermaid
stateDiagram-v2
  [*] --> Draft
  Draft --> Published: publish
  Published --> Archived
  Archived --> [*]
```

```mermaid
erDiagram
  AUTHOR ||--o{ POST : writes
  POST ||--o{ TAG : has
```

```mermaid
mindmap
  root((mdssg))
    Markdown
      AST
      HTML
    Mermaid
      SVG
      PDF
```

```mermaid
gantt
  title Static site build
  dateFormat YYYY-MM-DD
  section Render
  Markdown : 2026-01-01, 2d
  Mermaid  : 2026-01-02, 3d
```

已覆盖冻结版本文档语料中的全部图表类型（**1665 / 1665**）：

- flowchart / graph：形状、箭头、子图、样式、多目标
- sequenceDiagram：参与者、激活条、loop/alt/opt/par/critical/break、autonumber、Note、create/destroy
- classDiagram：成员、注解、命名空间、继承/组合/聚合/依赖、基数
- stateDiagram / stateDiagram-v2：复合状态、fork/join/choice、start/end
- erDiagram：实体、属性、基数与关系标记
- gantt、journey、timeline、gitGraph、kanban
- pie、quadrantChart、xychart、sankey、treemap、radar、packet
- mindmap、treeview、block、architecture、requirement、C4、railroad、ishikawa、swimlane、wardley、eventmodeling、zenuml、cynefin、venn

```json
{
  "mermaid": true
}
```

- 设置 `"mermaid": false` 后图表降级为普通代码块
- 不支持的语法会返回带图表类型/行号/原因的 `DiagnosticError`，不会回退到 JavaScript
- SVG 使用站点 CSS 变量配色，自动跟随 Auto / Light / Dark
- PDF 中直接绘制矢量线和文本，缩放不失真，并随正文字体嵌入
- 内联 SVG 会随 HTML 一起构建和增量缓存
- 支持 Mermaid 顶部的 YAML front matter、`accTitle` / `accDescr` 和 `%%{init: ...}%%` 主题指令
- 冻结 Mermaid 11.17.2；1665/1665 语料解析/渲染通过
- Dagre 类型（flowchart / class / state / ER）以 **5% 归一化几何误差**为目标；非 Dagre 类型为结构/近似布局，已知偏差记录在 [`MERMAID_COMPAT.md`](MERMAID_COMPAT.md)
- 官方参考 SVG 仅用于 dev-only 验证，产品运行时不加载 JS/CDN

```bash
MERMAID_CORPUS=/tmp/mermaid-corpus ./tools/mermaid-compat.sh
mdssg build -jobs 4
```


## 主题

默认主题内嵌在二进制中（`internal/site/theme/`）。自定义主题时，把模板放到 `themeDir`：

```json
{ "themeDir": "themes/my-theme" }
```

主题目录需要包含这些根模板：

- `layout.html`：定义 `header`、`footer`、`postlist`、`pagination`
- `index.html`、`post.html`、`tag.html`、`tags.html`、`archive.html`、`404.html`

模板数据（`.Site`、`.Posts`、`.Post`、`.Tags`、`.Tag`、`.Years`、`.Pagination` 等）见 `internal/site/view.go`。主题的 `static/` 资源会复制到输出的 `/static/`，项目 `static/` 最后复制、可覆盖生成结果。

## 开发

```bash
mise run check      # fmt + vet + test
go test ./...       # 单独跑测试
go test ./internal/markdown -v
```

代码结构：

```text
main.go                     CLI
internal/highlight/          零依赖语法高亮器（按语言族词法扫描）
internal/mermaid/            纯 Go Mermaid 解析、布局与 SVG 场景
  parse.go                   类型识别与入口
  flowchart.go               flowchart / graph
  sequence.go                sequenceDiagram
  class.go                   classDiagram
  scene.go                   场景图元与 SVG 序列化
internal/pdf/                PDF 写入器、TrueType 字体解析与子集化
internal/markdown/
  node.go                   AST 节点与 Kind
  parse.go                  block 解析器（标题/列表/引用/表格/代码块/HTML）
  inline.go                 inline 解析器（delimiter stack、链接、自动链接）
  render.go                 AST → HTML
  text.go                   AST → 纯文本
internal/site/
  config.go                 配置
  frontmatter.go            front matter（YAML 子集）
  content.go                文章加载、slug、摘要、日期
  tags.go                   标签聚合
  build.go                  构建流程、模板、静态资源
  feed.go                   RSS / sitemap
  server.go                 开发服务器与文件监听
  scaffold.go               init / new
  theme/                    内嵌主题
```

安全说明：为通过 Markdown 的 CommonMark 行为，原始 HTML 会原样输出；如果内容来源不可信，请先在构建流程中做净化。链接会过滤 `javascript:` 等危险 scheme。
